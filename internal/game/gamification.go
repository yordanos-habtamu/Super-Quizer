package game

import (
	"database/sql"
	"time"
)

type Achievement struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	XPReward    int    `json:"xp_reward"`
	Unlocked    bool   `json:"unlocked,omitempty"`
	UnlockedAt  *time.Time `json:"unlocked_at,omitempty"`
}

type Streak struct {
	CurrentWinStreak  int       `json:"current_win_streak"`
	LongestWinStreak  int       `json:"longest_win_streak"`
	DailyLoginStreak  int       `json:"daily_login_streak"`
	LastLogin         *time.Time `json:"last_login"`
}

type GamificationService struct {
	DB *sql.DB
}

// CalculateXP calculates XP earned from a match
func (s *GamificationService) CalculateXP(correctAnswers int, totalQuestions int, timeTaken int, won bool, streak int) int {
	// Base XP per correct answer
	baseXP := correctAnswers * 10
	
	// Win bonus
	winBonus := 0
	if won {
		winBonus = 50
	}
	
	// Speed bonus (max 5 seconds per question)
	optimalTime := totalQuestions * 5
	speedBonus := 0
	if timeTaken < optimalTime {
		speedBonus = (optimalTime - timeTaken) * 2
	}
	
	totalXP := baseXP + winBonus + speedBonus
	
	// Streak multiplier
	if streak >= 3 {
		totalXP = int(float64(totalXP) * 1.5)
	}
	
	return totalXP
}

// GetUserAchievements retrieves all achievements for a user
func (s *GamificationService) GetUserAchievements(userID int) ([]Achievement, error) {
	query := `
		SELECT a.id, a.name, a.description, a.icon, a.xp_reward,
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

// UpdateStreak updates user's win streak
func (s *GamificationService) UpdateStreak(userID int, won bool) error {
	// Get or create streak record
	var currentStreak, longestStreak int
	query := `SELECT current_win_streak, longest_win_streak FROM streaks WHERE user_id = $1`
	err := s.DB.QueryRow(query, userID).Scan(&currentStreak, &longestStreak)
	
	if err == sql.ErrNoRows {
		// Create new streak record
		insertQuery := `
			INSERT INTO streaks (user_id, current_win_streak, longest_win_streak, last_login)
			VALUES ($1, $2, $3, CURRENT_DATE)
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
	
	// Update streak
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
		// Return empty streak
		return &Streak{}, nil
	} else if err != nil {
		return nil, err
	}
	
	if lastLogin.Valid {
		streak.LastLogin = &lastLogin.Time
	}
	
	return streak, nil
}

// SeedAchievements creates default achievements (call this once during setup)
func (s *GamificationService) SeedAchievements() error {
	achievements := []struct {
		name        string
		description string
		xpReward    int
	}{
		{"First Win", "Win your first match", 50},
		{"Streak Master", "Win 5 matches in a row", 200},
		{"Quiz Creator", "Create your first quiz", 100},
		{"Social Butterfly", "Add 10 friends", 150},
		{"Club Founder", "Create a club", 100},
		{"Trivia Expert", "Answer 100 questions correctly", 300},
		{"Speed Demon", "Complete a quiz in under 30 seconds", 200},
		{"Perfect Score", "Get 100% on a quiz", 150},
	}
	
	for _, ach := range achievements {
		query := `
			INSERT INTO achievements (name, description, xp_reward, icon)
			VALUES ($1, $2, $3, '')
			ON CONFLICT DO NOTHING
		`
		_, err := s.DB.Exec(query, ach.name, ach.description, ach.xpReward)
		if err != nil {
			return err
		}
	}
	
	return nil
}
