package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/lib/pq"
)

var (
	ErrUnsupportedProvider   = errors.New("unsupported oauth provider")
	ErrOAuthAlreadyLinked    = errors.New("this social account is already linked to another user")
	ErrCannotUnlinkLastLogin = errors.New("set a password or link another provider before unlinking your only sign-in method")
	ErrOAuthExchangeFailed   = errors.New("failed to authenticate with oauth provider")
)

// OAuthProfile represents normalized identity information returned by Google or Facebook.
type OAuthProfile struct {
	Provider       string
	ProviderUserID string
	Email          string
	EmailVerified  bool
	DisplayName    string
	AvatarURL      string
}

var nonUsernameChars = regexp.MustCompile(`[^a-zA-Z0-9_.-]+`)

// BuildOAuthAuthURL constructs the provider's OAuth 2.0 authorization URL.
func BuildOAuthAuthURL(provider, clientID, redirectURI, state string) (string, error) {
	switch strings.ToLower(provider) {
	case "google":
		params := url.Values{}
		params.Set("client_id", clientID)
		params.Set("redirect_uri", redirectURI)
		params.Set("response_type", "code")
		params.Set("scope", "openid email profile")
		params.Set("state", state)
		params.Set("prompt", "select_account")
		return "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode(), nil

	case "facebook":
		params := url.Values{}
		params.Set("client_id", clientID)
		params.Set("redirect_uri", redirectURI)
		params.Set("response_type", "code")
		params.Set("scope", "public_profile,email")
		params.Set("state", state)
		return "https://www.facebook.com/v21.0/dialog/oauth?" + params.Encode(), nil

	default:
		return "", ErrUnsupportedProvider
	}
}

// ExchangeOAuthCode exchanges an authorization code with Google or Facebook and fetches the user's profile.
func ExchangeOAuthCode(ctx context.Context, provider, clientID, clientSecret, redirectURI, code string) (*OAuthProfile, error) {
	httpClient := &http.Client{Timeout: 12 * time.Second}

	switch strings.ToLower(provider) {
	case "google":
		return exchangeGoogleCode(ctx, httpClient, clientID, clientSecret, redirectURI, code)
	case "facebook":
		return exchangeFacebookCode(ctx, httpClient, clientID, clientSecret, redirectURI, code)
	default:
		return nil, ErrUnsupportedProvider
	}
}

func exchangeGoogleCode(ctx context.Context, client *http.Client, clientID, clientSecret, redirectURI, code string) (*OAuthProfile, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("redirect_uri", redirectURI)
	form.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: google token HTTP %d", ErrOAuthExchangeFailed, resp.StatusCode)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil || tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("%w: missing google access token", ErrOAuthExchangeFailed)
	}

	profileReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://openidconnect.googleapis.com/v1/userinfo", nil)
	if err != nil {
		return nil, err
	}
	profileReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)

	profileResp, err := client.Do(profileReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	defer profileResp.Body.Close()

	profileBody, _ := io.ReadAll(io.LimitReader(profileResp.Body, 1<<20))
	if profileResp.StatusCode < 200 || profileResp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: google userinfo HTTP %d", ErrOAuthExchangeFailed, profileResp.StatusCode)
	}

	var info struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := json.Unmarshal(profileBody, &info); err != nil || info.Sub == "" {
		return nil, fmt.Errorf("%w: invalid google profile", ErrOAuthExchangeFailed)
	}

	return &OAuthProfile{
		Provider:       "google",
		ProviderUserID: info.Sub,
		Email:          strings.TrimSpace(strings.ToLower(info.Email)),
		EmailVerified:  info.EmailVerified,
		DisplayName:    strings.TrimSpace(info.Name),
		AvatarURL:      strings.TrimSpace(info.Picture),
	}, nil
}

func exchangeFacebookCode(ctx context.Context, client *http.Client, appID, appSecret, redirectURI, code string) (*OAuthProfile, error) {
	tokenParams := url.Values{}
	tokenParams.Set("client_id", appID)
	tokenParams.Set("client_secret", appSecret)
	tokenParams.Set("redirect_uri", redirectURI)
	tokenParams.Set("code", code)

	tokenURL := "https://graph.facebook.com/v21.0/oauth/access_token?" + tokenParams.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: facebook token HTTP %d", ErrOAuthExchangeFailed, resp.StatusCode)
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil || tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("%w: missing facebook access token", ErrOAuthExchangeFailed)
	}

	profileParams := url.Values{}
	profileParams.Set("fields", "id,name,email,picture.type(large)")
	profileParams.Set("access_token", tokenResp.AccessToken)

	profileReq, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://graph.facebook.com/v21.0/me?"+profileParams.Encode(), nil)
	if err != nil {
		return nil, err
	}

	profileResp, err := client.Do(profileReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOAuthExchangeFailed, err)
	}
	defer profileResp.Body.Close()

	profileBody, _ := io.ReadAll(io.LimitReader(profileResp.Body, 1<<20))
	if profileResp.StatusCode < 200 || profileResp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: facebook profile HTTP %d", ErrOAuthExchangeFailed, profileResp.StatusCode)
	}

	var info struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Email   string `json:"email"`
		Picture struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		} `json:"picture"`
	}
	if err := json.Unmarshal(profileBody, &info); err != nil || info.ID == "" {
		return nil, fmt.Errorf("%w: invalid facebook profile", ErrOAuthExchangeFailed)
	}

	email := strings.TrimSpace(strings.ToLower(info.Email))
	return &OAuthProfile{
		Provider:       "facebook",
		ProviderUserID: info.ID,
		Email:          email,
		EmailVerified:  email != "",
		DisplayName:    strings.TrimSpace(info.Name),
		AvatarURL:      strings.TrimSpace(info.Picture.Data.URL),
	}, nil
}

// FindOrCreateOAuthUser locates an existing user by OAuth link or verified email, or provisions a new account.
func (s *AuthService) FindOrCreateOAuthUser(profile OAuthProfile) (*User, bool, error) {
	provider := strings.ToLower(strings.TrimSpace(profile.Provider))
	if provider != "google" && provider != "facebook" {
		return nil, false, ErrUnsupportedProvider
	}
	if strings.TrimSpace(profile.ProviderUserID) == "" {
		return nil, false, ErrOAuthExchangeFailed
	}

	// 1. Check existing linked OAuth account
	var existingUserID int
	err := s.DB.QueryRow(
		`SELECT user_id FROM oauth_accounts WHERE provider = $1 AND provider_user_id = $2`,
		provider, profile.ProviderUserID,
	).Scan(&existingUserID)
	if err == nil {
		_, _ = s.DB.Exec(
			`UPDATE oauth_accounts SET provider_email = $1, updated_at = CURRENT_TIMESTAMP WHERE provider = $2 AND provider_user_id = $3`,
			profile.Email, provider, profile.ProviderUserID,
		)
		user, err := s.GetUserByID(existingUserID)
		return user, false, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}

	// 2. If email is verified and matches an existing user, seamlessly link the provider
	email := strings.TrimSpace(strings.ToLower(profile.Email))
	if email != "" && profile.EmailVerified {
		var matchedUserID int
		err = s.DB.QueryRow(`SELECT id FROM users WHERE LOWER(email) = $1`, email).Scan(&matchedUserID)
		if err == nil {
			_, err = s.DB.Exec(`
				INSERT INTO oauth_accounts (user_id, provider, provider_user_id, provider_email)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (user_id, provider) DO UPDATE
				SET provider_user_id = EXCLUDED.provider_user_id,
				    provider_email = EXCLUDED.provider_email,
				    updated_at = CURRENT_TIMESTAMP
			`, matchedUserID, provider, profile.ProviderUserID, email)
			if err != nil {
				return nil, false, err
			}
			user, err := s.GetUserByID(matchedUserID)
			return user, false, err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, false, err
		}
	}

	// 3. Create a brand new user account with a fallback email if Facebook didn't share one
	if email == "" {
		email = fmt.Sprintf("%s_%s@oauth.quibble.local", provider, profile.ProviderUserID)
	}

	baseName := sanitizeOAuthUsername(profile.DisplayName, email)
	avatar := strings.TrimSpace(profile.AvatarURL)
	if len(avatar) > 255 {
		avatar = ""
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	var newUserID int
	var insertErr error
	for attempt := 0; attempt < 6; attempt++ {
		candidate := baseName
		if attempt > 0 {
			suffix := randomHex(2)
			maxPrefix := 45
			if len(baseName) > maxPrefix {
				candidate = baseName[:maxPrefix] + "_" + suffix
			} else {
				candidate = baseName + "_" + suffix
			}
		}

		insertErr = tx.QueryRow(`
			INSERT INTO users (username, email, password_hash, avatar, xp, total_xp, level, rank, elo_rating)
			VALUES ($1, $2, '', $3, 0, 0, 1, 'Beginner', 1000)
			RETURNING id
		`, candidate, email, avatar).Scan(&newUserID)

		if insertErr == nil {
			break
		}
		var pqErr *pq.Error
		if errors.As(insertErr, &pqErr) && pqErr.Code == "23505" && strings.Contains(pqErr.Constraint, "username") {
			continue
		}
		return nil, false, insertErr
	}
	if insertErr != nil {
		return nil, false, insertErr
	}

	_, err = tx.Exec(`
		INSERT INTO oauth_accounts (user_id, provider, provider_user_id, provider_email)
		VALUES ($1, $2, $3, $4)
	`, newUserID, provider, profile.ProviderUserID, email)
	if err != nil {
		return nil, false, err
	}

	if err := tx.Commit(); err != nil {
		return nil, false, err
	}

	user, err := s.GetUserByID(newUserID)
	return user, true, err
}

// LinkOAuthAccount attaches a social provider to an already authenticated user.
func (s *AuthService) LinkOAuthAccount(userID int, profile OAuthProfile) error {
	provider := strings.ToLower(strings.TrimSpace(profile.Provider))
	if provider != "google" && provider != "facebook" {
		return ErrUnsupportedProvider
	}

	var ownerID int
	err := s.DB.QueryRow(
		`SELECT user_id FROM oauth_accounts WHERE provider = $1 AND provider_user_id = $2`,
		provider, profile.ProviderUserID,
	).Scan(&ownerID)
	if err == nil && ownerID != userID {
		return ErrOAuthAlreadyLinked
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	_, err = s.DB.Exec(`
		INSERT INTO oauth_accounts (user_id, provider, provider_user_id, provider_email)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, provider) DO UPDATE
		SET provider_user_id = EXCLUDED.provider_user_id,
		    provider_email = EXCLUDED.provider_email,
		    updated_at = CURRENT_TIMESTAMP
	`, userID, provider, profile.ProviderUserID, strings.TrimSpace(strings.ToLower(profile.Email)))
	return err
}

// UnlinkOAuthAccount removes a linked provider after ensuring the user won't be locked out.
func (s *AuthService) UnlinkOAuthAccount(userID int, provider string) error {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider != "google" && provider != "facebook" {
		return ErrUnsupportedProvider
	}

	var passwordHash string
	if err := s.DB.QueryRow(`SELECT COALESCE(password_hash, '') FROM users WHERE id = $1`, userID).Scan(&passwordHash); err != nil {
		return err
	}

	var otherProviders int
	if err := s.DB.QueryRow(
		`SELECT COUNT(*) FROM oauth_accounts WHERE user_id = $1 AND provider != $2`,
		userID, provider,
	).Scan(&otherProviders); err != nil {
		return err
	}

	if strings.TrimSpace(passwordHash) == "" && otherProviders == 0 {
		return ErrCannotUnlinkLastLogin
	}

	_, err := s.DB.Exec(`DELETE FROM oauth_accounts WHERE user_id = $1 AND provider = $2`, userID, provider)
	return err
}

// ListConnectedProviders returns the OAuth providers currently linked to a user.
func (s *AuthService) ListConnectedProviders(userID int) ([]string, error) {
	if s.DB == nil {
		return []string{}, nil
	}
	rows, err := s.DB.Query(`SELECT provider FROM oauth_accounts WHERE user_id = $1 ORDER BY provider`, userID)
	if err != nil {
		return []string{}, err
	}
	defer rows.Close()

	providers := make([]string, 0, 2)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err == nil {
			providers = append(providers, p)
		}
	}
	return providers, nil
}

// GetUserByID retrieves an authenticated user payload including OAuth connection info.
func (s *AuthService) GetUserByID(userID int) (*User, error) {
	query := `
		SELECT id, username, email, COALESCE(password_hash, ''), avatar, xp, total_xp, level, rank, elo_rating, is_admin, created_at
		FROM users WHERE id = $1
	`
	user := &User{}
	err := s.DB.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash,
		&user.Avatar, &user.XP, &user.TotalXP, &user.Level, &user.Rank, &user.EloRating, &user.IsAdmin, &user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	user.HasPassword = strings.TrimSpace(user.PasswordHash) != ""
	user.ConnectedProviders, _ = s.ListConnectedProviders(user.ID)
	user.XPToNextLevel = 100 * user.Level
	return user, nil
}

func sanitizeOAuthUsername(displayName, email string) string {
	raw := strings.TrimSpace(displayName)
	if raw == "" && strings.Contains(email, "@") {
		raw = strings.SplitN(email, "@", 2)[0]
	}
	cleaned := nonUsernameChars.ReplaceAllString(raw, "_")
	cleaned = strings.Trim(cleaned, "_.-")
	if len(cleaned) < 3 {
		cleaned = "player_" + randomHex(3)
	}
	if len(cleaned) > 40 {
		cleaned = cleaned[:40]
	}
	return cleaned
}

func randomHex(numBytes int) string {
	b := make([]byte, numBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
