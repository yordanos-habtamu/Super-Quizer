package api

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/llm"
)

type LLMHandler struct {
	llmService *llm.LLMService
}

func NewLLMHandler(llmService *llm.LLMService) *LLMHandler {
	return &LLMHandler{llmService: llmService}
}

// ListKeys returns provider key availability (never exposing raw secrets)
func (h *LLMHandler) ListKeys(c *gin.Context) {
	userID, _ := c.Get("userID")

	statuses, err := h.llmService.ListProviderStatuses(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch LLM key settings"})
		return
	}

	c.JSON(http.StatusOK, statuses)
}

// SaveKey stores an encrypted BYOK key for the authenticated user
func (h *LLMHandler) SaveKey(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req llm.SaveKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.llmService.SaveAPIKey(userID.(int), req); err != nil {
		if errors.Is(err, llm.ErrUnsupportedProvider) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save API key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "API key saved securely"})
}

// DeleteKey removes a user's stored BYOK key
func (h *LLMHandler) DeleteKey(c *gin.Context) {
	userID, _ := c.Get("userID")
	provider := c.Param("provider")

	if err := h.llmService.DeleteAPIKey(userID.(int), provider); err != nil {
		if errors.Is(err, llm.ErrUnsupportedProvider) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete API key"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "API key removed"})
}

// extractUploadedDocument reads an uploaded `file` field from a multipart request and extracts plain text.
func extractUploadedDocument(c *gin.Context) (filename string, extractedText string, err error) {
	header, err := c.FormFile("file")
	if err != nil {
		return "", "", errors.New("please upload a document file (PDF, DOCX, TXT, MD, or CSV)")
	}
	if header.Size > llm.MaxDocumentBytes {
		return "", "", llm.ErrDocumentTooLarge
	}

	f, err := header.Open()
	if err != nil {
		return "", "", errors.New("failed to read uploaded document")
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, llm.MaxDocumentBytes+1))
	if err != nil {
		return "", "", errors.New("failed to read uploaded document")
	}
	if int64(len(data)) > llm.MaxDocumentBytes {
		return "", "", llm.ErrDocumentTooLarge
	}

	start := time.Now()
	slog.Info("Extracting uploaded document for AI quiz generation",
		"filename", header.Filename,
		"size_bytes", len(data),
	)

	text, err := llm.ExtractDocumentText(header.Filename, data)
	if err != nil {
		slog.Error("Document extraction failed",
			"filename", header.Filename,
			"elapsed_ms", time.Since(start).Milliseconds(),
			"error", err,
		)
		return "", "", err
	}

	slog.Info("Document extraction succeeded",
		"filename", header.Filename,
		"extracted_chars", len(text),
		"elapsed_ms", time.Since(start).Milliseconds(),
	)
	return header.Filename, text, nil
}

// GenerateQuiz calls the configured LLM provider from either a JSON topic request or a multipart document upload.
func (h *LLMHandler) GenerateQuiz(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req llm.GenerateQuizRequest
	contentType := strings.ToLower(c.GetHeader("Content-Type"))

	if strings.HasPrefix(contentType, "multipart/form-data") {
		filename, docText, err := extractUploadedDocument(c)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		qCount, _ := strconv.Atoi(c.PostForm("question_count"))
		req = llm.GenerateQuizRequest{
			Topic:         strings.TrimSpace(c.PostForm("topic")),
			SourceText:    docText,
			DocumentName:  filename,
			Category:      strings.TrimSpace(c.PostForm("category")),
			Difficulty:    strings.TrimSpace(c.PostForm("difficulty")),
			QuestionCount: qCount,
			Provider:      strings.TrimSpace(c.PostForm("provider")),
			Model:         strings.TrimSpace(c.PostForm("model")),
		}
	} else {
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if strings.TrimSpace(req.Topic) == "" && strings.TrimSpace(req.SourceText) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Topic is required"})
			return
		}
	}

	draft, err := h.llmService.GenerateQuiz(c.Request.Context(), userID.(int), req)
	if err != nil {
		if errors.Is(err, llm.ErrUnsupportedProvider) || errors.Is(err, llm.ErrAPIKeyNotConfigured) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, draft)
}
