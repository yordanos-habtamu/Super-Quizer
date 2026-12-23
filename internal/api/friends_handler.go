package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

type FriendsHandler struct {
	friendsService      *users.FriendsService
	gamificationService *game.GamificationService
	hub                 *game.Hub
}

func NewFriendsHandler(
	friendsService *users.FriendsService,
	gamificationService *game.GamificationService,
	hub *game.Hub,
) *FriendsHandler {
	return &FriendsHandler{
		friendsService:      friendsService,
		gamificationService: gamificationService,
		hub:                 hub,
	}
}

type FriendRequestBody struct {
	Username string `json:"username" binding:"required"`
}

func (h *FriendsHandler) SendFriendRequest(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req FriendRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.friendsService.SendFriendRequestByUsername(userID.(int), req.Username)
	if err != nil {
		if errors.Is(err, users.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Friend request sent"})
}

func (h *FriendsHandler) AcceptFriendRequest(c *gin.Context) {
	userID, _ := c.Get("userID")
	requestID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
		return
	}

	requesterID, err := h.friendsService.AcceptFriendRequest(requestID, userID.(int))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.gamificationService != nil {
		go func(u1, u2 int) {
			_, _ = h.gamificationService.CheckAndUnlockAchievements(u1, 0, false)
			_, _ = h.gamificationService.CheckAndUnlockAchievements(u2, 0, false)
		}(userID.(int), requesterID)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Friend request accepted"})
}

func (h *FriendsHandler) GetFriendsList(c *gin.Context) {
	userID, _ := c.Get("userID")

	friends, err := h.friendsService.GetFriendsList(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get friends list"})
		return
	}

	if h.hub != nil {
		for i := range friends {
			friends[i].Presence = h.hub.GetUserPresence(friends[i].FriendID)
		}
	}

	c.JSON(http.StatusOK, friends)
}

func (h *FriendsHandler) GetPendingRequests(c *gin.Context) {
	userID, _ := c.Get("userID")

	requests, err := h.friendsService.GetPendingRequests(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get pending requests"})
		return
	}

	c.JSON(http.StatusOK, requests)
}

func (h *FriendsHandler) RemoveFriend(c *gin.Context) {
	userID, _ := c.Get("userID")
	friendshipID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid friendship ID"})
		return
	}

	if err := h.friendsService.RemoveFriend(userID.(int), friendshipID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Friend removed"})
}

func (h *FriendsHandler) BlockUser(c *gin.Context) {
	userID, _ := c.Get("userID")
	targetID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if err := h.friendsService.BlockUser(userID.(int), targetID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User blocked"})
}

func (h *FriendsHandler) UnblockUser(c *gin.Context) {
	userID, _ := c.Get("userID")
	targetID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if err := h.friendsService.UnblockUser(userID.(int), targetID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User unblocked"})
}

func (h *FriendsHandler) GetBlockedUsers(c *gin.Context) {
	userID, _ := c.Get("userID")

	blocked, err := h.friendsService.GetBlockedUsers(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get blocked users"})
		return
	}

	c.JSON(http.StatusOK, blocked)
}
