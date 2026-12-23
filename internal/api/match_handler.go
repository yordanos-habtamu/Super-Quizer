package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/game"
)

type MatchHandler struct {
	gameRoomService *game.GameRoomService
}

func NewMatchHandler(gameRoomService *game.GameRoomService) *MatchHandler {
	return &MatchHandler{gameRoomService: gameRoomService}
}

// GetActiveMatch returns the authenticated user's currently active match if any (for reconnect recovery).
func (h *MatchHandler) GetActiveMatch(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	summary, _ := h.gameRoomService.GetActiveMatchForUser(userID.(int))
	c.JSON(http.StatusOK, summary)
}

// GetMatchHistory returns paginated completed match history for the authenticated user.
func (h *MatchHandler) GetMatchHistory(c *gin.Context) {
	userID, _ := c.Get("userID")
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}

	items, err := h.gameRoomService.GetUserMatchHistory(userID.(int), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get match history"})
		return
	}

	c.JSON(http.StatusOK, items)
}

// GetMatchDetail returns question-by-question breakdown for a completed match the user participated in.
func (h *MatchHandler) GetMatchDetail(c *gin.Context) {
	userID, _ := c.Get("userID")
	matchID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid match ID"})
		return
	}

	detail, err := h.gameRoomService.GetMatchDetail(matchID, userID.(int))
	if err != nil {
		if errors.Is(err, game.ErrMatchNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, game.ErrMatchNotFinished) || errors.Is(err, game.ErrNotParticipant) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load match detail"})
		return
	}

	c.JSON(http.StatusOK, detail)
}

// GetUserAnalytics returns category mastery, overall accuracy, response speed, and ELO tier.
func (h *MatchHandler) GetUserAnalytics(c *gin.Context) {
	userID, _ := c.Get("userID")

	analytics, err := h.gameRoomService.GetUserAnalytics(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load user analytics"})
		return
	}

	c.JSON(http.StatusOK, analytics)
}
