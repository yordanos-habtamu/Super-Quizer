package users

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUsernameTaken   = errors.New("username is already taken")
	ErrInvalidUsername = errors.New("username must be between 3 and 50 characters")
	ErrInvalidPassword = errors.New("current password is incorrect")
)

type User struct {
	ID                  int       `json:"id"`
	Username            string    `json:"username"`
	Email               string    `json:"email"`
	Avatar              string    `json:"avatar"`
	HasPassword         bool      `json:"has_password"`
	ConnectedProviders  []string  `json:"connected_providers"`
	XP                  int       `json:"xp"`
	TotalXP             int       `json:"total_xp"`
	XPToNextLevel       int       `json:"xp_to_next_level"`
	Level               int       `json:"level"`
	Rank                string    `json:"rank"`
	EloRating           int       `json:"elo_rating"`
	EloTier             string    `json:"elo_tier"`
	IsAdmin             bool      `json:"is_admin"`
	TotalCorrectAnswers int       `json:"total_correct_answers"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// PublicUser omits private PII fields such as Email for non-owner profile views.
type PublicUser struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Avatar    string    `json:"avatar"`
	XP        int       `json:"xp"`
	TotalXP   int       `json:"total_xp"`
	Level     int       `json:"level"`
	Rank      string    `json:"rank"`
	EloRating int       `json:"elo_rating"`
	EloTier   string    `json:"elo_tier"`
	CreatedAt time.Time `json:"created_at"`
}

type UserStats struct {
	TotalMatches      int     `json:"total_matches"`
	Wins              int     `json:"wins"`
	Losses            int     `json:"losses"`
	WinRate           float64 `json:"win_rate"`
	CurrentStreak     int     `json:"current_streak"`
	LongestStreak     int     `json:"longest_streak"`
	DailyLoginStreak  int     `json:"daily_login_streak"`
	TotalAchievements int     `json:"total_achievements"`
}

type UserUpdate struct {
	Avatar   *string `json:"avatar,omitempty"`
	Username *string `json:"username,omitempty"`
}

type UserService struct {
	DB *sql.DB
}

func ComputeEloTier(elo int) string {
	switch {
	case elo >= 1900:
		return "Legend"
	case elo >= 1700:
		return "Diamond"
	case elo >= 1500:
		return "Platinum"
	case elo >= 1300:
		return "Gold"
	case elo >= 1100:
		return "Silver"
	default:
		return "Bronze"
	}
}

// GetUserByID fetches a full user profile by ID (for authenticated self / internal use).
func (s *UserService) GetUserByID(userID int) (*User, error) {
	query := `
		SELECT id, username, email, avatar, COALESCE(password_hash, '') <> '', xp, total_xp, level, rank, elo_rating, is_admin, total_correct_answers, created_at, updated_at
		FROM users WHERE id = $1
	`

	user := &User{ConnectedProviders: []string{}}
	err := s.DB.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.Avatar, &user.HasPassword,
		&user.XP, &user.TotalXP, &user.Level, &user.Rank, &user.EloRating, &user.IsAdmin,
		&user.TotalCorrectAnswers, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if rows, err := s.DB.Query(`SELECT provider FROM oauth_accounts WHERE user_id = $1 ORDER BY provider`, userID); err == nil {
		defer rows.Close()
		for rows.Next() {
			var p string
			if err := rows.Scan(&p); err == nil {
				user.ConnectedProviders = append(user.ConnectedProviders, p)
			}
		}
	}

	user.XPToNextLevel = GetLevelThreshold(user.Level)
	user.EloTier = ComputeEloTier(user.EloRating)
	return user, nil
}

// IsUserAdmin checks whether the given user has platform administrator privileges.
func (s *UserService) IsUserAdmin(userID int) (bool, error) {
	if s.DB == nil {
		return false, nil
	}
	var isAdmin bool
	if err := s.DB.QueryRow(`SELECT is_admin FROM users WHERE id = $1`, userID).Scan(&isAdmin); err != nil {
		return false, err
	}
	return isAdmin, nil
}

// GetPublicUserByID fetches a sanitized user profile without private fields like email.
func (s *UserService) GetPublicUserByID(userID int) (*PublicUser, error) {
	query := `
		SELECT id, username, avatar, xp, total_xp, level, rank, elo_rating, created_at
		FROM users WHERE id = $1
	`

	user := &PublicUser{}
	err := s.DB.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Avatar,
		&user.XP, &user.TotalXP, &user.Level, &user.Rank, &user.EloRating, &user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	user.EloTier = ComputeEloTier(user.EloRating)
	return user, nil
}

// UpdateElo atomically applies an ELO delta (floored at 100) and returns the new rating.
func (s *UserService) UpdateElo(userID int, delta int) (int, error) {
	if s.DB == nil {
		return 1000, nil
	}
	var newElo int
	err := s.DB.QueryRow(
		`UPDATE users SET elo_rating = GREATEST(100, elo_rating + $1), updated_at = CURRENT_TIMESTAMP WHERE id = $2 RETURNING elo_rating`,
		delta, userID,
	).Scan(&newElo)
	return newElo, err
}

// UpdateProfile updates user profile information (avatar and/or username)
func (s *UserService) UpdateProfile(userID int, updates UserUpdate) (*User, error) {
	if updates.Username != nil {
		trimmed := strings.TrimSpace(*updates.Username)
		if len(trimmed) < 3 || len(trimmed) > 50 {
			return nil, ErrInvalidUsername
		}
		_, err := s.DB.Exec(
			`UPDATE users SET username = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
			trimmed, userID,
		)
		if err != nil {
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				return nil, ErrUsernameTaken
			}
			return nil, err
		}
	}

	if updates.Avatar != nil {
		avatar := strings.TrimSpace(*updates.Avatar)
		if len(avatar) > 255 {
			avatar = avatar[:255]
		}
		_, err := s.DB.Exec(
			`UPDATE users SET avatar = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
			avatar, userID,
		)
		if err != nil {
			return nil, err
		}
	}

	return s.GetUserByID(userID)
}

// ChangePassword verifies currentPassword (when a password already exists) and updates password_hash to newPassword.
func (s *UserService) ChangePassword(userID int, currentPassword, newPassword string) error {
	var hash string
	if err := s.DB.QueryRow(`SELECT COALESCE(password_hash, '') FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		return err
	}

	if strings.TrimSpace(hash) != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(currentPassword)); err != nil {
			return ErrInvalidPassword
		}
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = s.DB.Exec(
		`UPDATE users SET password_hash = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		string(newHash), userID,
	)
	return err
}

// IncrementCorrectAnswers adds count to a user's lifetime total_correct_answers.
func (s *UserService) IncrementCorrectAnswers(userID int, count int) error {
	if count <= 0 || s.DB == nil {
		return nil
	}
	_, err := s.DB.Exec(
		`UPDATE users SET total_correct_answers = total_correct_answers + $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		count, userID,
	)
	return err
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

	if stats.TotalMatches > 0 {
		stats.WinRate = float64(stats.Wins) / float64(stats.TotalMatches) * 100
	}

	streakQuery := `
		SELECT current_win_streak, longest_win_streak, daily_login_streak
		FROM streaks WHERE user_id = $1
	`
	err = s.DB.QueryRow(streakQuery, userID).Scan(
		&stats.CurrentStreak, &stats.LongestStreak, &stats.DailyLoginStreak,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	achievementQuery := `SELECT COUNT(*) FROM user_achievements WHERE user_id = $1`
	err = s.DB.QueryRow(achievementQuery, userID).Scan(&stats.TotalAchievements)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	return stats, nil
}

// AddXP atomically adds experience points, increments total_xp, and handles level-ups/rank updates.
func (s *UserService) AddXP(userID int, xpToAdd int) error {
	if xpToAdd <= 0 {
		return nil
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentXP, currentTotalXP, currentLevel int
	err = tx.QueryRow(
		"SELECT xp, total_xp, level FROM users WHERE id = $1 FOR UPDATE",
		userID,
	).Scan(&currentXP, &currentTotalXP, &currentLevel)
	if err != nil {
		return err
	}

	newXP := currentXP + xpToAdd
	newTotalXP := currentTotalXP + xpToAdd
	newLevel := currentLevel

	for newXP >= GetLevelThreshold(newLevel) {
		newXP -= GetLevelThreshold(newLevel)
		newLevel++
	}

	newRank := calculateRank(newLevel)

	updateQuery := `
		UPDATE users
		SET xp = $1, total_xp = $2, level = $3, rank = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5
	`
	if _, err := tx.Exec(updateQuery, newXP, newTotalXP, newLevel, newRank, userID); err != nil {
		return err
	}

	return tx.Commit()
}

// GetLevelThreshold returns XP needed to reach the next level
func GetLevelThreshold(level int) int {
	if level < 1 {
		level = 1
	}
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
