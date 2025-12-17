package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
)

type QuizHandler struct {
	quizService *quiz.QuizService
}

func NewQuizHandler(quizService *quiz.QuizService) *QuizHandler {
	return &QuizHandler{quizService: quizService}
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create quiz"})
		return
	}

	c.JSON(http.StatusCreated, createdQuiz)
}

// GetQuiz retrieves a quiz by ID
func (h *QuizHandler) GetQuiz(c *gin.Context) {
	quizIDStr := c.Param("id")
	quizID, err := strconv.Atoi(quizIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid quiz ID"})
		return
	}

	quiz, err := h.quizService.GetQuiz(quizID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Quiz not found"})
		return
	}

	c.JSON(http.StatusOK, quiz)
}

// ListQuizzes retrieves quizzes with optional filters
func (h *QuizHandler) ListQuizzes(c *gin.Context) {
	category := c.DefaultQuery("category", "")
	difficulty := c.DefaultQuery("difficulty", "")
	limitStr := c.DefaultQuery("limit", "20")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	quizzes, err := h.quizService.GetQuizzes(category, difficulty, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get quizzes"})
		return
	}

	c.JSON(http.StatusOK, quizzes)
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
	quizIDStr := c.Param("id")
	quizID, err := strconv.Atoi(quizIDStr)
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
