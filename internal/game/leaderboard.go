package game

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type LeaderboardEntry struct {
	UserID      int    `json:"user_id"`
	Username    string `json:"username"`
	Avatar      string `json:"avatar"`
	Score       int    `json:"score"`
	XP          int    `json:"xp"`
	Level       int    `json:"level"`
	Rank        string `json:"rank"`
	TotalWins   int    `json:"total_wins"`
	TotalLosses int    `json:"total_losses"`
	Position    int    `json:"position"` // Leaderboard position (1st, 2nd, etc.)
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

// GetGlobalLeaderboard retrieves the global leaderboard
func (s *LeaderboardService) GetGlobalLeaderboard(limit int) ([]LeaderboardEntry, error) {
	ctx := context.Background()

	// Try to get from Redis cache first
	cachedData, err := s.Redis.ZRevRangeWithScores(ctx, globalLeaderboardKey, 0, int64(limit-1)).Result()
	if err == nil && len(cachedData) > 0 {
		return s.parseRedisLeaderboard(cachedData)
	}

	// Cache miss or error - fetch from database
	return s.fetchAndCacheGlobalLeaderboard(limit)
}

// GetClubLeaderboard retrieves leaderboard for a specific club
func (s *LeaderboardService) GetClubLeaderboard(clubID int, limit int) ([]LeaderboardEntry, error) {
	ctx := context.Background()
	key := fmt.Sprintf("%s%d", clubLeaderboardPrefix, clubID)

	// Try Redis cache first
	cachedData, err := s.Redis.ZRevRangeWithScores(ctx, key, 0, int64(limit-1)).Result()
	if err == nil && len(cachedData) > 0 {
		return s.parseRedisLeaderboard(cachedData)
	}

	// Fetch from database
	return s.fetchAndCacheClubLeaderboard(clubID, limit)
}

// GetFriendsLeaderboard retrieves leaderboard for user's friends
func (s *LeaderboardService) GetFriendsLeaderboard(userID int, limit int) ([]LeaderboardEntry, error) {
	query := `
		SELECT 
			u.id, 
			u.username, 
			u.avatar, 
			u.xp,
			u.level,
			u.rank,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(mp.match_id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
		FROM users u
		JOIN friends f ON (
			(f.user_id = $1 AND f.friend_id = u.id) OR
			(f.friend_id = $1 AND f.user_id = u.id)
		)
		LEFT JOIN match_players mp ON u.id = mp.user_id
		LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
		WHERE f.status = 'accepted'
		GROUP BY u.id, u.username, u.avatar, u.xp, u.level, u.rank
		ORDER BY u.xp DESC
		LIMIT $2
	`

	return s.queryLeaderboard(query, userID, limit)
}

// UpdateLeaderboard updates a user's score in leaderboards
func (s *LeaderboardService) UpdateLeaderboard(userID int, scoreToAdd int) error {
	ctx := context.Background()

	// Update global leaderboard in Redis
	err := s.Redis.ZIncrBy(ctx, globalLeaderboardKey, float64(scoreToAdd), strconv.Itoa(userID)).Err()
	if err != nil {
		// If Redis fails, just log and continue (DB is source of truth)
		fmt.Printf("Redis update failed: %v\n", err)
	}

	// Set expiration
	s.Redis.Expire(ctx, globalLeaderboardKey, leaderboardTTL)

	// Update user's clubs leaderboards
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
		s.Redis.ZIncrBy(ctx, key, float64(scoreToAdd), strconv.Itoa(userID))
		s.Redis.Expire(ctx, key, leaderboardTTL)
	}

	return nil
}

// Helper functions

func (s *LeaderboardService) fetchAndCacheGlobalLeaderboard(limit int) ([]LeaderboardEntry, error) {
	query := `
		SELECT 
			u.id, 
			u.username, 
			u.avatar, 
			u.xp,
			u.level,
			u.rank,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(mp.match_id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
		FROM users u
		LEFT JOIN match_players mp ON u.id = mp.user_id
		LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
		GROUP BY u.id, u.username, u.avatar, u.xp, u.level, u.rank
		ORDER BY u.xp DESC
		LIMIT $1
	`

	entries, err := s.queryLeaderboard(query, limit)
	if err != nil {
		return nil, err
	}

	// Cache in Redis
	s.cacheLeaderboard(globalLeaderboardKey, entries)

	return entries, nil
}

func (s *LeaderboardService) fetchAndCacheClubLeaderboard(clubID int, limit int) ([]LeaderboardEntry, error) {
	query := `
		SELECT u.id, u.username, u.avatar, u.xp as score
		FROM users u
		JOIN club_members cm ON u.id = cm.user_id
		WHERE cm.club_id = $1
		ORDER BY u.xp DESC
		LIMIT $2
	`

	entries, err := s.queryLeaderboard(query, clubID, limit)
	if err != nil {
		return nil, err
	}

	// Cache in Redis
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
			&entry.XP,
			&entry.Level,
			&entry.Rank,
			&entry.TotalWins,
			&entry.TotalLosses,
		)
		if err != nil {
			return nil, err
		}
		entry.Score = entry.XP // For compatibility
		entries = append(entries, entry)
		position++
	}

	return entries, nil
}

func (s *LeaderboardService) cacheLeaderboard(key string, entries []LeaderboardEntry) {
	ctx := context.Background()

	// Clear existing data
	s.Redis.Del(ctx, key)

	// Add entries
	for _, entry := range entries {
		s.Redis.ZAdd(ctx, key, redis.Z{
			Score:  float64(entry.Score),
			Member: strconv.Itoa(entry.UserID),
		})
	}

	// Set expiration
	s.Redis.Expire(ctx, key, leaderboardTTL)
}

func (s *LeaderboardService) parseRedisLeaderboard(data []redis.Z) ([]LeaderboardEntry, error) {
	entries := []LeaderboardEntry{}

	for i, z := range data {
		userIDStr, ok := z.Member.(string)
		if !ok {
			continue
		}

		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			continue
		}

		// Fetch user details from DB with stats
		var username, avatar, rank string
		var xp, level, total_wins, total_losses int
		query := `
			SELECT u.username, u.avatar, u.xp, u.level, u.rank,
			COALESCE(SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_wins,
			COALESCE(COUNT(mp.match_id) - SUM(CASE WHEN mp.user_id = m.winner_id THEN 1 ELSE 0 END), 0) as total_losses
			FROM users u
			LEFT JOIN match_players mp ON u.id = mp.user_id
			LEFT JOIN matches m ON mp.match_id = m.id AND m.status = 'completed'
			WHERE u.id = $1
			GROUP BY u.username, u.avatar, u.xp, u.level, u.rank
		`
		err = s.DB.QueryRow(query, userID).Scan(&username, &avatar, &xp, &level, &rank, &total_wins, &total_losses)
		if err != nil {
			continue
		}
		
		entries = append(entries, LeaderboardEntry{
			UserID:      userID,
			Username:    username,
			Avatar:      avatar,
			Score:       int(z.Score),
			XP:          xp,
			Level:       level,
			Rank:        rank,
			TotalWins:   total_wins,
			TotalLosses: total_losses,
			Position:    i + 1,
		})
	}

	return entries, nil
}
