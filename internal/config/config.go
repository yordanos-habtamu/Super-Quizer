package config

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	DB            *sql.DB
	RedisClient   *redis.Client
	JWTSecret     string
	EncryptionKey string
	ServerLLMKeys map[string]string
	Port          string
	CORSOrigins   []string
}

func LoadConfig() *Config {
	// Load .env if present (non-fatal when env vars are supplied by runtime/container)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file loaded; using environment variables and defaults")
	}

	// Database configuration (supports DATABASE_URL or individual DB_* vars including Unix socket hosts like /tmp)
	connStr := strings.TrimSpace(os.Getenv("DATABASE_URL"))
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

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
	} else {
		log.Println("Database connected successfully")
	}

	// Redis configuration
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")

	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})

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

	corsRaw := getEnv("CORS_ORIGINS", "http://localhost:5173,http://localhost:3000")
	var corsOrigins []string
	for _, origin := range strings.Split(corsRaw, ",") {
		trimmed := strings.TrimSpace(origin)
		if trimmed != "" {
			corsOrigins = append(corsOrigins, trimmed)
		}
	}

	return &Config{
		DB:            db,
		RedisClient:   redisClient,
		JWTSecret:     jwtSecret,
		EncryptionKey: encryptionKey,
		ServerLLMKeys: serverLLMKeys,
		Port:          port,
		CORSOrigins:   corsOrigins,
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
