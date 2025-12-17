package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"github.com/redis/go-redis/v9"
	_ "github.com/lib/pq"
)

type Config struct {
	DB          *sql.DB
	RedisClient *redis.Client
	JWTSecret   string
	Port        string
}

func LoadConfig() *Config {
	// Database configuration
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "creed47")
	dbPassword := getEnv("DB_PASSWORD", "newpassword")
	dbName := getEnv("DB_NAME", "quizapp")

	// PostgreSQL connection string
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		log.Printf("Warning: Database connection failed: %v", err)
	} else {
		log.Println("Database connected successfully")
	}

	// Redis configuration
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "newstrongpassword")
	
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})

	// JWT secret
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	
	// Server port
	port := getEnv("PORT", "7000")

	return &Config{
		DB:          db,
		RedisClient: redisClient,
		JWTSecret:   jwtSecret,
		Port:        port,
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
