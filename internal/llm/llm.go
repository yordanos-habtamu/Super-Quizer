package llm

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"github.com/yordanos-habtamu/quizapp/internal/utils"
)

var (
	ErrUnsupportedProvider = errors.New("unsupported provider: must be gemini, openai, or anthropic")
	ErrAPIKeyNotConfigured = errors.New("no API key configured for this provider; add your own key in Profile settings or configure a server key")
)

var defaultModels = map[string]string{
	"gemini":    "gemini-3.8-flash",
	"openai":    "gpt-4o-mini",
	"anthropic": "claude-3-5-haiku-latest",
}

// geminiFallbackModels lists Gemini free-tier models tried in order when the primary model
// returns 503 (high demand), 429 (quota), or 404 (not enabled on key).
var geminiFallbackModels = []string{
	"gemini-3.8-flash",
	"gemini-3.6-flash",
	"gemini-3.5-flash-lite",
	"gemini-2.5-flash",
}

// buildGeminiModelChain returns a deduplicated ordered list starting with primary.
func buildGeminiModelChain(primary string) []string {
	primary = strings.TrimSpace(primary)
	seen := make(map[string]bool, len(geminiFallbackModels)+1)
	chain := make([]string, 0, len(geminiFallbackModels)+1)
	if primary != "" {
		seen[primary] = true
		chain = append(chain, primary)
	}
	for _, m := range geminiFallbackModels {
		if !seen[m] {
			seen[m] = true
			chain = append(chain, m)
		}
	}
	return chain
}

func isRetryableProviderError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	msg := err.Error()
	return strings.Contains(msg, "HTTP 503") ||
		strings.Contains(msg, "HTTP 429") ||
		strings.Contains(msg, "HTTP 404") ||
		strings.Contains(msg, "UNAVAILABLE") ||
		strings.Contains(msg, "RESOURCE_EXHAUSTED") ||
		strings.Contains(msg, "context deadline exceeded")
}

// DefaultModelFor returns the configured default model for a provider.
func DefaultModelFor(provider string) string {
	return defaultModels[strings.ToLower(strings.TrimSpace(provider))]
}

type ProviderKeyStatus struct {
	Provider        string     `json:"provider"`
	HasUserKey      bool       `json:"has_user_key"`
	HasServerKey    bool       `json:"has_server_key"`
	DefaultModel    string     `json:"default_model"`
	RecommendedHint string     `json:"recommended_model"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`
}

type SaveKeyRequest struct {
	Provider     string `json:"provider" binding:"required"`
	APIKey       string `json:"api_key" binding:"required,min=8"`
	DefaultModel string `json:"default_model"`
}

type GenerateQuizRequest struct {
	Topic           string `json:"topic" binding:"max=200"`
	SourceText      string `json:"source_text" binding:"max=16000"`
	DocumentName    string `json:"document_name,omitempty"`
	Category        string `json:"category" binding:"max=50"`
	Difficulty      string `json:"difficulty"`     // easy, medium, hard
	QuestionCount   int    `json:"question_count"` // 3..20
	Provider        string `json:"provider"`       // gemini, openai, anthropic
	Model           string `json:"model"`
	ClubName        string `json:"club_name,omitempty"`
	ClubDescription string `json:"club_description,omitempty"`
}

type QuizDraft struct {
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	Category     string          `json:"category"`
	Difficulty   string          `json:"difficulty"`
	AIGenerated  bool            `json:"ai_generated"`
	SourcePrompt string          `json:"source_prompt"`
	ProviderUsed string          `json:"provider_used"`
	ModelUsed    string          `json:"model_used"`
	Questions    []quiz.Question `json:"questions"`
}

type LLMService struct {
	DB            *sql.DB
	EncryptionKey string
	ServerKeys    map[string]string
	HTTPClient    *http.Client
}

func (s *LLMService) httpClient() *http.Client {
	if s.HTTPClient != nil {
		return s.HTTPClient
	}
	return &http.Client{Timeout: 45 * time.Second}
}

func normalizeProvider(p string) (string, error) {
	p = strings.ToLower(strings.TrimSpace(p))
	if _, ok := defaultModels[p]; !ok {
		return "", ErrUnsupportedProvider
	}
	return p, nil
}

// SaveAPIKey encrypts and stores a user's BYOK LLM key.
func (s *LLMService) SaveAPIKey(userID int, req SaveKeyRequest) error {
	provider, err := normalizeProvider(req.Provider)
	if err != nil {
		return err
	}

	encrypted, err := utils.Encrypt(strings.TrimSpace(req.APIKey), s.EncryptionKey)
	if err != nil {
		return err
	}

	model := strings.TrimSpace(req.DefaultModel)
	if model == "" {
		model = defaultModels[provider]
	}

	query := `
		INSERT INTO llm_api_keys (user_id, provider, api_key_encrypted, default_model, updated_at)
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id, provider) DO UPDATE
		SET api_key_encrypted = EXCLUDED.api_key_encrypted,
		    default_model = EXCLUDED.default_model,
		    updated_at = CURRENT_TIMESTAMP
	`
	_, err = s.DB.Exec(query, userID, provider, encrypted, model)
	return err
}

// DeleteAPIKey removes a user's stored BYOK key for a provider.
func (s *LLMService) DeleteAPIKey(userID int, provider string) error {
	norm, err := normalizeProvider(provider)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`DELETE FROM llm_api_keys WHERE user_id = $1 AND provider = $2`, userID, norm)
	return err
}

// ListProviderStatuses returns status for all supported providers (never returning raw API keys).
func (s *LLMService) ListProviderStatuses(userID int) ([]ProviderKeyStatus, error) {
	userKeys := make(map[string]struct {
		model     string
		updatedAt time.Time
	})

	if s.DB != nil {
		rows, err := s.DB.Query(
			`SELECT provider, COALESCE(default_model, ''), updated_at FROM llm_api_keys WHERE user_id = $1`,
			userID,
		)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var prov, model string
			var updatedAt time.Time
			if err := rows.Scan(&prov, &model, &updatedAt); err != nil {
				return nil, err
			}
			userKeys[prov] = struct {
				model     string
				updatedAt time.Time
			}{model: model, updatedAt: updatedAt}
		}
	}

	ordered := []string{"gemini", "openai", "anthropic"}
	result := make([]ProviderKeyStatus, 0, len(ordered))
	for _, prov := range ordered {
		status := ProviderKeyStatus{
			Provider:        prov,
			HasServerKey:    s.ServerKeys[prov] != "",
			DefaultModel:    defaultModels[prov],
			RecommendedHint: defaultModels[prov],
		}
		if info, ok := userKeys[prov]; ok {
			status.HasUserKey = true
			if info.model != "" {
				status.DefaultModel = info.model
			}
			t := info.updatedAt
			status.UpdatedAt = &t
		}
		result = append(result, status)
	}
	return result, nil
}

func (s *LLMService) resolveAPIKey(userID int, provider string) (string, string, error) {
	if s.DB != nil {
		var enc, model string
		err := s.DB.QueryRow(
			`SELECT api_key_encrypted, COALESCE(default_model, '') FROM llm_api_keys WHERE user_id = $1 AND provider = $2`,
			userID, provider,
		).Scan(&enc, &model)
		if err == nil {
			key, decErr := utils.Decrypt(enc, s.EncryptionKey)
			if decErr == nil && key != "" {
				if model == "" {
					model = defaultModels[provider]
				}
				return key, model, nil
			}
		}
	}

	if serverKey := s.ServerKeys[provider]; serverKey != "" {
		return serverKey, defaultModels[provider], nil
	}

	return "", "", ErrAPIKeyNotConfigured
}

// GenerateQuiz calls the configured LLM provider and returns a validated QuizDraft.
func (s *LLMService) GenerateQuiz(ctx context.Context, userID int, req GenerateQuizRequest) (*QuizDraft, error) {
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		// Pick first provider that has a user or server key configured
		for _, candidate := range []string{"gemini", "openai", "anthropic"} {
			if _, _, err := s.resolveAPIKey(userID, candidate); err == nil {
				provider = candidate
				break
			}
		}
		if provider == "" {
			provider = "gemini"
		}
	}

	provider, err := normalizeProvider(provider)
	if err != nil {
		return nil, err
	}

	apiKey, defaultModel, err := s.resolveAPIKey(userID, provider)
	if err != nil {
		return nil, err
	}

	model := strings.TrimSpace(req.Model)
	if model == "" {
		model = defaultModel
	}

	count := req.QuestionCount
	if count < 3 {
		count = 5
	}
	if count > 20 {
		count = 20
	}

	difficulty := strings.ToLower(strings.TrimSpace(req.Difficulty))
	if difficulty != "easy" && difficulty != "medium" && difficulty != "hard" {
		difficulty = "medium"
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		category = "General Knowledge"
	}

	topic := strings.TrimSpace(req.Topic)
	docName := strings.TrimSpace(req.DocumentName)
	if topic == "" && strings.TrimSpace(req.SourceText) == "" {
		return nil, errors.New("either a topic or an uploaded document is required")
	}

	prompt := buildGenerationPrompt(topic, req.SourceText, docName, category, difficulty, count, req.ClubName, req.ClubDescription)

	callStart := time.Now()
	slog.Info("LLM quiz generation request started",
		"user_id", userID,
		"provider", provider,
		"model", model,
		"document", docName,
		"question_count", count,
		"prompt_chars", len(prompt),
	)

	var rawContent string
	usedModel := model
	switch provider {
	case "gemini":
		rawContent, usedModel, err = s.callGeminiWithFallback(ctx, apiKey, model, prompt)
	case "openai":
		rawContent, err = s.callOpenAI(ctx, apiKey, model, prompt)
	case "anthropic":
		rawContent, err = s.callAnthropic(ctx, apiKey, model, prompt)
	}
	if err != nil {
		slog.Error("LLM quiz generation failed",
			"user_id", userID,
			"provider", provider,
			"model", usedModel,
			"elapsed_ms", time.Since(callStart).Milliseconds(),
			"error", err,
		)
		return nil, err
	}

	slog.Info("LLM provider response received",
		"user_id", userID,
		"provider", provider,
		"model", usedModel,
		"elapsed_ms", time.Since(callStart).Milliseconds(),
		"response_chars", len(rawContent),
	)

	fallbackTopic := topic
	if fallbackTopic == "" && docName != "" {
		fallbackTopic = strings.TrimSuffix(docName, filepathExt(docName))
	}

	draft, err := ParseQuizDraftJSON(rawContent, fallbackTopic, category, difficulty)
	if err != nil {
		return nil, err
	}

	draft.AIGenerated = true
	if docName != "" {
		if topic != "" {
			draft.SourcePrompt = fmt.Sprintf("Document: %s (%s)", docName, topic)
		} else {
			draft.SourcePrompt = fmt.Sprintf("Document: %s", docName)
		}
	} else {
		draft.SourcePrompt = topic
	}
	draft.ProviderUsed = provider
	draft.ModelUsed = usedModel
	return draft, nil
}

func filepathExt(name string) string {
	if idx := strings.LastIndex(name, "."); idx >= 0 {
		return name[idx:]
	}
	return ""
}

func buildGenerationPrompt(topic, sourceText, documentName, category, difficulty string, count int, clubName, clubDesc string) string {
	var sb strings.Builder
	sb.WriteString("You are an expert trivia quiz designer. Generate a JSON object ONLY (no markdown, no commentary) with this exact schema:\n")
	sb.WriteString(`{"title":"string","description":"string","category":"string","difficulty":"easy|medium|hard","questions":[{"text":"string","options":["A","B","C","D"],"correct":0,"points":10,"explanation":"brief fun fact explaining the answer"}]}`)
	sb.WriteString("\nRules:\n")
	if documentName != "" {
		sb.WriteString(fmt.Sprintf("- Create exactly %d engaging, factually accurate multiple-choice questions strictly grounded in the uploaded document %q.\n", count, documentName))
		if topic != "" {
			sb.WriteString(fmt.Sprintf("- Focus especially on: %s\n", topic))
		}
	} else {
		sb.WriteString(fmt.Sprintf("- Create exactly %d engaging, factually accurate multiple-choice questions about: %s\n", count, topic))
	}
	sb.WriteString(fmt.Sprintf("- Category: %s\n", category))
	sb.WriteString(fmt.Sprintf("- Difficulty: %s\n", difficulty))
	if strings.TrimSpace(clubName) != "" {
		sb.WriteString(fmt.Sprintf("- This quiz is tailored for the trivia club %q", strings.TrimSpace(clubName)))
		if strings.TrimSpace(clubDesc) != "" {
			sb.WriteString(fmt.Sprintf(" (%s)", strings.TrimSpace(clubDesc)))
		}
		sb.WriteString(".\n")
	}
	sb.WriteString("- Each question must have exactly 4 distinct options, a valid 0-based integer `correct` index (0..3), and a concise 1-sentence `explanation`.\n")
	sb.WriteString("- Return strictly valid JSON only.\n")
	if strings.TrimSpace(sourceText) != "" {
		if documentName != "" {
			sb.WriteString(fmt.Sprintf("\nUploaded document (%s) content:\n", documentName))
		} else {
			sb.WriteString("\nBase the questions on the following reference material:\n")
		}
		sb.WriteString(sourceText)
	}
	return sb.String()
}

// ParseQuizDraftJSON extracts and validates a QuizDraft from raw LLM text output.
func ParseQuizDraftJSON(raw, fallbackTopic, fallbackCategory, fallbackDifficulty string) (*QuizDraft, error) {
	jsonStr := extractJSONObject(raw)
	if jsonStr == "" {
		return nil, errors.New("LLM response did not contain a valid JSON object")
	}

	var parsed struct {
		Title       string          `json:"title"`
		Description string          `json:"description"`
		Category    string          `json:"category"`
		Difficulty  string          `json:"difficulty"`
		Questions   []quiz.Question `json:"questions"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse LLM JSON: %w", err)
	}

	validated, err := quiz.ValidateQuestions(parsed.Questions)
	if err != nil {
		return nil, fmt.Errorf("LLM generated invalid questions: %w", err)
	}

	title := strings.TrimSpace(parsed.Title)
	if len(title) < 3 {
		title = fmt.Sprintf("%s Trivia", strings.TrimSpace(fallbackTopic))
	}
	cat := strings.TrimSpace(parsed.Category)
	if cat == "" {
		cat = fallbackCategory
	}
	diff := strings.ToLower(strings.TrimSpace(parsed.Difficulty))
	if diff != "easy" && diff != "medium" && diff != "hard" {
		diff = fallbackDifficulty
	}

	return &QuizDraft{
		Title:       title,
		Description: strings.TrimSpace(parsed.Description),
		Category:    cat,
		Difficulty:  diff,
		Questions:   validated,
	}, nil
}

func extractJSONObject(text string) string {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start == -1 || end == -1 || end <= start {
		return ""
	}
	return text[start : end+1]
}

func (s *LLMService) callGeminiWithFallback(ctx context.Context, apiKey, primaryModel, prompt string) (string, string, error) {
	chain := buildGeminiModelChain(primaryModel)
	var lastErr error
	lastModel := primaryModel

	for i, candidate := range chain {
		lastModel = candidate
		attemptCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
		raw, err := s.callGemini(attemptCtx, apiKey, candidate, prompt)
		cancel()
		if err == nil {
			return raw, candidate, nil
		}
		lastErr = err
		// If the parent request itself was canceled, stop immediately.
		if ctx.Err() != nil {
			break
		}
		if !isRetryableProviderError(err) || i == len(chain)-1 {
			break
		}
		slog.Warn("Gemini model unavailable; falling back to next model",
			"failed_model", candidate,
			"next_model", chain[i+1],
			"error", err,
		)
	}
	return "", lastModel, lastErr
}

func (s *LLMService) callGemini(ctx context.Context, apiKey, model, prompt string) (string, error) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", model)
	headers := map[string]string{
		"x-goog-api-key": apiKey,
	}
	payload := map[string]interface{}{
		"contents": []map[string]interface{}{
			{"parts": []map[string]string{{"text": prompt}}},
		},
		"generationConfig": map[string]interface{}{
			"responseMimeType": "application/json",
			"temperature":      0.7,
		},
	}

	bodyBytes, err := s.doJSONPost(ctx, url, headers, payload)
	if err != nil {
		return "", err
	}

	var resp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(bodyBytes, &resp); err != nil {
		return "", err
	}
	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("empty response from Gemini")
	}
	return resp.Candidates[0].Content.Parts[0].Text, nil
}

func (s *LLMService) callOpenAI(ctx context.Context, apiKey, model, prompt string) (string, error) {
	url := "https://api.openai.com/v1/chat/completions"
	headers := map[string]string{
		"Authorization": "Bearer " + apiKey,
	}
	payload := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": "You output strictly valid JSON objects with trivia questions."},
			{"role": "user", "content": prompt},
		},
		"response_format": map[string]string{"type": "json_object"},
		"temperature":     0.7,
	}

	bodyBytes, err := s.doJSONPost(ctx, url, headers, payload)
	if err != nil {
		return "", err
	}

	var resp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(bodyBytes, &resp); err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("empty response from OpenAI")
	}
	return resp.Choices[0].Message.Content, nil
}

func (s *LLMService) callAnthropic(ctx context.Context, apiKey, model, prompt string) (string, error) {
	url := "https://api.anthropic.com/v1/messages"
	headers := map[string]string{
		"x-api-key":         apiKey,
		"anthropic-version": "2023-06-01",
	}
	payload := map[string]interface{}{
		"model":      model,
		"max_tokens": 2048,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	bodyBytes, err := s.doJSONPost(ctx, url, headers, payload)
	if err != nil {
		return "", err
	}

	var resp struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(bodyBytes, &resp); err != nil {
		return "", err
	}
	if len(resp.Content) == 0 {
		return "", errors.New("empty response from Anthropic")
	}
	return resp.Content[0].Text, nil
}

func (s *LLMService) doJSONPost(ctx context.Context, url string, headers map[string]string, payload interface{}) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := s.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("LLM provider request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("LLM provider returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return respBody, nil
}
