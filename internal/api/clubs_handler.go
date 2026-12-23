package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/clubs"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/llm"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
)

type ClubsHandler struct {
	clubsService        *clubs.ClubsService
	quizService         *quiz.QuizService
	gamificationService *game.GamificationService
	llmService          *llm.LLMService
}

func NewClubsHandler(
	clubsService *clubs.ClubsService,
	quizService *quiz.QuizService,
	gamificationService *game.GamificationService,
	llmService *llm.LLMService,
) *ClubsHandler {
	return &ClubsHandler{
		clubsService:        clubsService,
		quizService:         quizService,
		gamificationService: gamificationService,
		llmService:          llmService,
	}
}

type JoinByCodeRequest struct {
	InviteCode string `json:"invite_code" binding:"required"`
}

type UpdateRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=admin member"`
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

	if h.gamificationService != nil {
		go func(uid int) {
			_, _ = h.gamificationService.CheckAndUnlockAchievements(uid, 0, false)
		}(userID.(int))
	}

	c.JSON(http.StatusCreated, club)
}

// ListClubs lists/searches public clubs
func (h *ClubsHandler) ListClubs(c *gin.Context) {
	userID, _ := c.Get("userID")
	search := c.DefaultQuery("q", "")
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

	list, err := h.clubsService.ListPublicClubs(userID.(int), search, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list clubs"})
		return
	}

	c.JSON(http.StatusOK, list)
}

// GetClub retrieves club details
func (h *ClubsHandler) GetClub(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	club, err := h.clubsService.GetClub(clubID, userID.(int))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Club not found"})
		return
	}

	c.JSON(http.StatusOK, club)
}

// UpdateClub updates club settings (owner/admin)
func (h *ClubsHandler) UpdateClub(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	var updates clubs.ClubUpdate
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	club, err := h.clubsService.UpdateClub(clubID, userID.(int), updates)
	if err != nil {
		if errors.Is(err, clubs.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Only club owners or admins can edit the club"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update club"})
		return
	}

	c.JSON(http.StatusOK, club)
}

// DeleteClub deletes a club (owner only)
func (h *ClubsHandler) DeleteClub(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	if err := h.clubsService.DeleteClub(clubID, userID.(int)); err != nil {
		if errors.Is(err, clubs.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Only the club owner can delete this club"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete club"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Club deleted successfully"})
}

// JoinClub joins a public club
func (h *ClubsHandler) JoinClub(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	err = h.clubsService.JoinClub(clubID, userID.(int))
	if err != nil {
		if errors.Is(err, clubs.ErrClubNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Club not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Joined club successfully"})
}

// JoinClubByCode joins a club using its invite code
func (h *ClubsHandler) JoinClubByCode(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req JoinByCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	club, err := h.clubsService.JoinClubByCode(req.InviteCode, userID.(int))
	if err != nil {
		if errors.Is(err, clubs.ErrClubNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invalid invite code"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, club)
}

// LeaveClub leaves a club
func (h *ClubsHandler) LeaveClub(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	if err := h.clubsService.LeaveClub(clubID, userID.(int)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Left club successfully"})
}

// GetClubMembers retrieves club members
func (h *ClubsHandler) GetClubMembers(c *gin.Context) {
	clubID, err := strconv.Atoi(c.Param("id"))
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

// UpdateMemberRole promotes/demotes a club member (owner only)
func (h *ClubsHandler) UpdateMemberRole(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}
	targetUserID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var req UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.clubsService.UpdateMemberRole(clubID, userID.(int), targetUserID, req.Role); err != nil {
		if errors.Is(err, clubs.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Only the club owner can change member roles"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Member role updated"})
}

// RemoveMember kicks a member from the club (owner/admin)
func (h *ClubsHandler) RemoveMember(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}
	targetUserID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if err := h.clubsService.RemoveMember(clubID, userID.(int), targetUserID); err != nil {
		if errors.Is(err, clubs.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions to remove this member"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Member removed"})
}

// GetClubQuizzes returns quizzes scoped to a specific club
func (h *ClubsHandler) GetClubQuizzes(c *gin.Context) {
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	if h.quizService == nil {
		c.JSON(http.StatusOK, []quiz.QuizSummary{})
		return
	}

	quizzes, err := h.quizService.GetClubQuizzes(clubID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get club quizzes"})
		return
	}

	c.JSON(http.StatusOK, quizzes)
}

type GenerateClubQuizRequest struct {
	Topic         string `json:"topic" binding:"max=200"`
	SourceText    string `json:"source_text" binding:"max=6000"`
	Category      string `json:"category" binding:"max=50"`
	Difficulty    string `json:"difficulty"`     // easy, medium, hard
	QuestionCount int    `json:"question_count"` // 3..20
	Provider      string `json:"provider"`       // gemini, openai, anthropic
	Model         string `json:"model"`
	IsPublic      bool   `json:"is_public"`
	AutoPublish   *bool  `json:"auto_publish"` // default true
}

// GenerateClubQuiz uses the configured LLM provider to generate (and optionally publish) a club-scoped quiz.
func (h *ClubsHandler) GenerateClubQuiz(c *gin.Context) {
	userID, _ := c.Get("userID")
	clubID, err := strconv.Atoi(c.Param("id"))
	if err != nil || clubID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid club ID"})
		return
	}

	if h.llmService == nil || h.quizService == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI quiz generation is not available"})
		return
	}

	club, err := h.clubsService.GetClub(clubID, userID.(int))
	if err != nil {
		if errors.Is(err, clubs.ErrClubNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Club not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load club"})
		return
	}

	if !club.IsMember {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only club members can generate quizzes for this club"})
		return
	}

	var req GenerateClubQuizRequest
	var docName string
	contentType := strings.ToLower(c.GetHeader("Content-Type"))

	if strings.HasPrefix(contentType, "multipart/form-data") {
		filename, docText, docErr := extractUploadedDocument(c)
		if docErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": docErr.Error()})
			return
		}
		docName = filename
		qCount, _ := strconv.Atoi(c.PostForm("question_count"))
		isPub := strings.EqualFold(c.PostForm("is_public"), "true") || c.PostForm("is_public") == "1"
		autoPub := true
		if rawAP := strings.TrimSpace(c.PostForm("auto_publish")); rawAP != "" {
			autoPub = strings.EqualFold(rawAP, "true") || rawAP == "1"
		}
		req = GenerateClubQuizRequest{
			Topic:         strings.TrimSpace(c.PostForm("topic")),
			SourceText:    docText,
			Category:      strings.TrimSpace(c.PostForm("category")),
			Difficulty:    strings.TrimSpace(c.PostForm("difficulty")),
			QuestionCount: qCount,
			Provider:      strings.TrimSpace(c.PostForm("provider")),
			Model:         strings.TrimSpace(c.PostForm("model")),
			IsPublic:      isPub,
			AutoPublish:   &autoPub,
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	topic := strings.TrimSpace(req.Topic)
	if topic == "" && docName == "" {
		topic = club.Name
		if strings.TrimSpace(club.Description) != "" {
			topic = club.Name + " — " + strings.TrimSpace(club.Description)
		}
	}

	draft, err := h.llmService.GenerateQuiz(c.Request.Context(), userID.(int), llm.GenerateQuizRequest{
		Topic:           topic,
		SourceText:      req.SourceText,
		DocumentName:    docName,
		Category:        req.Category,
		Difficulty:      req.Difficulty,
		QuestionCount:   req.QuestionCount,
		Provider:        req.Provider,
		Model:           req.Model,
		ClubName:        club.Name,
		ClubDescription: club.Description,
	})
	if err != nil {
		if errors.Is(err, llm.ErrUnsupportedProvider) || errors.Is(err, llm.ErrAPIKeyNotConfigured) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	autoPublish := true
	if req.AutoPublish != nil {
		autoPublish = *req.AutoPublish
	}

	if !autoPublish {
		c.JSON(http.StatusOK, gin.H{
			"published": false,
			"draft":     draft,
		})
		return
	}

	isPub := req.IsPublic
	cid := clubID
	saved, err := h.quizService.CreateQuiz(userID.(int), quiz.QuizCreate{
		Title:        draft.Title,
		Description:  draft.Description,
		Category:     draft.Category,
		Difficulty:   draft.Difficulty,
		ClubID:       &cid,
		IsPublic:     &isPub,
		AIGenerated:  true,
		SourcePrompt: draft.SourcePrompt,
		Questions:    draft.Questions,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Generated quiz could not be saved: " + err.Error()})
		return
	}

	if h.gamificationService != nil {
		go func(uid int) {
			_, _ = h.gamificationService.CheckAndUnlockAchievements(uid, 0, false)
		}(userID.(int))
	}

	c.JSON(http.StatusCreated, gin.H{
		"published":     true,
		"quiz":          saved,
		"provider_used": draft.ProviderUsed,
		"model_used":    draft.ModelUsed,
	})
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
