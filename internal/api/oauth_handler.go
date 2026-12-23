package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yordanos-habtamu/quizapp/internal/auth"
	"github.com/yordanos-habtamu/quizapp/internal/config"
	"github.com/yordanos-habtamu/quizapp/internal/game"
)

type oauthStatePayload struct {
	Provider     string `json:"provider"`
	Mode         string `json:"mode"` // "login" or "link"
	UserID       int    `json:"user_id,omitempty"`
	ReturnOrigin string `json:"return_origin"`
	RedirectURI  string `json:"redirect_uri"`
}

type oauthTicketPayload struct {
	UserID   int    `json:"user_id"`
	Provider string `json:"provider"`
	IsNew    bool   `json:"is_new"`
}

type OAuthHandler struct {
	authService         *auth.AuthService
	gamificationService *game.GamificationService
	redis               *redis.Client
	cfg                 *config.Config

	memMu      sync.Mutex
	memStates  map[string]oauthStatePayload
	memTickets map[string]oauthTicketPayload
}

func NewOAuthHandler(
	authService *auth.AuthService,
	gamificationService *game.GamificationService,
	cfg *config.Config,
) *OAuthHandler {
	return &OAuthHandler{
		authService:         authService,
		gamificationService: gamificationService,
		redis:               cfg.RedisClient,
		cfg:                 cfg,
		memStates:           make(map[string]oauthStatePayload),
		memTickets:          make(map[string]oauthTicketPayload),
	}
}

func (h *OAuthHandler) providerCredentials(provider string) (clientID, clientSecret, configuredRedirect string, ok bool) {
	switch strings.ToLower(provider) {
	case "google":
		if h.cfg.GoogleClientID == "" || h.cfg.GoogleClientSecret == "" {
			return "", "", "", false
		}
		return h.cfg.GoogleClientID, h.cfg.GoogleClientSecret, h.cfg.GoogleRedirectURL, true
	case "facebook":
		if h.cfg.FacebookAppID == "" || h.cfg.FacebookAppSecret == "" {
			return "", "", "", false
		}
		return h.cfg.FacebookAppID, h.cfg.FacebookAppSecret, h.cfg.FacebookRedirectURL, true
	default:
		return "", "", "", false
	}
}

// GetProviders reports which OAuth sign-in providers are configured on the server.
func (h *OAuthHandler) GetProviders(c *gin.Context) {
	_, _, _, googleEnabled := h.providerCredentials("google")
	_, _, _, facebookEnabled := h.providerCredentials("facebook")

	c.JSON(http.StatusOK, gin.H{
		"google":   googleEnabled,
		"facebook": facebookEnabled,
	})
}

// StartOAuth initiates a login/register OAuth 2.0 redirect flow for Google or Facebook.
func (h *OAuthHandler) StartOAuth(c *gin.Context) {
	provider := strings.ToLower(strings.TrimSpace(c.Param("provider")))
	clientID, _, configuredRedirect, ok := h.providerCredentials(provider)
	if !ok {
		returnOrigin := h.resolveReturnOrigin(c, c.Query("origin"))
		redirectURL := fmt.Sprintf("%s/auth/callback?error=%s", returnOrigin, url.QueryEscape(fmt.Sprintf("%s sign-in is not configured on the server yet.", capitalize(provider))))
		c.Redirect(http.StatusTemporaryRedirect, redirectURL)
		return
	}

	returnOrigin := h.resolveReturnOrigin(c, c.Query("origin"))
	redirectURI := h.resolveRedirectURI(c, provider, configuredRedirect, returnOrigin)

	state := generateOAuthToken(24)
	payload := oauthStatePayload{
		Provider:     provider,
		Mode:         "login",
		ReturnOrigin: returnOrigin,
		RedirectURI:  redirectURI,
	}
	if err := h.saveState(c.Request.Context(), state, payload); err != nil {
		slog.Error("oauth: failed to persist state", "provider", provider, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize OAuth flow"})
		return
	}

	authURL, err := auth.BuildOAuthAuthURL(provider, clientID, redirectURI, state)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported OAuth provider"})
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, authURL)
}

// StartLinkOAuth generates a provider authorization URL for an already-authenticated user to link their social account.
func (h *OAuthHandler) StartLinkOAuth(c *gin.Context) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	provider := strings.ToLower(strings.TrimSpace(c.Param("provider")))
	clientID, _, configuredRedirect, ok := h.providerCredentials(provider)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("%s OAuth is not configured on the server", capitalize(provider))})
		return
	}

	var req struct {
		Origin string `json:"origin"`
	}
	_ = c.ShouldBindJSON(&req)

	returnOrigin := h.resolveReturnOrigin(c, req.Origin)
	redirectURI := h.resolveRedirectURI(c, provider, configuredRedirect, returnOrigin)

	state := generateOAuthToken(24)
	payload := oauthStatePayload{
		Provider:     provider,
		Mode:         "link",
		UserID:       userIDVal.(int),
		ReturnOrigin: returnOrigin,
		RedirectURI:  redirectURI,
	}
	if err := h.saveState(c.Request.Context(), state, payload); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to initialize account linking"})
		return
	}

	authURL, err := auth.BuildOAuthAuthURL(provider, clientID, redirectURI, state)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported OAuth provider"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// HandleCallback processes the OAuth provider redirect, upserts/links the user, and redirects back to the SPA.
func (h *OAuthHandler) HandleCallback(c *gin.Context) {
	provider := strings.ToLower(strings.TrimSpace(c.Param("provider")))
	fallbackOrigin := h.cfg.FrontendURL
	if fallbackOrigin == "" {
		fallbackOrigin = "http://localhost:5173"
	}

	if errParam := c.Query("error"); errParam != "" {
		desc := c.Query("error_description")
		if desc == "" {
			desc = "Sign-in was cancelled."
		}
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?error=%s", fallbackOrigin, url.QueryEscape(desc)))
		return
	}

	state := strings.TrimSpace(c.Query("state"))
	code := strings.TrimSpace(c.Query("code"))
	if state == "" || code == "" {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?error=%s", fallbackOrigin, url.QueryEscape("Invalid OAuth callback parameters.")))
		return
	}

	statePayload, err := h.consumeState(c.Request.Context(), state)
	if err != nil || statePayload.Provider != provider {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?error=%s", fallbackOrigin, url.QueryEscape("Sign-in session expired. Please try again.")))
		return
	}

	returnOrigin := statePayload.ReturnOrigin
	if returnOrigin == "" {
		returnOrigin = fallbackOrigin
	}

	clientID, clientSecret, _, ok := h.providerCredentials(provider)
	if !ok {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?error=%s", returnOrigin, url.QueryEscape("OAuth provider is not configured.")))
		return
	}

	profile, err := auth.ExchangeOAuthCode(c.Request.Context(), provider, clientID, clientSecret, statePayload.RedirectURI, code)
	if err != nil {
		slog.Error("oauth: code exchange failed", "provider", provider, "error", err)
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?error=%s", returnOrigin, url.QueryEscape(fmt.Sprintf("Could not complete %s sign-in. Please try again.", capitalize(provider)))))
		return
	}

	// Linking flow for an already signed-in user
	if statePayload.Mode == "link" && statePayload.UserID > 0 {
		if err := h.authService.LinkOAuthAccount(statePayload.UserID, *profile); err != nil {
			msg := "Could not link social account."
			if errors.Is(err, auth.ErrOAuthAlreadyLinked) {
				msg = err.Error()
			}
			c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/profile?oauth_error=%s", returnOrigin, url.QueryEscape(msg)))
			return
		}
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/profile?oauth_linked=%s", returnOrigin, url.QueryEscape(provider)))
		return
	}

	// Standard login / auto-register flow
	user, isNew, err := h.authService.FindOrCreateOAuthUser(*profile)
	if err != nil {
		slog.Error("oauth: user lookup/creation failed", "provider", provider, "error", err)
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?error=%s", returnOrigin, url.QueryEscape("Could not sign into your account.")))
		return
	}

	if h.gamificationService != nil {
		_ = h.gamificationService.UpdateDailyLoginStreak(user.ID)
	}

	ticket := generateOAuthToken(24)
	if err := h.saveTicket(c.Request.Context(), ticket, oauthTicketPayload{
		UserID:   user.ID,
		Provider: provider,
		IsNew:    isNew,
	}); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?error=%s", returnOrigin, url.QueryEscape("Failed to finalize sign-in.")))
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/auth/callback?ticket=%s&provider=%s", returnOrigin, url.QueryEscape(ticket), url.QueryEscape(provider)))
}

// ExchangeTicket trades a single-use 60s OAuth ticket for a standard JWT + User payload.
func (h *OAuthHandler) ExchangeTicket(c *gin.Context) {
	var req struct {
		Ticket string `json:"ticket" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ticket is required"})
		return
	}

	payload, err := h.consumeTicket(c.Request.Context(), strings.TrimSpace(req.Ticket))
	if err != nil || payload.UserID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired sign-in ticket"})
		return
	}

	user, err := h.authService.GetUserByID(payload.UserID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account not found"})
		return
	}

	token, err := h.authService.GenerateToken(user.ID, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		Token: token,
		User:  user,
	})
}

// UnlinkProvider disconnects Google or Facebook from the authenticated user's profile.
func (h *OAuthHandler) UnlinkProvider(c *gin.Context) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	provider := strings.ToLower(strings.TrimSpace(c.Param("provider")))
	if err := h.authService.UnlinkOAuthAccount(userIDVal.(int), provider); err != nil {
		if errors.Is(err, auth.ErrUnsupportedProvider) || errors.Is(err, auth.ErrCannotUnlinkLastLogin) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to disconnect account"})
		return
	}

	providers, _ := h.authService.ListConnectedProviders(userIDVal.(int))
	c.JSON(http.StatusOK, gin.H{
		"message":             fmt.Sprintf("%s disconnected", capitalize(provider)),
		"connected_providers": providers,
	})
}

func (h *OAuthHandler) resolveReturnOrigin(c *gin.Context, requestedOrigin string) string {
	candidate := strings.TrimRight(strings.TrimSpace(requestedOrigin), "/")
	if candidate != "" && IsOriginAllowed(candidate, h.cfg.CORSOrigins) {
		return candidate
	}
	if headerOrigin := strings.TrimRight(strings.TrimSpace(c.GetHeader("Origin")), "/"); headerOrigin != "" && IsOriginAllowed(headerOrigin, h.cfg.CORSOrigins) {
		return headerOrigin
	}
	if ref := strings.TrimSpace(c.GetHeader("Referer")); ref != "" {
		if parsed, err := url.Parse(ref); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			refOrigin := parsed.Scheme + "://" + parsed.Host
			if IsOriginAllowed(refOrigin, h.cfg.CORSOrigins) {
				return refOrigin
			}
		}
	}
	if h.cfg.FrontendURL != "" {
		return strings.TrimRight(h.cfg.FrontendURL, "/")
	}
	return "http://localhost:5173"
}

func (h *OAuthHandler) resolveRedirectURI(c *gin.Context, provider, configuredRedirect, returnOrigin string) string {
	if strings.TrimSpace(configuredRedirect) != "" {
		return strings.TrimSpace(configuredRedirect)
	}
	// When accessed through Vite proxy or ngrok, using the frontend origin ensures the same public host receives /api/v1/auth/oauth/:provider/callback.
	if returnOrigin != "" {
		return fmt.Sprintf("%s/api/v1/auth/oauth/%s/callback", strings.TrimRight(returnOrigin, "/"), provider)
	}
	scheme := "http"
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	} else if c.Request.TLS != nil {
		scheme = "https"
	}
	host := c.GetHeader("X-Forwarded-Host")
	if host == "" {
		host = c.Request.Host
	}
	return fmt.Sprintf("%s://%s/api/v1/auth/oauth/%s/callback", scheme, host, provider)
}

func (h *OAuthHandler) saveState(ctx context.Context, state string, payload oauthStatePayload) error {
	if h.redis != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if err := h.redis.Set(ctx, "oauth:state:"+state, raw, 10*time.Minute).Err(); err == nil {
			return nil
		}
	}
	h.memMu.Lock()
	h.memStates[state] = payload
	h.memMu.Unlock()
	return nil
}

func (h *OAuthHandler) consumeState(ctx context.Context, state string) (*oauthStatePayload, error) {
	if h.redis != nil {
		raw, err := h.redis.GetDel(ctx, "oauth:state:"+state).Result()
		if err == nil {
			var payload oauthStatePayload
			if err := json.Unmarshal([]byte(raw), &payload); err == nil {
				return &payload, nil
			}
		}
	}
	h.memMu.Lock()
	defer h.memMu.Unlock()
	payload, ok := h.memStates[state]
	if !ok {
		return nil, errors.New("state not found")
	}
	delete(h.memStates, state)
	return &payload, nil
}

func (h *OAuthHandler) saveTicket(ctx context.Context, ticket string, payload oauthTicketPayload) error {
	if h.redis != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if err := h.redis.Set(ctx, "oauth:ticket:"+ticket, raw, 60*time.Second).Err(); err == nil {
			return nil
		}
	}
	h.memMu.Lock()
	h.memTickets[ticket] = payload
	h.memMu.Unlock()
	return nil
}

func (h *OAuthHandler) consumeTicket(ctx context.Context, ticket string) (*oauthTicketPayload, error) {
	if h.redis != nil {
		raw, err := h.redis.GetDel(ctx, "oauth:ticket:"+ticket).Result()
		if err == nil {
			var payload oauthTicketPayload
			if err := json.Unmarshal([]byte(raw), &payload); err == nil {
				return &payload, nil
			}
		}
	}
	h.memMu.Lock()
	defer h.memMu.Unlock()
	payload, ok := h.memTickets[ticket]
	if !ok {
		return nil, errors.New("ticket not found")
	}
	delete(h.memTickets, ticket)
	return &payload, nil
}

func generateOAuthToken(numBytes int) string {
	b := make([]byte, numBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
