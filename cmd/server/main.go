package main

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/api"
	"github.com/yordanos-habtamu/quizapp/internal/auth"
	"github.com/yordanos-habtamu/quizapp/internal/clubs"
	"github.com/yordanos-habtamu/quizapp/internal/config"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()
	defer cfg.DB.Close()

	// Initialize services
	authService := &auth.AuthService{
		DB:        cfg.DB,
		JWTSecret: cfg.JWTSecret,
	}
	userService := &users.UserService{DB: cfg.DB}
	friendsService := &users.FriendsService{DB: cfg.DB}
	quizService := &quiz.QuizService{DB: cfg.DB}
	clubsService := &clubs.ClubsService{DB: cfg.DB}
	leaderboardService := &game.LeaderboardService{
		DB:    cfg.DB,
		Redis: cfg.RedisClient,
	}
	gamificationService := &game.GamificationService{DB: cfg.DB}

	// Seed achievements (one-time setup)
	gamificationService.SeedAchievements()

	// Initialize WebSocket Hub
	hub := game.NewHub()
	go hub.Run()

	// Initialize game room service first
	gameRoomService := &game.GameRoomService{
		DB:                  cfg.DB,
		Redis:               cfg.RedisClient,
		Hub:                 hub,
		QuizService:         quizService,
		GamificationService: gamificationService,
		UserService:         userService,
		LeaderboardService:  leaderboardService,
	}

	// Initialize matchmaking service (needs gameRoomService reference)
	matchmakingService := &game.MatchmakingService{
		Redis:           cfg.RedisClient,
		Hub:             hub,
		GameRoomService: gameRoomService,
	}

	// Set matchmaking service in hub for disconnect cleanup
	hub.MatchmakingService = matchmakingService

	// Start matchmaking worker
	matchmakingService.StartMatchmakingWorker()

	// Initialize handlers
	authHandler := api.NewAuthHandler(authService)
	userHandler := api.NewUserHandler(userService)
	friendsHandler := api.NewFriendsHandler(friendsService)
	quizHandler := api.NewQuizHandler(quizService)
	clubsHandler := api.NewClubsHandler(clubsService)
	leaderboardHandler := api.NewLeaderboardHandler(leaderboardService)
	gamificationHandler := api.NewGamificationHandler(gamificationService)
	wsHandler := api.NewWebSocketHandler(hub, matchmakingService, gameRoomService, authService)

	// Setup Gin router
	router := gin.Default()

	// CORS middleware - proper configuration
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API routes
	apiV1 := router.Group("/api/v1")
	{
		// Auth routes (public)
		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		// WebSocket route (public - handles its own auth via query param)
		apiV1.GET("/ws", wsHandler.HandleWebSocket)

		protected := apiV1.Group("/")
		protected.Use(api.AuthMiddleware(authService))
		{
			// User routes
			protected.GET("/users/:id", userHandler.GetUserProfile)
			protected.PUT("/users/profile", userHandler.UpdateProfile)
			protected.GET("/users/stats", userHandler.GetUserStats)

			// Friends routes
			protected.POST("/friends/request", friendsHandler.SendFriendRequest)
			protected.POST("/friends/accept/:id", friendsHandler.AcceptFriendRequest)
			protected.GET("/friends", friendsHandler.GetFriendsList)
			protected.GET("/friends/pending", friendsHandler.GetPendingRequests)
			protected.DELETE("/friends/:id", friendsHandler.RemoveFriend)

			// Quiz routes
			protected.POST("/quizzes", quizHandler.CreateQuiz)
			protected.GET("/quizzes/:id", quizHandler.GetQuiz)
			protected.GET("/quizzes", quizHandler.ListQuizzes)
			protected.GET("/quizzes/mine", quizHandler.GetUserQuizzes)
			protected.DELETE("/quizzes/:id", quizHandler.DeleteQuiz)

			// Clubs routes
			protected.POST("/clubs", clubsHandler.CreateClub)
			protected.GET("/clubs/:id", clubsHandler.GetClub)
			protected.POST("/clubs/:id/join", clubsHandler.JoinClub)
			protected.DELETE("/clubs/:id/leave", clubsHandler.LeaveClub)
			protected.GET("/clubs/:id/members", clubsHandler.GetClubMembers)
			protected.GET("/clubs/mine", clubsHandler.GetUserClubs)

			// Leaderboard routes
			protected.GET("/leaderboard/global", leaderboardHandler.GetGlobalLeaderboard)
			protected.GET("/leaderboard/club/:id", leaderboardHandler.GetClubLeaderboard)
			protected.GET("/leaderboard/friends", leaderboardHandler.GetFriendsLeaderboard)

			// Gamification routes
			protected.GET("/achievements", gamificationHandler.GetUserAchievements)
			protected.GET("/streaks", gamificationHandler.GetUserStreak)
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	log.Println("✅ All Phase 1 services initialized:")
	log.Println("  - User & Profile Management")
	log.Println("  - Friends System")
	log.Println("  - Quiz CRUD")
	log.Println("  - Clubs/Groups")
	log.Println("  - Leaderboards (with Redis)")
	log.Println("  - Gamification (XP, Achievements, Streaks)")
	log.Println("✅ Phase 2 services initialized:")
	log.Println("  - WebSocket Hub (real-time communication)")
	log.Println("  - Matchmaking System (skill-based matching)")
	log.Println("  - Game Rooms (live match management)")
	log.Println("  - Server-Authoritative Timers")

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
