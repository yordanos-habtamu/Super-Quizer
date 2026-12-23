package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/game"
)

type LeaderboardHandler struct {
	leaderboardService *game.LeaderboardService
}

func NewLeaderboardHandler(leaderboardService *game.LeaderboardService) *LeaderboardHandler {
	return &LeaderboardHandler{leaderboardService: leaderboardService}
}

// GetGlobalLeaderboard retrieves the global leaderboard
func (h *LeaderboardHandler) GetGlobalLeaderboard(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	leaderboard, err := h.leaderboardService.GetGlobalLeaderboard(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get leaderboard"})
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}

// GetClubLeaderboard retrieves a club's leaderboard
func (h *LeaderboardHandler) GetClubLeaderboard(c *gin.Context) {
	clubIDStr := c.Param("id")
	clubID, err := strconv.Atoi(clubIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	leaderboard, err := h.leaderboardService.GetClubLeaderboard(clubID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get leaderboard"})
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}

// GetFriendsLeaderboard retrieves leaderboard of user's friends
func (h *LeaderboardHandler) GetFriendsLeaderboard(c *gin.Context) {
	userID, _ := c.Get("userID")

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	leaderboard, err := h.leaderboardService.GetFriendsLeaderboard(userID.(int), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get leaderboard"})
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}

// GetSeasons returns all defined competitive seasons
func (h *LeaderboardHandler) GetSeasons(c *gin.Context) {
	seasons, err := h.leaderboardService.GetSeasons()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get seasons"})
		return
	}
	c.JSON(http.StatusOK, seasons)
}

// GetSeasonalLeaderboard retrieves the seasonal leaderboard
func (h *LeaderboardHandler) GetSeasonalLeaderboard(c *gin.Context) {
	season := c.DefaultQuery("season", "")
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	leaderboard, err := h.leaderboardService.GetSeasonalLeaderboard(season, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get seasonal leaderboard"})
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}

type GamificationHandler struct {
	gamificationService *game.GamificationService
}

func NewGamificationHandler(gamificationService *game.GamificationService) *GamificationHandler {
	return &GamificationHandler{gamificationService: gamificationService}
}

// GetUserAchievements retrieves user's achievements
func (h *GamificationHandler) GetUserAchievements(c *gin.Context) {
	userID, _ := c.Get("userID")

	achievements, err := h.gamificationService.GetUserAchievements(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get achievements"})
		return
	}

	c.JSON(http.StatusOK, achievements)
}

// GetUserStreak retrieves user's streak information
func (h *GamificationHandler) GetUserStreak(c *gin.Context) {
	userID, _ := c.Get("userID")

	streak, err := h.gamificationService.GetUserStreak(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get streak"})
		return
	}

	c.JSON(http.StatusOK, streak)
}
