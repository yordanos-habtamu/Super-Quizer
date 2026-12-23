package game

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type LeaderboardEntry struct {
	UserID      int    `json:"user_id"`
	Username    string `json:"username"`
	Avatar      string `json:"avatar"`
	Score       int    `json:"score"`
	XP          int    `json:"xp"`
	TotalXP     int    `json:"total_xp"`
	Level       int    `json:"level"`
	Rank        string `json:"rank"`
	EloRating   int    `json:"elo_rating"`
	EloTier     string `json:"elo_tier"`
	TotalWins   int    `json:"total_wins"`
	TotalLosses int    `json:"total_losses"`
	Position    int    `json:"position"`
}

type Season struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	IsActive bool      `json:"is_active"`
}

type LeaderboardService struct {
	DB    *sql.DB
	Redis *redis.Client
}

const (
	globalLeaderboardKey  = "leaderboard:global"
	clubLeaderboardPrefix = "leaderboard:club:"
	leaderboardTTL        = 5 * time.Minute
)

// GetSeasons returns all defined competitive seasons (active first).
func (s *LeaderboardService) GetSeasons() ([]Season, error) {
	rows, err := s.DB.Query(`
		SELECT id, name, starts_at, ends_at, is_active
		FROM seasons
		ORDER BY is_active DESC, starts_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	seasons := []Season{}
	for rows.Next() {
		var season Season
		if err := rows.Scan(&season.ID, &season.Name, &season.StartsAt, &season.EndsAt, &season.IsActive); err != nil {
			return nil, err
		}
		seasons = append(seasons, season)
	}
	return seasons, nil
}

// GetActiveSeasonName returns the currently active season's name (defaulting to "Season 1").
func (s *LeaderboardService) GetActiveSeasonName() string {
	if s.DB == nil {
		return "Season 1"
	}
	var name string
	if err := s.DB.QueryRow(`SELECT name FROM seasons WHERE is_active = true ORDER BY starts_at DESC LIMIT 1`).Scan(&name); err == nil && name != "" {
		return name
	}
	return "Season 1"
}

// GetSeasonalLeaderboard retrieves ranked players for a given season (defaults to active season).
func (s *LeaderboardService) GetSeasonalLeaderboard(seasonName string, limit int) ([]LeaderboardEntry, error) {
	if seasonName == "" {
		seasonName = s.GetActiveSeasonName()
	}

	query := `
		SELECT
			u.id,
			u.username,
			u.avatar,
			l.score as season_score,
			u.level,
			u.rank,
			u.elo_rating,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(m.id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
		FROM leaderboards l
		JOIN users u ON l.user_id = u.id
		LEFT JOIN match_players mp ON u.id = mp.user_id
		LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
		WHERE l.leaderboard_type = 'seasonal' AND l.season = $1
		GROUP BY u.id, u.username, u.avatar, l.score, u.level, u.rank, u.elo_rating
		ORDER BY l.score DESC, u.elo_rating DESC, u.id ASC
		LIMIT $2
	`

	return s.queryLeaderboard(query, seasonName, limit)
}

// UpdateSeasonalLeaderboard increments a player's score in the active season leaderboard.
func (s *LeaderboardService) UpdateSeasonalLeaderboard(userID int, pointsDelta int) error {
	if s.DB == nil || pointsDelta <= 0 {
		return nil
	}
	season := s.GetActiveSeasonName()
	query := `
		INSERT INTO leaderboards (user_id, leaderboard_type, season, score, updated_at)
		VALUES ($1, 'seasonal', $2, $3, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id, leaderboard_type, season) DO UPDATE
		SET score = leaderboards.score + EXCLUDED.score,
		    updated_at = CURRENT_TIMESTAMP
	`
	_, err := s.DB.Exec(query, userID, season, pointsDelta)
	return err
}

// GetGlobalLeaderboard retrieves the global leaderboard
func (s *LeaderboardService) GetGlobalLeaderboard(limit int) ([]LeaderboardEntry, error) {
	ctx := context.Background()

	if s.Redis != nil {
		cachedData, err := s.Redis.ZRevRangeWithScores(ctx, globalLeaderboardKey, 0, int64(limit-1)).Result()
		if err == nil && len(cachedData) > 0 {
			return s.parseRedisLeaderboard(cachedData)
		}
	}

	return s.fetchAndCacheGlobalLeaderboard(limit)
}

// GetClubLeaderboard retrieves leaderboard for a specific club
func (s *LeaderboardService) GetClubLeaderboard(clubID int, limit int) ([]LeaderboardEntry, error) {
	ctx := context.Background()
	key := fmt.Sprintf("%s%d", clubLeaderboardPrefix, clubID)

	if s.Redis != nil {
		cachedData, err := s.Redis.ZRevRangeWithScores(ctx, key, 0, int64(limit-1)).Result()
		if err == nil && len(cachedData) > 0 {
			return s.parseRedisLeaderboard(cachedData)
		}
	}

	return s.fetchAndCacheClubLeaderboard(clubID, limit)
}

// GetFriendsLeaderboard retrieves leaderboard for user's friends (including the user themselves)
func (s *LeaderboardService) GetFriendsLeaderboard(userID int, limit int) ([]LeaderboardEntry, error) {
	query := `
		SELECT 
			u.id, 
			u.username, 
			u.avatar, 
			u.total_xp,
			u.level,
			u.rank,
			u.elo_rating,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(m.id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
		FROM users u
		LEFT JOIN match_players mp ON u.id = mp.user_id
		LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
		WHERE u.id = $1
		   OR EXISTS (
				SELECT 1 FROM friends f
				WHERE f.status = 'accepted'
				  AND ((f.user_id = $1 AND f.friend_id = u.id) OR (f.friend_id = $1 AND f.user_id = u.id))
		   )
		GROUP BY u.id, u.username, u.avatar, u.total_xp, u.level, u.rank, u.elo_rating
		ORDER BY u.total_xp DESC, u.id ASC
		LIMIT $2
	`

	return s.queryLeaderboard(query, userID, limit)
}

// UpdateLeaderboard updates a user's cumulative total_xp in active Redis leaderboard caches.
func (s *LeaderboardService) UpdateLeaderboard(userID int, totalXP int) error {
	if s.Redis == nil {
		return nil
	}
	ctx := context.Background()
	member := strconv.Itoa(userID)

	if exists, err := s.Redis.Exists(ctx, globalLeaderboardKey).Result(); err == nil && exists > 0 {
		s.Redis.ZAdd(ctx, globalLeaderboardKey, redis.Z{
			Score:  float64(totalXP),
			Member: member,
		})
		s.Redis.Expire(ctx, globalLeaderboardKey, leaderboardTTL)
	}

	if s.DB == nil {
		return nil
	}

	clubQuery := `SELECT club_id FROM club_members WHERE user_id = $1`
	rows, err := s.DB.Query(clubQuery, userID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var clubID int
		if err := rows.Scan(&clubID); err != nil {
			continue
		}

		key := fmt.Sprintf("%s%d", clubLeaderboardPrefix, clubID)
		if exists, err := s.Redis.Exists(ctx, key).Result(); err == nil && exists > 0 {
			s.Redis.ZAdd(ctx, key, redis.Z{
				Score:  float64(totalXP),
				Member: member,
			})
			s.Redis.Expire(ctx, key, leaderboardTTL)
		}
	}

	return nil
}

func (s *LeaderboardService) fetchAndCacheGlobalLeaderboard(limit int) ([]LeaderboardEntry, error) {
	query := `
		SELECT 
			u.id, 
			u.username, 
			u.avatar, 
			u.total_xp,
			u.level,
			u.rank,
			u.elo_rating,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(m.id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
		FROM users u
		LEFT JOIN match_players mp ON u.id = mp.user_id
		LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
		GROUP BY u.id, u.username, u.avatar, u.total_xp, u.level, u.rank, u.elo_rating
		ORDER BY u.total_xp DESC, u.id ASC
		LIMIT $1
	`

	entries, err := s.queryLeaderboard(query, limit)
	if err != nil {
		return nil, err
	}

	s.cacheLeaderboard(globalLeaderboardKey, entries)
	return entries, nil
}

func (s *LeaderboardService) fetchAndCacheClubLeaderboard(clubID int, limit int) ([]LeaderboardEntry, error) {
	query := `
		SELECT 
			u.id, 
			u.username, 
			u.avatar, 
			u.total_xp,
			u.level,
			u.rank,
			u.elo_rating,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(m.id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
		FROM users u
		JOIN club_members cm ON u.id = cm.user_id
		LEFT JOIN match_players mp ON u.id = mp.user_id
		LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
		WHERE cm.club_id = $1
		GROUP BY u.id, u.username, u.avatar, u.total_xp, u.level, u.rank, u.elo_rating
		ORDER BY u.total_xp DESC, u.id ASC
		LIMIT $2
	`

	entries, err := s.queryLeaderboard(query, clubID, limit)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("%s%d", clubLeaderboardPrefix, clubID)
	s.cacheLeaderboard(key, entries)
	return entries, nil
}

func (s *LeaderboardService) queryLeaderboard(query string, args ...interface{}) ([]LeaderboardEntry, error) {
	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []LeaderboardEntry{}
	position := 1
	for rows.Next() {
		entry := LeaderboardEntry{Position: position}
		err := rows.Scan(
			&entry.UserID,
			&entry.Username,
			&entry.Avatar,
			&entry.TotalXP,
			&entry.Level,
			&entry.Rank,
			&entry.EloRating,
			&entry.TotalWins,
			&entry.TotalLosses,
		)
		if err != nil {
			return nil, err
		}
		entry.XP = entry.TotalXP
		entry.Score = entry.TotalXP
		entry.EloTier = EloTier(entry.EloRating)
		entries = append(entries, entry)
		position++
	}

	return entries, nil
}

func (s *LeaderboardService) cacheLeaderboard(key string, entries []LeaderboardEntry) {
	if s.Redis == nil || len(entries) == 0 {
		return
	}
	ctx := context.Background()

	pipe := s.Redis.Pipeline()
	pipe.Del(ctx, key)
	members := make([]redis.Z, 0, len(entries))
	for _, entry := range entries {
		members = append(members, redis.Z{
			Score:  float64(entry.TotalXP),
			Member: strconv.Itoa(entry.UserID),
		})
	}
	pipe.ZAdd(ctx, key, members...)
	pipe.Expire(ctx, key, leaderboardTTL)
	_, _ = pipe.Exec(ctx)
}

func (s *LeaderboardService) parseRedisLeaderboard(data []redis.Z) ([]LeaderboardEntry, error) {
	userIDs := make([]int, 0, len(data))
	scoreByUser := make(map[int]int, len(data))

	for _, z := range data {
		userIDStr, ok := z.Member.(string)
		if !ok {
			continue
		}
		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			continue
		}
		userIDs = append(userIDs, userID)
		scoreByUser[userID] = int(z.Score)
	}

	if len(userIDs) == 0 {
		return []LeaderboardEntry{}, nil
	}

	query := `
		SELECT 
			u.id,
			u.username,
			u.avatar,
			u.total_xp,
			u.level,
			u.rank,
			u.elo_rating,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(m.id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
		FROM users u
		LEFT JOIN match_players mp ON u.id = mp.user_id
		LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
		WHERE u.id = ANY($1)
		GROUP BY u.id, u.username, u.avatar, u.total_xp, u.level, u.rank, u.elo_rating
	`

	rows, err := s.DB.Query(query, pq.Array(userIDs))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byID := make(map[int]LeaderboardEntry, len(userIDs))
	for rows.Next() {
		var entry LeaderboardEntry
		if err := rows.Scan(
			&entry.UserID, &entry.Username, &entry.Avatar,
			&entry.TotalXP, &entry.Level, &entry.Rank, &entry.EloRating,
			&entry.TotalWins, &entry.TotalLosses,
		); err != nil {
			return nil, err
		}
		entry.XP = entry.TotalXP
		entry.Score = scoreByUser[entry.UserID]
		entry.EloTier = EloTier(entry.EloRating)
		byID[entry.UserID] = entry
	}

	entries := make([]LeaderboardEntry, 0, len(userIDs))
	pos := 1
	for _, id := range userIDs {
		if entry, ok := byID[id]; ok {
			entry.Position = pos
			entries = append(entries, entry)
			pos++
		}
	}

	return entries, nil
}
