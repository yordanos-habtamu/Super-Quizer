package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/api"
	"github.com/yordanos-habtamu/quizapp/internal/auth"
	"github.com/yordanos-habtamu/quizapp/internal/clubs"
	"github.com/yordanos-habtamu/quizapp/internal/config"
	"github.com/yordanos-habtamu/quizapp/internal/db"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/llm"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

func initLogger() {
	var handler slog.Handler
	if os.Getenv("APP_ENV") == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
		gin.SetMode(gin.ReleaseMode)
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	slog.SetDefault(slog.New(handler))
}

func main() {
	initLogger()

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.LoadConfig()
	defer cfg.DB.Close()
	defer cfg.RedisClient.Close()

	// Run versioned SQL migrations automatically on startup unless disabled
	if os.Getenv("AUTO_MIGRATE") != "false" {
		migrationsDir := os.Getenv("MIGRATIONS_DIR")
		if migrationsDir == "" {
			migrationsDir = "migrations"
		}
		if err := db.RunMigrations(cfg.DB, migrationsDir); err != nil {
			slog.Warn("Auto-migration did not complete cleanly", "error", err)
		}
	}

	hub := game.NewHub()
	go hub.Run()
	hub.EnableRedisPubSub(rootCtx, cfg.RedisClient)

	// Core services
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
	gamificationService := &game.GamificationService{
		DB:  cfg.DB,
		Hub: hub,
		OnXPReward: func(userID int, xp int) {
			if err := userService.AddXP(userID, xp); err == nil {
				if updated, err := userService.GetUserByID(userID); err == nil {
					_ = leaderboardService.UpdateLeaderboard(userID, updated.TotalXP)
				}
			}
		},
	}
	llmService := &llm.LLMService{
		DB:            cfg.DB,
		EncryptionKey: cfg.EncryptionKey,
		ServerKeys:    cfg.ServerLLMKeys,
	}

	if err := gamificationService.SeedAchievements(); err != nil {
		slog.Warn("Failed to seed achievements", "error", err)
	}

	// Real-time game services
	gameRoomService := &game.GameRoomService{
		DB:                  cfg.DB,
		Redis:               cfg.RedisClient,
		Hub:                 hub,
		QuizService:         quizService,
		GamificationService: gamificationService,
		UserService:         userService,
		LeaderboardService:  leaderboardService,
	}

	matchmakingService := &game.MatchmakingService{
		Redis:           cfg.RedisClient,
		Hub:             hub,
		GameRoomService: gameRoomService,
		UserService:     userService,
	}

	challengeService := &game.ChallengeService{
		Hub:             hub,
		GameRoomService: gameRoomService,
		QuizService:     quizService,
		UserService:     userService,
	}

	lobbyService := &game.LobbyService{
		Hub:             hub,
		GameRoomService: gameRoomService,
		QuizService:     quizService,
		UserService:     userService,
	}

	hub.MatchmakingService = matchmakingService
	hub.OnDisconnect = func(userID int, roomID string) {
		lobbyService.HandleUserDisconnect(userID)
		if roomID != "" {
			gameRoomService.HandleSocketDisconnect(roomID, userID)
		}
	}

	matchmakingService.StartMatchmakingWorker()

	// HTTP & WebSocket handlers
	rateLimiter := api.NewRateLimiter(cfg.RedisClient)
	authHandler := api.NewAuthHandler(authService, gamificationService)
	userHandler := api.NewUserHandler(userService, gamificationService)
	friendsHandler := api.NewFriendsHandler(friendsService, gamificationService, hub)
	quizHandler := api.NewQuizHandler(quizService, gamificationService)
	clubsHandler := api.NewClubsHandler(clubsService, quizService, gamificationService, llmService)
	leaderboardHandler := api.NewLeaderboardHandler(leaderboardService)
	gamificationHandler := api.NewGamificationHandler(gamificationService)
	llmHandler := api.NewLLMHandler(llmService)
	matchHandler := api.NewMatchHandler(gameRoomService)
	adminHandler := api.NewAdminHandler(
		cfg.DB,
		cfg.RedisClient,
		hub,
		gameRoomService,
		lobbyService,
		matchmakingService,
		leaderboardService,
		llmService,
	)
	wsHandler := api.NewWebSocketHandler(
		hub,
		matchmakingService,
		gameRoomService,
		challengeService,
		lobbyService,
		authService,
		userService,
		cfg.CORSOrigins,
	)

	router := gin.Default()
	router.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			return api.IsOriginAllowed(origin, cfg.CORSOrigins)
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	apiV1 := router.Group("/api/v1")
	{
		authGroup := apiV1.Group("/auth")
		authGroup.Use(rateLimiter.Middleware("auth", 20, time.Minute))
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
		}

		apiV1.GET("/ws", wsHandler.HandleWebSocket)

		protected := apiV1.Group("/")
		protected.Use(api.AuthMiddleware(authService))
		{
			// Users
			protected.GET("/users/me", userHandler.GetCurrentUser)
			protected.PUT("/users/profile", userHandler.UpdateProfile)
			protected.PUT("/users/password", userHandler.ChangePassword)
			protected.GET("/users/stats", userHandler.GetUserStats)
			protected.GET("/users/matches", matchHandler.GetMatchHistory)
			protected.GET("/users/analytics", matchHandler.GetUserAnalytics)
			protected.GET("/users/:id/stats", userHandler.GetPublicUserStats)
			protected.GET("/users/:id/achievements", userHandler.GetPublicUserAchievements)
			protected.GET("/users/:id", userHandler.GetUserProfile)

			// Friends
			protected.POST("/friends/request", friendsHandler.SendFriendRequest)
			protected.POST("/friends/accept/:id", friendsHandler.AcceptFriendRequest)
			protected.GET("/friends", friendsHandler.GetFriendsList)
			protected.GET("/friends/pending", friendsHandler.GetPendingRequests)
			protected.GET("/friends/blocked", friendsHandler.GetBlockedUsers)
			protected.POST("/friends/block/:userId", friendsHandler.BlockUser)
			protected.DELETE("/friends/block/:userId", friendsHandler.UnblockUser)
			protected.DELETE("/friends/:id", friendsHandler.RemoveFriend)

			// Quizzes
			protected.POST("/quizzes", quizHandler.CreateQuiz)
			protected.GET("/quizzes", quizHandler.ListQuizzes)
			protected.GET("/quizzes/categories", quizHandler.GetCategories)
			protected.GET("/quizzes/mine", quizHandler.GetUserQuizzes)
			protected.GET("/quizzes/:id/manage", quizHandler.GetQuizForManage)
			protected.PUT("/quizzes/:id", quizHandler.UpdateQuiz)
			protected.GET("/quizzes/:id", quizHandler.GetQuiz)
			protected.DELETE("/quizzes/:id", quizHandler.DeleteQuiz)

			// Matches
			protected.GET("/matches/active", matchHandler.GetActiveMatch)
			protected.GET("/matches/:id", matchHandler.GetMatchDetail)

			// LLM Quiz Generation & BYOK Keys (rate-limited generation)
			protected.GET("/llm/keys", llmHandler.ListKeys)
			protected.POST("/llm/keys", llmHandler.SaveKey)
			protected.DELETE("/llm/keys/:provider", llmHandler.DeleteKey)
			protected.POST("/llm/generate", rateLimiter.Middleware("llm", 10, time.Minute), llmHandler.GenerateQuiz)

			// Clubs
			protected.POST("/clubs", clubsHandler.CreateClub)
			protected.GET("/clubs", clubsHandler.ListClubs)
			protected.GET("/clubs/mine", clubsHandler.GetUserClubs)
			protected.POST("/clubs/join-code", clubsHandler.JoinClubByCode)
			protected.GET("/clubs/:id", clubsHandler.GetClub)
			protected.PUT("/clubs/:id", clubsHandler.UpdateClub)
			protected.DELETE("/clubs/:id", clubsHandler.DeleteClub)
			protected.POST("/clubs/:id/join", clubsHandler.JoinClub)
			protected.DELETE("/clubs/:id/leave", clubsHandler.LeaveClub)
			protected.GET("/clubs/:id/members", clubsHandler.GetClubMembers)
			protected.PUT("/clubs/:id/members/:userId/role", clubsHandler.UpdateMemberRole)
			protected.DELETE("/clubs/:id/members/:userId", clubsHandler.RemoveMember)
			protected.GET("/clubs/:id/quizzes", clubsHandler.GetClubQuizzes)
			protected.POST("/clubs/:id/quizzes/generate", rateLimiter.Middleware("llm", 10, time.Minute), clubsHandler.GenerateClubQuiz)

			// Leaderboards & Seasons
			protected.GET("/seasons", leaderboardHandler.GetSeasons)
			protected.GET("/leaderboard/global", leaderboardHandler.GetGlobalLeaderboard)
			protected.GET("/leaderboard/seasonal", leaderboardHandler.GetSeasonalLeaderboard)
			protected.GET("/leaderboard/club/:id", leaderboardHandler.GetClubLeaderboard)
			protected.GET("/leaderboard/friends", leaderboardHandler.GetFriendsLeaderboard)

			// Gamification
			protected.GET("/achievements", gamificationHandler.GetUserAchievements)
			protected.GET("/streaks", gamificationHandler.GetUserStreak)

			// Platform Admin Dashboard
			adminGroup := protected.Group("/admin")
			adminGroup.Use(api.AdminMiddleware(userService))
			{
				adminGroup.GET("/overview", adminHandler.GetOverview)
				adminGroup.GET("/users", adminHandler.ListUsers)
				adminGroup.PUT("/users/:id/admin", adminHandler.SetUserAdmin)
				adminGroup.GET("/quizzes", adminHandler.ListQuizzes)
				adminGroup.DELETE("/quizzes/:id", adminHandler.DeleteQuiz)
				adminGroup.GET("/clubs", adminHandler.ListClubs)
			}
		}
	}

	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		dbStatus := "ok"
		if err := cfg.DB.PingContext(ctx); err != nil {
			dbStatus = "error"
		}

		redisStatus := "ok"
		if err := cfg.RedisClient.Ping(ctx).Err(); err != nil {
			redisStatus = "error"
		}

		statusCode := http.StatusOK
		overall := "ok"
		if dbStatus != "ok" || redisStatus != "ok" {
			statusCode = http.StatusServiceUnavailable
			overall = "degraded"
		}

		c.JSON(statusCode, gin.H{
			"status":   overall,
			"postgres": dbStatus,
			"redis":    redisStatus,
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("QuizMaster server listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server fatal error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for SIGINT or SIGTERM
	<-rootCtx.Done()
	slog.Info("Shutdown signal received; draining connections...")

	hub.Shutdown()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Forced server shutdown", "error", err)
	}
	slog.Info("Server stopped cleanly")
}
