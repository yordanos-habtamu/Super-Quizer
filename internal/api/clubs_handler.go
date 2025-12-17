package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/clubs"
)

type ClubsHandler struct {
	clubsService *clubs.ClubsService
}

func NewClubsHandler(clubsService *clubs.ClubsService) *ClubsHandler {
	return &ClubsHandler{clubsService: clubsService}
}

// CreateClub creates a new club
func (h *ClubsHandler) CreateClub(c *gin.Context) {
	userID, _ := c.Get("userID")

	var clubData clubs.ClubCreate
	if err := c.ShouldBindJSON(&clubData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	club, err := h.clubsService.CreateClub(userID.(int), clubData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create club"})
		return
	}

	c.JSON(http.StatusCreated, club)
}

// GetClub retrieves club details
func (h *ClubsHandler) GetClub(c *gin.Context) {
	clubIDStr := c.Param("id")
	clubID, err := strconv.Atoi(clubIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	club, err := h.clubsService.GetClub(clubID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Club not found"})
		return
	}

	c.JSON(http.StatusOK, club)
}

// JoinClub joins a club
func (h *ClubsHandler) JoinClub(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubIDStr := c.Param("id")
	clubID, err := strconv.Atoi(clubIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	err = h.clubsService.JoinClub(clubID, userID.(int))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Joined club successfully"})
}

// LeaveClub leaves a club
func (h *ClubsHandler) LeaveClub(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubIDStr := c.Param("id")
	clubID, err := strconv.Atoi(clubIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	err = h.clubsService.LeaveClub(clubID, userID.(int))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Left club successfully"})
}

// GetClubMembers retrieves club members
func (h *ClubsHandler) GetClubMembers(c *gin.Context) {
	clubIDStr := c.Param("id")
	clubID, err := strconv.Atoi(clubIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	members, err := h.clubsService.GetClubMembers(clubID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get members"})
		return
	}

	c.JSON(http.StatusOK, members)
}

// GetUserClubs retrieves clubs the user is a member of
func (h *ClubsHandler) GetUserClubs(c *gin.Context) {
	userID, _ := c.Get("userID")

	clubs, err := h.clubsService.GetUserClubs(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get clubs"})
		return
	}

	c.JSON(http.StatusOK, clubs)
}
