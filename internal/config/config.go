package config

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	DB                  *sql.DB
	MigrationDBURL      string
	RedisClient         *redis.Client
	JWTSecret           string
	EncryptionKey       string
	ServerLLMKeys       map[string]string
	Port                string
	CORSOrigins         []string
	FrontendURL         string
	StaticDir           string
	GoogleClientID      string
	GoogleClientSecret  string
	GoogleRedirectURL   string
	FacebookAppID       string
	FacebookAppSecret   string
	FacebookRedirectURL string
}

func LoadConfig() *Config {
	// Load .env if present (non-fatal when env vars are supplied by runtime/container)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded; using environment variables and defaults")
	}

	// Database configuration (supports DATABASE_URL for Neon/cloud or individual DB_* vars locally)
	rawDBURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	connStr := sanitizePostgresURL(rawDBURL)
	migrationDBURL := sanitizePostgresURL(strings.TrimSpace(os.Getenv("DATABASE_URL_UNPOOLED")))
	if migrationDBURL == "" && connStr != "" && strings.Contains(connStr, "-pooler.") {
		// Neon migrations should run over the direct (non-pooled) endpoint
		migrationDBURL = strings.Replace(connStr, "-pooler.", ".", 1)
	}
	if connStr == "" {
		dbHost := getEnv("DB_HOST", "localhost")
		dbPort := getEnv("DB_PORT", "5432")
		dbUser := getEnv("DB_USER", "postgres")
		dbPassword := os.Getenv("DB_PASSWORD")
		dbName := getEnv("DB_NAME", "quizapp")
		dbSSLMode := getEnv("DB_SSLMODE", "disable")

		if dbPassword != "" {
			connStr = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
				dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode)
		} else {
			connStr = fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s",
				dbHost, dbPort, dbUser, dbName, dbSSLMode)
		}
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v", err)
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
	} else {
		log.Println("Database connected successfully")
	}

	// Redis configuration (supports REDIS_URL for Render/cloud or REDIS_ADDR + REDIS_PASSWORD locally)
	var redisClient *redis.Client
	if redisURL := strings.TrimSpace(os.Getenv("REDIS_URL")); redisURL != "" {
		opt, err := redis.ParseURL(redisURL)
		if err != nil {
			log.Printf("Warning: Failed to parse REDIS_URL, falling back to REDIS_ADDR: %v", err)
		} else {
			redisClient = redis.NewClient(opt)
		}
	}
	if redisClient == nil {
		redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
		redisPassword := getEnv("REDIS_PASSWORD", "")
		redisClient = redis.NewClient(&redis.Options{
			Addr:     redisAddr,
			Password: redisPassword,
			DB:       0,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Redis connection failed: %v", err)
	} else {
		log.Println("Redis connected successfully")
	}

	jwtSecret := getEnv("JWT_SECRET", "dev-insecure-jwt-secret-change-in-production")
	if jwtSecret == "dev-insecure-jwt-secret-change-in-production" {
		log.Println("Warning: Using default JWT_SECRET; set JWT_SECRET in production")
	}

	encryptionKey := getEnv("ENCRYPTION_KEY", jwtSecret)

	serverLLMKeys := map[string]string{}
	if k := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); k != "" {
		serverLLMKeys["gemini"] = k
	}
	if k := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); k != "" {
		serverLLMKeys["openai"] = k
	}
	if k := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")); k != "" {
		serverLLMKeys["anthropic"] = k
	}

	port := getEnv("PORT", "7000")
	renderURL := strings.TrimRight(strings.TrimSpace(os.Getenv("RENDER_EXTERNAL_URL")), "/")
	frontendURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
	if frontendURL == "" {
		if renderURL != "" {
			frontendURL = renderURL
		} else {
			frontendURL = "http://localhost:5173"
		}
	}
	staticDir := strings.TrimSpace(os.Getenv("STATIC_DIR"))

	corsRaw := getEnv("CORS_ORIGINS", "http://localhost:5173,http://localhost:3000")
	var corsOrigins []string
	seenOrigins := map[string]bool{}
	addOrigin := func(origin string) {
		trimmed := strings.TrimRight(strings.TrimSpace(origin), "/")
		if trimmed != "" && !seenOrigins[trimmed] {
			seenOrigins[trimmed] = true
			corsOrigins = append(corsOrigins, trimmed)
		}
	}
	for _, origin := range strings.Split(corsRaw, ",") {
		addOrigin(origin)
	}
	if renderURL != "" {
		addOrigin(renderURL)
	}
	if frontendURL != "" {
		addOrigin(frontendURL)
	}

	return &Config{
		DB:                  db,
		MigrationDBURL:      migrationDBURL,
		RedisClient:         redisClient,
		JWTSecret:           jwtSecret,
		EncryptionKey:       encryptionKey,
		ServerLLMKeys:       serverLLMKeys,
		Port:                port,
		CORSOrigins:         corsOrigins,
		FrontendURL:         frontendURL,
		StaticDir:           staticDir,
		GoogleClientID:      strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID")),
		GoogleClientSecret:  strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
		GoogleRedirectURL:   strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URL")),
		FacebookAppID:       strings.TrimSpace(os.Getenv("FACEBOOK_APP_ID")),
		FacebookAppSecret:   strings.TrimSpace(os.Getenv("FACEBOOK_APP_SECRET")),
		FacebookRedirectURL: strings.TrimSpace(os.Getenv("FACEBOOK_REDIRECT_URL")),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// sanitizePostgresURL strips connection query parameters unsupported by github.com/lib/pq (e.g. channel_binding from Neon URIs).
func sanitizePostgresURL(raw string) string {
	if raw == "" || (!strings.HasPrefix(raw, "postgres://") && !strings.HasPrefix(raw, "postgresql://")) {
		return raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := parsed.Query()
	if q.Has("channel_binding") {
		q.Del("channel_binding")
		parsed.RawQuery = q.Encode()
	}
	return parsed.String()
}
