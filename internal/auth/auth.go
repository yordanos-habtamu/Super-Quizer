package auth

import (
	"database/sql"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Avatar       string    `json:"avatar"`
	XP           int       `json:"xp"`
	Level        int       `json:"level"`
	Rank         string    `json:"rank"`
	CreatedAt    time.Time `json:"created_at"`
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
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Insert user
	query := `
		INSERT INTO users (username, email, password_hash, xp, level, rank)
		VALUES ($1, $2, $3, 0, 1, 'Beginner')
		RETURNING id, username, email, avatar, xp, level, rank, created_at
	`

	user := &User{}
	err = s.DB.QueryRow(query, username, email, string(hashedPassword)).Scan(
		&user.ID, &user.Username, &user.Email, &user.Avatar,
		&user.XP, &user.Level, &user.Rank, &user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user and returns a JWT token
func (s *AuthService) Login(email, password string) (string, *User, error) {
	// Get user from database
	query := `SELECT id, username, email, password_hash, avatar, xp, level, rank, created_at FROM users WHERE email = $1`
	
	user := &User{}
	err := s.DB.QueryRow(query, email).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.Avatar, &user.XP, &user.Level, &user.Rank, &user.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil, errors.New("invalid credentials")
		}
		return "", nil, err
	}

	// Compare password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	// Generate JWT token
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
	tokenString, err := token.SignedString([]byte(s.JWTSecret))
	
	return tokenString, err
}

// ValidateToken validates a JWT token and returns the claims
func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
