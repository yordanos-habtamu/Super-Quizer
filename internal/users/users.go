package users

import (
	"database/sql"
	"time"
)

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Avatar    string    `json:"avatar"`
	XP        int       `json:"xp"`
	Level     int       `json:"level"`
	Rank      string    `json:"rank"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserStats struct {
	TotalMatches    int `json:"total_matches"`
	Wins            int `json:"wins"`
	Losses          int `json:"losses"`
	WinRate         float64 `json:"win_rate"`
	CurrentStreak   int `json:"current_streak"`
	LongestStreak   int `json:"longest_streak"`
	TotalAchievements int `json:"total_achievements"`
}

type UserUpdate struct {
	Avatar *string `json:"avatar,omitempty"`
}

type UserService struct {
	DB *sql.DB
}

// GetUserByID fetches a user profile by ID
func (s *UserService) GetUserByID(userID int) (*User, error) {
	query := `
		SELECT id, username, email, avatar, xp, level, rank, created_at, updated_at
		FROM users WHERE id = $1
	`
	
	user := &User{}
	err := s.DB.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.Avatar,
		&user.XP, &user.Level, &user.Rank, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// UpdateProfile updates user profile information
func (s *UserService) UpdateProfile(userID int, updates UserUpdate) (*User, error) {
	if updates.Avatar != nil {
		query := `UPDATE users SET avatar = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
		_, err := s.DB.Exec(query, *updates.Avatar, userID)
		if err != nil {
			return nil, err
		}
	}
	
	return s.GetUserByID(userID)
}

// GetUserStats retrieves user statistics
func (s *UserService) GetUserStats(userID int) (*UserStats, error) {
	stats := &UserStats{}
	
	// Get match statistics
	matchQuery := `
		SELECT 
			COUNT(*) as total_matches,
			COUNT(CASE WHEN mp.user_id = m.winner_id THEN 1 END) as wins,
			COUNT(CASE WHEN mp.user_id != m.winner_id AND m.winner_id IS NOT NULL THEN 1 END) as losses
		FROM match_players mp
		JOIN matches m ON mp.match_id = m.id
		WHERE mp.user_id = $1 AND m.status = 'completed'
	`
	
	err := s.DB.QueryRow(matchQuery, userID).Scan(
		&stats.TotalMatches, &stats.Wins, &stats.Losses,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	
	// Calculate win rate
	if stats.TotalMatches > 0 {
		stats.WinRate = float64(stats.Wins) / float64(stats.TotalMatches) * 100
	}
	
	// Get streak information
	streakQuery := `
		SELECT current_win_streak, longest_win_streak
		FROM streaks WHERE user_id = $1
	`
	err = s.DB.QueryRow(streakQuery, userID).Scan(
		&stats.CurrentStreak, &stats.LongestStreak,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	
	// Get achievements count
	achievementQuery := `SELECT COUNT(*) FROM user_achievements WHERE user_id = $1`
	err = s.DB.QueryRow(achievementQuery, userID).Scan(&stats.TotalAchievements)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	
	return stats, nil
}

// AddXP adds experience points and handles level-ups
func (s *UserService) AddXP(userID int, xpToAdd int) error {
	// Get current XP and level
	var currentXP, currentLevel int
	err := s.DB.QueryRow("SELECT xp, level FROM users WHERE id = $1", userID).Scan(&currentXP, &currentLevel)
	if err != nil {
		return err
	}
	
	newXP := currentXP + xpToAdd
	newLevel := currentLevel
	
	// Simple level-up formula: 100 * level XP needed for next level
	for newXP >= GetLevelThreshold(newLevel) {
		newLevel++
		newXP -= GetLevelThreshold(newLevel - 1)
	}
	
	// Update user
	updateQuery := `
		UPDATE users 
		SET xp = $1, level = $2, updated_at = CURRENT_TIMESTAMP 
		WHERE id = $3
	`
	_, err = s.DB.Exec(updateQuery, newXP, newLevel, userID)
	if err != nil {
		return err
	}
	
	// Update rank if level changed
	if newLevel != currentLevel {
		return s.UpdateRank(userID, newLevel)
	}
	
	return nil
}

// GetLevelThreshold returns XP needed to reach the next level
func GetLevelThreshold(level int) int {
	return 100 * level
}

// UpdateRank updates user rank based on level
func (s *UserService) UpdateRank(userID int, level int) error {
	rank := calculateRank(level)
	
	query := `UPDATE users SET rank = $1 WHERE id = $2`
	_, err := s.DB.Exec(query, rank, userID)
	return err
}

func calculateRank(level int) string {
	switch {
	case level >= 50:
		return "Legend"
	case level >= 40:
		return "Master"
	case level >= 30:
		return "Expert"
	case level >= 20:
		return "Advanced"
	case level >= 10:
		return "Intermediate"
	default:
		return "Beginner"
	}
}
