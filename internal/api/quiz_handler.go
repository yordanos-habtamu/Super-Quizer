package api

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/game"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
)

type QuizHandler struct {
	quizService         *quiz.QuizService
	gamificationService *game.GamificationService
}

func NewQuizHandler(quizService *quiz.QuizService, gamificationService *game.GamificationService) *QuizHandler {
	return &QuizHandler{
		quizService:         quizService,
		gamificationService: gamificationService,
	}
}

// CreateQuiz creates a new quiz
func (h *QuizHandler) CreateQuiz(c *gin.Context) {
	userID, _ := c.Get("userID")

	var quizData quiz.QuizCreate
	if err := c.ShouldBindJSON(&quizData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdQuiz, err := h.quizService.CreateQuiz(userID.(int), quizData)
	if err != nil {
		if errors.Is(err, quiz.ErrInvalidQuiz) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create quiz"})
		return
	}

	if h.gamificationService != nil {
		go func(uid int) {
			_, _ = h.gamificationService.CheckAndUnlockAchievements(uid, 0, false)
		}(userID.(int))
	}

	c.JSON(http.StatusCreated, createdQuiz)
}

// UpdateQuiz updates an existing quiz (creator only)
func (h *QuizHandler) UpdateQuiz(c *gin.Context) {
	userID, _ := c.Get("userID")
	quizID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	var updateData quiz.QuizUpdate
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updated, err := h.quizService.UpdateQuiz(quizID, userID.(int), updateData)
	if err != nil {
		if errors.Is(err, quiz.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
			return
		}
		if errors.Is(err, quiz.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Only the creator can edit this quiz"})
			return
		}
		if errors.Is(err, quiz.ErrInvalidQuiz) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update quiz"})
		return
	}

	c.JSON(http.StatusOK, updated)
}

// GetQuiz retrieves public quiz metadata by ID (without answer keys)
func (h *QuizHandler) GetQuiz(c *gin.Context) {
	quizID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	q, err := h.quizService.GetQuizSummary(quizID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	c.JSON(http.StatusOK, q)
}

// GetQuizForManage retrieves full quiz details including answer keys for the quiz creator
func (h *QuizHandler) GetQuizForManage(c *gin.Context) {
	userID, _ := c.Get("userID")
	quizID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	q, err := h.quizService.GetQuizForCreator(quizID, userID.(int))
	if err != nil {
		if errors.Is(err, quiz.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Only the quiz creator can manage this quiz"})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	c.JSON(http.StatusOK, q)
}

// ListQuizzes retrieves public quiz summaries with optional filters, search, and pagination
func (h *QuizHandler) ListQuizzes(c *gin.Context) {
	category := c.DefaultQuery("category", "")
	difficulty := c.DefaultQuery("difficulty", "")
	search := c.DefaultQuery("q", "")
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	quizzes, err := h.quizService.GetQuizzes(category, difficulty, search, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get quizzes"})
		return
	}

	c.JSON(http.StatusOK, quizzes)
}

// GetCategories returns distinct categories for public quizzes
func (h *QuizHandler) GetCategories(c *gin.Context) {
	categories, err := h.quizService.GetCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get categories"})
		return
	}

	c.JSON(http.StatusOK, categories)
}

// GetUserQuizzes retrieves quizzes created by the authenticated user
func (h *QuizHandler) GetUserQuizzes(c *gin.Context) {
	userID, _ := c.Get("userID")

	quizzes, err := h.quizService.GetUserQuizzes(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get quizzes"})
		return
	}

	c.JSON(http.StatusOK, quizzes)
}

// DeleteQuiz deletes a quiz
func (h *QuizHandler) DeleteQuiz(c *gin.Context) {
	userID, _ := c.Get("userID")
	quizID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	err = h.quizService.DeleteQuiz(quizID, userID.(int))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Cannot delete quiz"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Quiz deleted"})
}
