package auth

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrUserExists         = errors.New("username or email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type User struct {
	ID                 int       `json:"id"`
	Username           string    `json:"username"`
	Email              string    `json:"email"`
	PasswordHash       string    `json:"-"`
	HasPassword        bool      `json:"has_password"`
	ConnectedProviders []string  `json:"connected_providers,omitempty"`
	Avatar             string    `json:"avatar"`
	XP                 int       `json:"xp"`
	TotalXP            int       `json:"total_xp"`
	XPToNextLevel      int       `json:"xp_to_next_level"`
	Level              int       `json:"level"`
	Rank               string    `json:"rank"`
	EloRating          int       `json:"elo_rating"`
	IsAdmin            bool      `json:"is_admin"`
	CreatedAt          time.Time `json:"created_at"`
}

type AuthService struct {
	DB        *sql.DB
	JWTSecret string
}

type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// Register creates a new user
func (s *AuthService) Register(username, email, password string) (*User, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(strings.ToLower(email))

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Insert user
	query := `
		INSERT INTO users (username, email, password_hash, xp, total_xp, level, rank, elo_rating)
		VALUES ($1, $2, $3, 0, 0, 1, 'Beginner', 1000)
		RETURNING id, username, email, avatar, xp, total_xp, level, rank, elo_rating, is_admin, created_at
	`

	user := &User{}
	err = s.DB.QueryRow(query, username, email, string(hashedPassword)).Scan(
		&user.ID, &user.Username, &user.Email, &user.Avatar,
		&user.XP, &user.TotalXP, &user.Level, &user.Rank, &user.EloRating, &user.IsAdmin, &user.CreatedAt,
	)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return nil, ErrUserExists
		}
		return nil, err
	}

	user.HasPassword = true
	user.XPToNextLevel = 100 * user.Level
	return user, nil
}

// Login authenticates a user and returns a JWT token
func (s *AuthService) Login(email, password string) (string, *User, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	query := `
		SELECT id, username, email, COALESCE(password_hash, ''), avatar, xp, total_xp, level, rank, elo_rating, is_admin, created_at
		FROM users WHERE LOWER(email) = $1
	`

	user := &User{}
	err := s.DB.QueryRow(query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.Avatar, &user.XP, &user.TotalXP, &user.Level, &user.Rank, &user.EloRating, &user.IsAdmin, &user.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, err
	}

	if strings.TrimSpace(user.PasswordHash) == "" {
		return "", nil, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}

	user.HasPassword = true
	user.ConnectedProviders, _ = s.ListConnectedProviders(user.ID)
	user.XPToNextLevel = 100 * user.Level

	token, err := s.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", nil, err
	}

	return token, user, nil
}

// GenerateToken creates a JWT token for a user
func (s *AuthService) GenerateToken(userID int, username string) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)

	claims := &Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.JWTSecret))
}

// ValidateToken validates a JWT token and returns the claims
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return []byte(s.JWTSecret), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
