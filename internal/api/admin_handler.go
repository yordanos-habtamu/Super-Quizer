package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/llm"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

type AdminHandler struct {
	db                  *sql.DB
	redis               *redis.Client
	hub                 *game.Hub
	gameRoomService     *game.GameRoomService
	lobbyService        *game.LobbyService
	matchmakingService  *game.MatchmakingService
	leaderboardService  *game.LeaderboardService
	llmService          *llm.LLMService
	startedAt           time.Time
}

func NewAdminHandler(
	db *sql.DB,
	rdb *redis.Client,
	hub *game.Hub,
	gameRoomService *game.GameRoomService,
	lobbyService *game.LobbyService,
	matchmakingService *game.MatchmakingService,
	leaderboardService *game.LeaderboardService,
	llmService *llm.LLMService,
) *AdminHandler {
	return &AdminHandler{
		db:                 db,
		redis:              rdb,
		hub:                hub,
		gameRoomService:    gameRoomService,
		lobbyService:       lobbyService,
		matchmakingService: matchmakingService,
		leaderboardService: leaderboardService,
		llmService:         llmService,
		startedAt:          time.Now().UTC(),
	}
}

type adminKPIs struct {
	TotalUsers         int `json:"total_users"`
	NewUsers7d         int `json:"new_users_7d"`
	AdminCount         int `json:"admin_count"`
	TotalQuizzes       int `json:"total_quizzes"`
	AIQuizzes          int `json:"ai_quizzes"`
	TotalClubs         int `json:"total_clubs"`
	TotalMatches       int `json:"total_matches"`
	Matches24h         int `json:"matches_24h"`
	OnlineUsers        int `json:"online_users"`
	InMatchUsers       int `json:"in_match_users"`
	LiveMatchesCount   int `json:"live_matches_count"`
	ActiveLobbiesCount int `json:"active_lobbies_count"`
	QueuedPlayersCount int `json:"queued_players_count"`
	OverallAccuracy    int `json:"overall_accuracy"`
	AvgResponseMs      int `json:"avg_response_ms"`
}

type adminLLMProviderInfo struct {
	Provider     string `json:"provider"`
	DefaultModel string `json:"default_model"`
	HasServerKey bool   `json:"has_server_key"`
	UserKeys     int    `json:"user_keys"`
}

type adminSystemInfo struct {
	PostgresOK    bool                   `json:"postgres_ok"`
	RedisOK       bool                   `json:"redis_ok"`
	UptimeSeconds int64                  `json:"uptime_seconds"`
	ActiveSeason  string                 `json:"active_season"`
	LLMProviders  []adminLLMProviderInfo `json:"llm_providers"`
}

type adminLiveState struct {
	Matches []game.LiveMatchSnapshot `json:"matches"`
	Lobbies []game.Lobby             `json:"lobbies"`
	Queues  []game.QueueSnapshot     `json:"queues"`
}

type adminMatchTypeStat struct {
	MatchType string `json:"match_type"`
	Count     int    `json:"count"`
}

type adminDailyMatchStat struct {
	Date    string `json:"date"`
	Label   string `json:"label"`
	Matches int    `json:"matches"`
}

type adminCategoryStat struct {
	Category      string `json:"category"`
	MatchesPlayed int    `json:"matches_played"`
	Accuracy      int    `json:"accuracy"`
	AvgScore      int    `json:"avg_score"`
}

type adminTopQuiz struct {
	QuizID      int    `json:"quiz_id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Difficulty  string `json:"difficulty"`
	AIGenerated bool   `json:"ai_generated"`
	Plays       int    `json:"plays"`
}

type adminRecentMatch struct {
	MatchID     int        `json:"match_id"`
	QuizTitle   string     `json:"quiz_title"`
	Category    string     `json:"category"`
	MatchType   string     `json:"match_type"`
	Winner      string     `json:"winner"`
	PlayerCount int        `json:"player_count"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type adminAnalytics struct {
	MatchesByType     []adminMatchTypeStat  `json:"matches_by_type"`
	DailyMatches      []adminDailyMatchStat `json:"daily_matches"`
	CategoryBreakdown []adminCategoryStat   `json:"category_breakdown"`
	TopQuizzes        []adminTopQuiz        `json:"top_quizzes"`
}

// GetOverview returns live activity, platform KPIs, analytics, recent matches, and system health.
func (h *AdminHandler) GetOverview(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var kpis adminKPIs
	if h.db != nil {
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&kpis.TotalUsers)
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE created_at >= NOW() - INTERVAL '7 days'`).Scan(&kpis.NewUsers7d)
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE is_admin = true`).Scan(&kpis.AdminCount)
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quizzes`).Scan(&kpis.TotalQuizzes)
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM quizzes WHERE ai_generated = true`).Scan(&kpis.AIQuizzes)
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM clubs`).Scan(&kpis.TotalClubs)
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM matches WHERE status = 'completed'`).Scan(&kpis.TotalMatches)
		_ = h.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM matches WHERE status = 'completed' AND completed_at >= NOW() - INTERVAL '24 hours'`).Scan(&kpis.Matches24h)
	}

	// Live WebSocket / Matches / Lobbies / Queues
	live := adminLiveState{
		Matches: []game.LiveMatchSnapshot{},
		Lobbies: []game.Lobby{},
		Queues:  []game.QueueSnapshot{},
	}
	if h.hub != nil {
		online, inMatch, _ := h.hub.GetOnlineSummary()
		kpis.OnlineUsers = online
		kpis.InMatchUsers = inMatch
	}
	if h.gameRoomService != nil {
		live.Matches = h.gameRoomService.ListActiveMatches()
		kpis.LiveMatchesCount = len(live.Matches)
	}
	if h.lobbyService != nil {
		live.Lobbies = h.lobbyService.ListActiveLobbies()
		kpis.ActiveLobbiesCount = len(live.Lobbies)
	}
	if h.matchmakingService != nil {
		queues := h.matchmakingService.ListActiveQueues()
		for i := range queues {
			kpis.QueuedPlayersCount += queues[i].WaitingCount
			if h.db != nil && queues[i].QuizTitle == "" {
				var title string
				if err := h.db.QueryRowContext(ctx, `SELECT title FROM quizzes WHERE id = $1`, queues[i].QuizID).Scan(&title); err == nil {
					queues[i].QuizTitle = title
				}
			}
		}
		live.Queues = queues
	}

	// Platform accuracy, avg response time, and category mastery across completed matches
	analytics := adminAnalytics{
		MatchesByType:     []adminMatchTypeStat{},
		DailyMatches:      []adminDailyMatchStat{},
		CategoryBreakdown: []adminCategoryStat{},
		TopQuizzes:        []adminTopQuiz{},
	}

	if h.db != nil {
		// Matches by type
		if rows, err := h.db.QueryContext(ctx, `
			SELECT match_type, COUNT(*)
			FROM matches
			WHERE status = 'completed'
			GROUP BY match_type
			ORDER BY COUNT(*) DESC
		`); err == nil {
			for rows.Next() {
				var st adminMatchTypeStat
				if rows.Scan(&st.MatchType, &st.Count) == nil {
					analytics.MatchesByType = append(analytics.MatchesByType, st)
				}
			}
			rows.Close()
		}

		// Last 7 days matches per day (fill gaps with 0)
		dayCounts := make(map[string]int, 7)
		if rows, err := h.db.QueryContext(ctx, `
			SELECT TO_CHAR(DATE(completed_at), 'YYYY-MM-DD') AS d, COUNT(*)
			FROM matches
			WHERE status = 'completed' AND completed_at >= CURRENT_DATE - INTERVAL '6 days'
			GROUP BY DATE(completed_at)
		`); err == nil {
			for rows.Next() {
				var d string
				var cnt int
				if rows.Scan(&d, &cnt) == nil {
					dayCounts[d] = cnt
				}
			}
			rows.Close()
		}
		today := time.Now().UTC()
		for i := 6; i >= 0; i-- {
			day := today.AddDate(0, 0, -i)
			iso := day.Format("2006-01-02")
			analytics.DailyMatches = append(analytics.DailyMatches, adminDailyMatchStat{
				Date:    iso,
				Label:   day.Format("Mon"),
				Matches: dayCounts[iso],
			})
		}

		// Top quizzes by play count
		if rows, err := h.db.QueryContext(ctx, `
			SELECT q.id, q.title, COALESCE(q.category, 'General'), COALESCE(q.difficulty, 'medium'),
			       COALESCE(q.ai_generated, false), COUNT(m.id) AS plays
			FROM quizzes q
			LEFT JOIN matches m ON m.quiz_id = q.id AND m.status = 'completed'
			GROUP BY q.id
			ORDER BY plays DESC, q.id ASC
			LIMIT 8
		`); err == nil {
			for rows.Next() {
				var tq adminTopQuiz
				if rows.Scan(&tq.QuizID, &tq.Title, &tq.Category, &tq.Difficulty, &tq.AIGenerated, &tq.Plays) == nil {
					analytics.TopQuizzes = append(analytics.TopQuizzes, tq)
				}
			}
			rows.Close()
		}

		// Category accuracy & global accuracy / response speed
		type catAgg struct {
			matches   map[int]bool
			scoreSum  int
			scoreCnt  int
			answered  int
			correct   int
		}
		catMap := make(map[string]*catAgg)
		totalAnswered := 0
		totalCorrect := 0
		totalTimeMs := 0
		timedAnswers := 0

		if rows, err := h.db.QueryContext(ctx, `
			SELECT m.id, COALESCE(q.category, 'General'), mp.score, COALESCE(mp.answers, '[]'::jsonb)
			FROM match_players mp
			JOIN matches m ON mp.match_id = m.id
			LEFT JOIN quizzes q ON m.quiz_id = q.id
			WHERE m.status = 'completed'
		`); err == nil {
			for rows.Next() {
				var mid, score int
				var cat string
				var answersRaw []byte
				if rows.Scan(&mid, &cat, &score, &answersRaw) != nil {
					continue
				}
				agg, ok := catMap[cat]
				if !ok {
					agg = &catAgg{matches: make(map[int]bool)}
					catMap[cat] = agg
				}
				agg.matches[mid] = true
				agg.scoreSum += score
				agg.scoreCnt++

				var records []game.AnswerRecord
				if json.Unmarshal(answersRaw, &records) == nil {
					for _, rec := range records {
						agg.answered++
						totalAnswered++
						if rec.Correct {
							agg.correct++
							totalCorrect++
						}
						if rec.TimeMs > 0 {
							totalTimeMs += rec.TimeMs
							timedAnswers++
						}
					}
				}
			}
			rows.Close()
		}

		if totalAnswered > 0 {
			kpis.OverallAccuracy = int(float64(totalCorrect) / float64(totalAnswered) * 100)
		}
		if timedAnswers > 0 {
			kpis.AvgResponseMs = totalTimeMs / timedAnswers
		}
		for cat, agg := range catMap {
			acc := 0
			if agg.answered > 0 {
				acc = int(float64(agg.correct) / float64(agg.answered) * 100)
			}
			avgScore := 0
			if agg.scoreCnt > 0 {
				avgScore = agg.scoreSum / agg.scoreCnt
			}
			analytics.CategoryBreakdown = append(analytics.CategoryBreakdown, adminCategoryStat{
				Category:      cat,
				MatchesPlayed: len(agg.matches),
				Accuracy:      acc,
				AvgScore:      avgScore,
			})
		}
		sort.Slice(analytics.CategoryBreakdown, func(i, j int) bool {
			return analytics.CategoryBreakdown[i].MatchesPlayed > analytics.CategoryBreakdown[j].MatchesPlayed
		})
	}

	// Recent completed matches
	recentMatches := []adminRecentMatch{}
	if h.db != nil {
		if rows, err := h.db.QueryContext(ctx, `
			SELECT m.id, COALESCE(q.title, 'Trivia Quiz'), COALESCE(q.category, 'General'),
			       m.match_type, COALESCE(w.username, '—'),
			       (SELECT COUNT(*) FROM match_players mp WHERE mp.match_id = m.id) AS player_count,
			       m.completed_at
			FROM matches m
			LEFT JOIN quizzes q ON m.quiz_id = q.id
			LEFT JOIN users w ON m.winner_id = w.id
			WHERE m.status = 'completed'
			ORDER BY m.completed_at DESC NULLS LAST, m.id DESC
			LIMIT 10
		`); err == nil {
			for rows.Next() {
				var rm adminRecentMatch
				var completedAt sql.NullTime
				if rows.Scan(&rm.MatchID, &rm.QuizTitle, &rm.Category, &rm.MatchType, &rm.Winner, &rm.PlayerCount, &completedAt) == nil {
					if completedAt.Valid {
						t := completedAt.Time
						rm.CompletedAt = &t
					}
					recentMatches = append(recentMatches, rm)
				}
			}
			rows.Close()
		}
	}

	// System health & LLM provider configuration
	sys := adminSystemInfo{
		PostgresOK:    h.db != nil && h.db.PingContext(ctx) == nil,
		RedisOK:       h.redis != nil && h.redis.Ping(ctx).Err() == nil,
		UptimeSeconds: int64(time.Since(h.startedAt).Seconds()),
		ActiveSeason:  "Season 1",
		LLMProviders:  []adminLLMProviderInfo{},
	}
	if h.leaderboardService != nil {
		sys.ActiveSeason = h.leaderboardService.GetActiveSeasonName()
	}

	byokCounts := make(map[string]int)
	if h.db != nil {
		if rows, err := h.db.QueryContext(ctx, `SELECT provider, COUNT(*) FROM llm_api_keys GROUP BY provider`); err == nil {
			for rows.Next() {
				var p string
				var cnt int
				if rows.Scan(&p, &cnt) == nil {
					byokCounts[p] = cnt
				}
			}
			rows.Close()
		}
	}
	for _, prov := range []string{"gemini", "openai", "anthropic"} {
		hasServerKey := false
		if h.llmService != nil && h.llmService.ServerKeys != nil {
			hasServerKey = h.llmService.ServerKeys[prov] != ""
		}
		sys.LLMProviders = append(sys.LLMProviders, adminLLMProviderInfo{
			Provider:     prov,
			DefaultModel: llm.DefaultModelFor(prov),
			HasServerKey: hasServerKey,
			UserKeys:     byokCounts[prov],
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"system":         sys,
		"kpis":           kpis,
		"live":           live,
		"analytics":      analytics,
		"recent_matches": recentMatches,
		"generated_at":   time.Now().UTC(),
	})
}

type adminUserRow struct {
	ID            int       `json:"id"`
	Username      string    `json:"username"`
	Email         string    `json:"email"`
	Avatar        string    `json:"avatar"`
	Level         int       `json:"level"`
	TotalXP       int       `json:"total_xp"`
	EloRating     int       `json:"elo_rating"`
	EloTier       string    `json:"elo_tier"`
	IsAdmin       bool      `json:"is_admin"`
	Online        bool      `json:"online"`
	MatchesPlayed int       `json:"matches_played"`
	Wins          int       `json:"wins"`
	CreatedAt     time.Time `json:"created_at"`
}

// ListUsers returns searchable platform users with activity metrics and live online status.
func (h *AdminHandler) ListUsers(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil || limit <= 0 || limit > 100 {
		limit = 50
	}

	var onlineIDs map[int]bool
	if h.hub != nil {
		_, _, onlineIDs = h.hub.GetOnlineSummary()
	}

	query := `
		SELECT
			u.id, u.username, u.email, COALESCE(u.avatar, ''), u.level, u.total_xp,
			u.elo_rating, u.is_admin, u.created_at,
			COUNT(DISTINCT m.id) AS matches_played,
			COALESCE(SUM(CASE WHEN m.winner_id = u.id THEN 1 ELSE 0 END), 0) AS wins
		FROM users u
		LEFT JOIN match_players mp ON mp.user_id = u.id
		LEFT JOIN matches m ON m.id = mp.match_id AND m.status = 'completed'
		WHERE ($1 = '' OR LOWER(u.username) LIKE '%' || LOWER($1) || '%' OR LOWER(u.email) LIKE '%' || LOWER($1) || '%')
		GROUP BY u.id
		ORDER BY u.is_admin DESC, u.total_xp DESC, u.id ASC
		LIMIT $2
	`
	rows, err := h.db.Query(query, q, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
		return
	}
	defer rows.Close()

	list := []adminUserRow{}
	for rows.Next() {
		var u adminUserRow
		if err := rows.Scan(
			&u.ID, &u.Username, &u.Email, &u.Avatar, &u.Level, &u.TotalXP,
			&u.EloRating, &u.IsAdmin, &u.CreatedAt, &u.MatchesPlayed, &u.Wins,
		); err != nil {
			continue
		}
		u.EloTier = users.ComputeEloTier(u.EloRating)
		u.Online = onlineIDs[u.ID]
		list = append(list, u)
	}

	c.JSON(http.StatusOK, list)
}

type setAdminRequest struct {
	IsAdmin bool `json:"is_admin"`
}

// SetUserAdmin grants or revokes platform admin privileges for a user.
func (h *AdminHandler) SetUserAdmin(c *gin.Context) {
	actorID, _ := c.Get("userID")
	targetID, err := strconv.Atoi(c.Param("id"))
	if err != nil || targetID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req setAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if targetID == actorID.(int) && !req.IsAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot revoke your own admin access"})
		return
	}

	res, err := h.db.Exec(`UPDATE users SET is_admin = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`, req.IsAdmin, targetID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user role"})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": targetID, "is_admin": req.IsAdmin})
}

type adminQuizRow struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Category      string    `json:"category"`
	Difficulty    string    `json:"difficulty"`
	IsPublic      bool      `json:"is_public"`
	AIGenerated   bool      `json:"ai_generated"`
	CreatorName   string    `json:"creator_name"`
	QuestionCount int       `json:"question_count"`
	Plays         int       `json:"plays"`
	CreatedAt     time.Time `json:"created_at"`
}

// ListQuizzes lists all platform quizzes (including private and club decks) for admin moderation.
func (h *AdminHandler) ListQuizzes(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil || limit <= 0 || limit > 100 {
		limit = 50
	}

	query := `
		SELECT
			q.id, q.title, COALESCE(q.category, 'General'), COALESCE(q.difficulty, 'medium'),
			q.is_public, COALESCE(q.ai_generated, false),
			COALESCE(u.username, 'Built-in') AS creator_name,
			COALESCE(jsonb_array_length(q.questions), 0) AS question_count,
			COUNT(DISTINCT m.id) AS plays,
			q.created_at
		FROM quizzes q
		LEFT JOIN users u ON q.creator_id = u.id
		LEFT JOIN matches m ON m.quiz_id = q.id AND m.status = 'completed'
		WHERE ($1 = '' OR LOWER(q.title) LIKE '%' || LOWER($1) || '%' OR LOWER(COALESCE(q.category, '')) LIKE '%' || LOWER($1) || '%')
		GROUP BY q.id, u.username
		ORDER BY plays DESC, q.created_at DESC
		LIMIT $2
	`
	rows, err := h.db.Query(query, q, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch quizzes"})
		return
	}
	defer rows.Close()

	list := []adminQuizRow{}
	for rows.Next() {
		var row adminQuizRow
		if err := rows.Scan(
			&row.ID, &row.Title, &row.Category, &row.Difficulty,
			&row.IsPublic, &row.AIGenerated, &row.CreatorName,
			&row.QuestionCount, &row.Plays, &row.CreatedAt,
		); err != nil {
			continue
		}
		list = append(list, row)
	}

	c.JSON(http.StatusOK, list)
}

// DeleteQuiz deletes any quiz on the platform as an admin moderation action.
func (h *AdminHandler) DeleteQuiz(c *gin.Context) {
	quizID, err := strconv.Atoi(c.Param("id"))
	if err != nil || quizID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	res, err := h.db.Exec(`DELETE FROM quizzes WHERE id = $1`, quizID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete quiz"})
		return
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Quiz removed"})
}

type adminClubRow struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Visibility  string    `json:"visibility"`
	InviteCode  string    `json:"invite_code"`
	OwnerName   string    `json:"owner_name"`
	MemberCount int       `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// ListClubs lists all platform clubs (public & private) for admin visibility.
func (h *AdminHandler) ListClubs(c *gin.Context) {
	query := `
		SELECT
			c.id, c.name, COALESCE(c.description, ''), COALESCE(c.visibility, 'public'),
			COALESCE(c.invite_code, ''), COALESCE(u.username, '—') AS owner_name,
			COUNT(cm.id) AS member_count, c.created_at
		FROM clubs c
		LEFT JOIN users u ON c.owner_id = u.id
		LEFT JOIN club_members cm ON cm.club_id = c.id
		GROUP BY c.id, u.username
		ORDER BY member_count DESC, c.created_at DESC
		LIMIT 100
	`
	rows, err := h.db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch clubs"})
		return
	}
	defer rows.Close()

	list := []adminClubRow{}
	for rows.Next() {
		var row adminClubRow
		if err := rows.Scan(
			&row.ID, &row.Name, &row.Description, &row.Visibility,
			&row.InviteCode, &row.OwnerName, &row.MemberCount, &row.CreatedAt,
		); err != nil {
			continue
		}
		list = append(list, row)
	}

	c.JSON(http.StatusOK, list)
}
