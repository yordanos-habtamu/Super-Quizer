package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

type FriendsHandler struct {
	friendsService *users.FriendsService
}

func NewFriendsHandler(friendsService *users.FriendsService) *FriendsHandler {
	return &FriendsHandler{friendsService: friendsService}
}

type FriendRequestBody struct {
	Username string `json:"username" binding:"required"`
}

// SendFriendRequest sends a friend request
func (h *FriendsHandler) SendFriendRequest(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req FriendRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Look up friend by username
	var friendID int
	query := `SELECT id FROM users WHERE username = $1`
	err := h.friendsService.DB.QueryRow(query, req.Username).Scan(&friendID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	err = h.friendsService.SendFriendRequest(userID.(int), friendID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Friend request sent"})
}

// AcceptFriendRequest accepts a friend request
func (h *FriendsHandler) AcceptFriendRequest(c *gin.Context) {
	userID, _ := c.Get("userID")
	requestIDStr := c.Param("id")
	requestID, err := strconv.Atoi(requestIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
		return
	}

	err = h.friendsService.AcceptFriendRequest(requestID, userID.(int))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Friend request accepted"})
}

// GetFriendsList gets the user's friends list
func (h *FriendsHandler) GetFriendsList(c *gin.Context) {
	userID, _ := c.Get("userID")

	friends, err := h.friendsService.GetFriendsList(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get friends list"})
		return
	}

	c.JSON(http.StatusOK, friends)
}

// GetPendingRequests gets pending friend requests
func (h *FriendsHandler) GetPendingRequests(c *gin.Context) {
	userID, _ := c.Get("userID")

	requests, err := h.friendsService.GetPendingRequests(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get pending requests"})
		return
	}

	c.JSON(http.StatusOK, requests)
}

// RemoveFriend removes a friend
func (h *FriendsHandler) RemoveFriend(c *gin.Context) {
	userID, _ := c.Get("userID")
	friendshipIDStr := c.Param("id")
	friendshipID, err := strconv.Atoi(friendshipIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid friendship ID"})
		return
	}

	err = h.friendsService.RemoveFriend(userID.(int), friendshipID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Friend removed"})
}
