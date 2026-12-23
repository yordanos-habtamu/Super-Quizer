package game

import (
	"database/sql"
	"encoding/json"
	"log"
	"time"
)

type Achievement struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Icon        string     `json:"icon"`
	XPReward    int        `json:"xp_reward"`
	Unlocked    bool       `json:"unlocked"`
	UnlockedAt  *time.Time `json:"unlocked_at,omitempty"`
}

type UnlockCondition struct {
	Metric string `json:"metric"`
	Target int    `json:"target"`
}

type UserAchievementSnapshot struct {
	Wins             int
	LongestWinStreak int
	QuizzesCreated   int
	FriendsCount     int
	ClubsCreated     int
	CorrectAnswers   int
	MatchDurationSec int  // >0 when evaluated right after finishing a match
	PerfectQuiz      bool // true when user got 100% on a completed match
}

type Streak struct {
	CurrentWinStreak int        `json:"current_win_streak"`
	LongestWinStreak int        `json:"longest_win_streak"`
	DailyLoginStreak int        `json:"daily_login_streak"`
	LastLogin        *time.Time `json:"last_login"`
}

type GamificationService struct {
	DB         *sql.DB
	Hub        *Hub
	OnXPReward func(userID int, xp int)
}

// EvaluateCondition checks if a single achievement unlock_condition is satisfied by a user snapshot.
func EvaluateCondition(cond UnlockCondition, snap UserAchievementSnapshot) bool {
	if cond.Target <= 0 {
		return false
	}
	switch cond.Metric {
	case "wins":
		return snap.Wins >= cond.Target
	case "win_streak":
		return snap.LongestWinStreak >= cond.Target
	case "quizzes_created":
		return snap.QuizzesCreated >= cond.Target
	case "friends_count":
		return snap.FriendsCount >= cond.Target
	case "clubs_created":
		return snap.ClubsCreated >= cond.Target
	case "correct_answers":
		return snap.CorrectAnswers >= cond.Target
	case "fast_match_seconds":
		return snap.MatchDurationSec > 0 && snap.MatchDurationSec <= cond.Target
	case "perfect_quiz":
		return snap.PerfectQuiz
	default:
		return false
	}
}

// CalculateXP calculates XP earned from a match
func (s *GamificationService) CalculateXP(correctAnswers int, totalQuestions int, timeTaken int, won bool, streak int) int {
	baseXP := correctAnswers * 10

	winBonus := 0
	if won {
		winBonus = 50
	}

	optimalTime := totalQuestions * 5
	speedBonus := 0
	if timeTaken < optimalTime {
		speedBonus = (optimalTime - timeTaken) * 2
	}

	totalXP := baseXP + winBonus + speedBonus

	if streak >= 3 {
		totalXP = int(float64(totalXP) * 1.5)
	}

	return totalXP
}

// GetUserAchievements retrieves all achievements for a user with unlock status
func (s *GamificationService) GetUserAchievements(userID int) ([]Achievement, error) {
	query := `
		SELECT a.id, a.name, COALESCE(a.description, ''), COALESCE(a.icon, '🏅'), a.xp_reward,
		       ua.unlocked_at
		FROM achievements a
		LEFT JOIN user_achievements ua ON a.id = ua.achievement_id AND ua.user_id = $1
		ORDER BY a.id
	`

	rows, err := s.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	achievements := []Achievement{}
	for rows.Next() {
		achievement := Achievement{}
		var unlockedAt sql.NullTime

		err := rows.Scan(
			&achievement.ID, &achievement.Name, &achievement.Description,
			&achievement.Icon, &achievement.XPReward, &unlockedAt,
		)
		if err != nil {
			return nil, err
		}

		if unlockedAt.Valid {
			achievement.Unlocked = true
			achievement.UnlockedAt = &unlockedAt.Time
		}

		achievements = append(achievements, achievement)
	}

	return achievements, nil
}

// CheckAndUnlockAchievements evaluates all locked achievements for userID, unlocks qualifying ones,
// awards bonus XP, and pushes real-time WebSocket notifications.
func (s *GamificationService) CheckAndUnlockAchievements(userID int, matchDurationSec int, perfectQuiz bool) ([]Achievement, error) {
	if s.DB == nil {
		return nil, nil
	}

	snap, err := s.loadUserSnapshot(userID)
	if err != nil {
		return nil, err
	}
	snap.MatchDurationSec = matchDurationSec
	snap.PerfectQuiz = perfectQuiz

	// Fetch achievements not yet unlocked by this user
	lockedQuery := `
		SELECT a.id, a.name, COALESCE(a.description, ''), COALESCE(a.icon, '🏅'),
		       a.xp_reward, COALESCE(a.unlock_condition, '{}'::jsonb)
		FROM achievements a
		WHERE NOT EXISTS (
			SELECT 1 FROM user_achievements ua
			WHERE ua.achievement_id = a.id AND ua.user_id = $1
		)
	`

	rows, err := s.DB.Query(lockedQuery, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type candidate struct {
		ach  Achievement
		cond UnlockCondition
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		var condBytes []byte
		if err := rows.Scan(
			&c.ach.ID, &c.ach.Name, &c.ach.Description,
			&c.ach.Icon, &c.ach.XPReward, &condBytes,
		); err != nil {
			return nil, err
		}
		if json.Unmarshal(condBytes, &c.cond) == nil {
			candidates = append(candidates, c)
		}
	}

	unlocked := []Achievement{}
	now := time.Now().UTC()
	for _, c := range candidates {
		if !EvaluateCondition(c.cond, snap) {
			continue
		}

		res, err := s.DB.Exec(
			`INSERT INTO user_achievements (user_id, achievement_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			userID, c.ach.ID,
		)
		if err != nil {
			log.Printf("Failed to unlock achievement %d for user %d: %v", c.ach.ID, userID, err)
			continue
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			continue
		}

		c.ach.Unlocked = true
		c.ach.UnlockedAt = &now
		unlocked = append(unlocked, c.ach)

		if s.OnXPReward != nil && c.ach.XPReward > 0 {
			s.OnXPReward(userID, c.ach.XPReward)
		}

		if s.Hub != nil {
			if client, ok := s.Hub.GetClient(userID); ok {
				_ = client.SendMessage(MsgTypeAchievementUnlocked, c.ach)
			}
		}
	}

	return unlocked, nil
}

func (s *GamificationService) loadUserSnapshot(userID int) (UserAchievementSnapshot, error) {
	var snap UserAchievementSnapshot

	query := `
		SELECT
			(SELECT COUNT(*) FROM matches WHERE winner_id = $1 AND status = 'completed'),
			COALESCE((SELECT longest_win_streak FROM streaks WHERE user_id = $1), 0),
			(SELECT COUNT(*) FROM quizzes WHERE creator_id = $1),
			(SELECT COUNT(*) FROM friends WHERE status = 'accepted' AND (user_id = $1 OR friend_id = $1)),
			(SELECT COUNT(*) FROM clubs WHERE owner_id = $1),
			COALESCE((SELECT total_correct_answers FROM users WHERE id = $1), 0)
	`
	err := s.DB.QueryRow(query, userID).Scan(
		&snap.Wins,
		&snap.LongestWinStreak,
		&snap.QuizzesCreated,
		&snap.FriendsCount,
		&snap.ClubsCreated,
		&snap.CorrectAnswers,
	)
	return snap, err
}

// UpdateStreak updates user's win streak
func (s *GamificationService) UpdateStreak(userID int, won bool) error {
	if s.DB == nil {
		return nil
	}
	var currentStreak, longestStreak int
	query := `SELECT current_win_streak, longest_win_streak FROM streaks WHERE user_id = $1`
	err := s.DB.QueryRow(query, userID).Scan(&currentStreak, &longestStreak)

	if err == sql.ErrNoRows {
		insertQuery := `
			INSERT INTO streaks (user_id, current_win_streak, longest_win_streak, daily_login_streak, last_login)
			VALUES ($1, $2, $3, 1, CURRENT_DATE)
		`
		if won {
			currentStreak = 1
			longestStreak = 1
		}
		_, err = s.DB.Exec(insertQuery, userID, currentStreak, longestStreak)
		return err
	} else if err != nil {
		return err
	}

	if won {
		currentStreak++
		if currentStreak > longestStreak {
			longestStreak = currentStreak
		}
	} else {
		currentStreak = 0
	}

	updateQuery := `
		UPDATE streaks 
		SET current_win_streak = $1, longest_win_streak = $2, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = $3
	`
	_, err = s.DB.Exec(updateQuery, currentStreak, longestStreak, userID)
	return err
}

// UpdateDailyLoginStreak updates a user's consecutive daily login counter.
func (s *GamificationService) UpdateDailyLoginStreak(userID int) error {
	if s.DB == nil {
		return nil
	}

	var dailyStreak int
	var lastLogin sql.NullTime
	err := s.DB.QueryRow(
		`SELECT daily_login_streak, last_login FROM streaks WHERE user_id = $1`,
		userID,
	).Scan(&dailyStreak, &lastLogin)

	if err == sql.ErrNoRows {
		_, err = s.DB.Exec(
			`INSERT INTO streaks (user_id, daily_login_streak, last_login) VALUES ($1, 1, CURRENT_DATE)`,
			userID,
		)
		return err
	}
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if lastLogin.Valid {
		lastDate := time.Date(lastLogin.Time.Year(), lastLogin.Time.Month(), lastLogin.Time.Day(), 0, 0, 0, 0, time.UTC)
		daysDiff := int(today.Sub(lastDate).Hours() / 24)
		if daysDiff == 0 {
			return nil // Already counted today
		}
		if daysDiff == 1 {
			dailyStreak++
		} else {
			dailyStreak = 1
		}
	} else {
		dailyStreak = 1
	}

	_, err = s.DB.Exec(
		`UPDATE streaks SET daily_login_streak = $1, last_login = CURRENT_DATE, updated_at = CURRENT_TIMESTAMP WHERE user_id = $2`,
		dailyStreak, userID,
	)
	return err
}

// GetUserStreak retrieves user's streak information
func (s *GamificationService) GetUserStreak(userID int) (*Streak, error) {
	query := `
		SELECT current_win_streak, longest_win_streak, daily_login_streak, last_login
		FROM streaks WHERE user_id = $1
	`

	streak := &Streak{}
	var lastLogin sql.NullTime

	err := s.DB.QueryRow(query, userID).Scan(
		&streak.CurrentWinStreak, &streak.LongestWinStreak,
		&streak.DailyLoginStreak, &lastLogin,
	)

	if err == sql.ErrNoRows {
		return &Streak{}, nil
	} else if err != nil {
		return nil, err
	}

	if lastLogin.Valid {
		streak.LastLogin = &lastLogin.Time
	}

	return streak, nil
}

// SeedAchievements creates or updates default achievements idempotently.
func (s *GamificationService) SeedAchievements() error {
	achievements := []struct {
		name        string
		description string
		icon        string
		condition   string
		xpReward    int
	}{
		{"First Win", "Win your first match", "🏆", `{"metric":"wins","target":1}`, 50},
		{"Streak Master", "Win 5 matches in a row", "🔥", `{"metric":"win_streak","target":5}`, 200},
		{"Quiz Creator", "Create your first quiz", "✍️", `{"metric":"quizzes_created","target":1}`, 100},
		{"Social Butterfly", "Add 10 friends", "🦋", `{"metric":"friends_count","target":10}`, 150},
		{"Club Founder", "Create a club", "🏰", `{"metric":"clubs_created","target":1}`, 100},
		{"Trivia Expert", "Answer 100 questions correctly", "🧠", `{"metric":"correct_answers","target":100}`, 300},
		{"Speed Demon", "Complete a quiz in under 30 seconds", "⚡", `{"metric":"fast_match_seconds","target":30}`, 200},
		{"Perfect Score", "Get 100% on a quiz", "💯", `{"metric":"perfect_quiz","target":1}`, 150},
	}

	for _, ach := range achievements {
		query := `
			INSERT INTO achievements (name, description, icon, unlock_condition, xp_reward)
			VALUES ($1, $2, $3, $4::jsonb, $5)
			ON CONFLICT (name) DO UPDATE
			SET description = EXCLUDED.description,
			    icon = EXCLUDED.icon,
			    unlock_condition = EXCLUDED.unlock_condition,
			    xp_reward = EXCLUDED.xp_reward
		`
		if _, err := s.DB.Exec(query, ach.name, ach.description, ach.icon, ach.condition, ach.xpReward); err != nil {
			return err
		}
	}

	return nil
}
