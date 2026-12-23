package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yordanos-habtamu/quizapp/internal/config"
)

type ShareHandler struct {
	db  *sql.DB
	cfg *config.Config
}

func NewShareHandler(db *sql.DB, cfg *config.Config) *ShareHandler {
	return &ShareHandler{db: db, cfg: cfg}
}

type CreateMatchShareRequest struct {
	Platform       string `json:"platform"`
	Outcome        string `json:"outcome"`
	QuizTitle      string `json:"quiz_title"`
	Category       string `json:"category"`
	Score          int    `json:"score"`
	Accuracy       int    `json:"accuracy"`
	CorrectCount   int    `json:"correct_count"`
	TotalQuestions int    `json:"total_questions"`
	XPEarned       int    `json:"xp_earned"`
	EloDelta       int    `json:"elo_delta"`
	OpponentName   string `json:"opponent_name"`
	OpponentScore  int    `json:"opponent_score"`
	Caption        string `json:"caption"`
	ShowOpponent   *bool  `json:"show_opponent"`
	ShowElo        *bool  `json:"show_elo"`
}

type matchShareRecord struct {
	Token          string
	Username       string
	Platform       string
	Outcome        string
	QuizTitle      string
	Category       string
	Score          int
	Accuracy       int
	CorrectCount   int
	TotalQuestions int
	XPEarned       int
	EloDelta       int
	OpponentName   string
	OpponentScore  int
	Caption        string
	ShowOpponent   bool
	ShowElo        bool
}

// CreateMatchShare persists a user-approved post-match share card and returns its public Open Graph URL.
func (h *ShareHandler) CreateMatchShare(c *gin.Context) {
	userIDVal, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userID := userIDVal.(int)

	var req CreateMatchShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid share payload"})
		return
	}

	var dbMatchID sql.NullInt64
	if parsedID, err := strconv.Atoi(strings.TrimSpace(c.Param("id"))); err == nil && parsedID > 0 {
		// Verify the user actually participated in this stored match
		var count int
		if err := h.db.QueryRow(
			`SELECT COUNT(*) FROM match_players WHERE match_id = $1 AND user_id = $2`,
			parsedID, userID,
		).Scan(&count); err == nil && count > 0 {
			dbMatchID = sql.NullInt64{Int64: int64(parsedID), Valid: true}

			// Enrich quiz title / category from DB if omitted
			if strings.TrimSpace(req.QuizTitle) == "" {
				var qTitle, qCat string
				if err := h.db.QueryRow(`
					SELECT COALESCE(q.title, ''), COALESCE(q.category, '')
					FROM matches m LEFT JOIN quizzes q ON q.id = m.quiz_id
					WHERE m.id = $1
				`, parsedID).Scan(&qTitle, &qCat); err == nil {
					if qTitle != "" {
						req.QuizTitle = qTitle
					}
					if req.Category == "" {
						req.Category = qCat
					}
				}
			}
		}
	}

	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	switch platform {
	case "instagram", "facebook", "native", "general":
	default:
		platform = "general"
	}

	outcome := strings.ToLower(strings.TrimSpace(req.Outcome))
	switch outcome {
	case "win", "loss", "tie", "solo":
	default:
		outcome = "win"
	}

	quizTitle := strings.TrimSpace(req.QuizTitle)
	if quizTitle == "" {
		quizTitle = "quibble Trivia Match"
	}
	if len(quizTitle) > 180 {
		quizTitle = quizTitle[:180]
	}

	caption := strings.TrimSpace(req.Caption)
	if len(caption) > 1000 {
		caption = caption[:1000]
	}

	showOpponent := true
	if req.ShowOpponent != nil {
		showOpponent = *req.ShowOpponent
	}
	showElo := true
	if req.ShowElo != nil {
		showElo = *req.ShowElo
	}

	tokenBytes := make([]byte, 8)
	_, _ = rand.Read(tokenBytes)
	token := hex.EncodeToString(tokenBytes)

	_, err := h.db.Exec(`
		INSERT INTO match_shares (
			token, match_id, user_id, platform, outcome, quiz_title, category,
			score, accuracy, correct_count, total_questions, xp_earned, elo_delta,
			opponent_name, opponent_score, caption, show_opponent, show_elo
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`,
		token, dbMatchID, userID, platform, outcome, quizTitle, strings.TrimSpace(req.Category),
		req.Score, req.Accuracy, req.CorrectCount, req.TotalQuestions, req.XPEarned, req.EloDelta,
		strings.TrimSpace(req.OpponentName), req.OpponentScore, caption, showOpponent, showElo,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create share link"})
		return
	}

	origin := h.publicOrigin(c)
	shareURL := fmt.Sprintf("%s/api/v1/share/%s", origin, token)
	cardURL := fmt.Sprintf("%s/api/v1/share/%s/card.svg", origin, token)

	c.JSON(http.StatusCreated, gin.H{
		"token":          token,
		"share_url":      shareURL,
		"card_image_url": cardURL,
	})
}

func (h *ShareHandler) loadShare(token string) (*matchShareRecord, error) {
	rec := &matchShareRecord{}
	err := h.db.QueryRow(`
		SELECT ms.token, COALESCE(u.username, 'Player'), ms.platform, ms.outcome, ms.quiz_title,
		       COALESCE(ms.category, ''), ms.score, ms.accuracy, ms.correct_count, ms.total_questions,
		       ms.xp_earned, ms.elo_delta, COALESCE(ms.opponent_name, ''), ms.opponent_score,
		       COALESCE(ms.caption, ''), ms.show_opponent, ms.show_elo
		FROM match_shares ms
		LEFT JOIN users u ON u.id = ms.user_id
		WHERE ms.token = $1
	`, token).Scan(
		&rec.Token, &rec.Username, &rec.Platform, &rec.Outcome, &rec.QuizTitle,
		&rec.Category, &rec.Score, &rec.Accuracy, &rec.CorrectCount, &rec.TotalQuestions,
		&rec.XPEarned, &rec.EloDelta, &rec.OpponentName, &rec.OpponentScore,
		&rec.Caption, &rec.ShowOpponent, &rec.ShowElo,
	)
	if err != nil {
		return nil, err
	}
	return rec, nil
}

// RenderSharePage serves a public Open Graph HTML page for Facebook/social link previews and visitors.
func (h *ShareHandler) RenderSharePage(c *gin.Context) {
	token := strings.TrimSpace(c.Param("token"))
	rec, err := h.loadShare(token)
	if err != nil {
		c.Data(http.StatusNotFound, "text/html; charset=utf-8", []byte("<!doctype html><html><body><h1>Share link not found</h1></body></html>"))
		return
	}

	origin := h.publicOrigin(c)
	shareURL := fmt.Sprintf("%s/api/v1/share/%s", origin, rec.Token)
	cardURL := fmt.Sprintf("%s/api/v1/share/%s/card.svg", origin, rec.Token)
	appURL := h.cfg.FrontendURL
	if appURL == "" {
		appURL = origin
	}

	headline := shareHeadline(rec)
	description := rec.Caption
	if description == "" {
		description = fmt.Sprintf("%s scored %d pts (%d%% accuracy) on %s in quibble!", rec.Username, rec.Score, rec.Accuracy, rec.QuizTitle)
	}

	pageHTML := fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>%s — quibble</title>
  <meta property="og:type" content="website" />
  <meta property="og:site_name" content="quibble" />
  <meta property="og:title" content="%s" />
  <meta property="og:description" content="%s" />
  <meta property="og:url" content="%s" />
  <meta property="og:image" content="%s" />
  <meta property="og:image:width" content="1200" />
  <meta property="og:image:height" content="630" />
  <meta name="twitter:card" content="summary_large_image" />
  <meta name="twitter:title" content="%s" />
  <meta name="twitter:description" content="%s" />
  <meta name="twitter:image" content="%s" />
  <style>
    body { margin: 0; font-family: system-ui, -apple-system, sans-serif; background: #F5F2FF; color: #1E1240; display: flex; min-height: 100vh; align-items: center; justify-content: center; padding: 24px; }
    .card { max-width: 640px; width: 100%%; background: #fff; border-radius: 28px; padding: 24px; border: 2px solid #E2D9FA; box-shadow: 0 12px 32px rgba(59, 30, 143, 0.12); text-align: center; }
    .preview { width: 100%%; border-radius: 20px; display: block; margin-bottom: 18px; }
    .caption { font-size: 16px; line-height: 1.5; color: #4A3E6D; margin: 0 0 20px; white-space: pre-wrap; }
    .cta { display: inline-block; background: #FF4F8B; color: #1E1240; font-weight: 800; text-decoration: none; padding: 14px 28px; border-radius: 16px; box-shadow: 0 4px 0 #C92B63; }
  </style>
</head>
<body>
  <main class="card">
    <img class="preview" src="%s" alt="quibble match result card" />
    <p class="caption">%s</p>
    <a class="cta" href="%s">Play on quibble</a>
  </main>
</body>
</html>`,
		html.EscapeString(headline),
		html.EscapeString(headline),
		html.EscapeString(description),
		html.EscapeString(shareURL),
		html.EscapeString(cardURL),
		html.EscapeString(headline),
		html.EscapeString(description),
		html.EscapeString(cardURL),
		html.EscapeString(cardURL),
		html.EscapeString(description),
		html.EscapeString(appURL),
	)

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(pageHTML))
}

// RenderShareCardSVG generates a branded 1200x630 SVG Open Graph preview card for social crawlers.
func (h *ShareHandler) RenderShareCardSVG(c *gin.Context) {
	token := strings.TrimSpace(c.Param("token"))
	rec, err := h.loadShare(token)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}

	badgeBg := "#FFD43B"
	badgeText := "VICTORY"
	switch rec.Outcome {
	case "loss":
		badgeBg = "#FF4F8B"
		badgeText = "COMEBACK FUEL"
	case "tie":
		badgeBg = "#4CC3FF"
		badgeText = "DEAD HEAT"
	case "solo":
		badgeBg = "#2ED6A1"
		badgeText = "PRACTICE RUN"
	}

	subline := fmt.Sprintf("Played by %s", rec.Username)
	if rec.ShowOpponent && rec.OpponentName != "" && rec.Outcome != "solo" {
		subline = fmt.Sprintf("%s vs %s (%d - %d)", rec.Username, rec.OpponentName, rec.Score, rec.OpponentScore)
	}

	eloBadge := ""
	if rec.ShowElo && rec.EloDelta != 0 {
		sign := ""
		if rec.EloDelta > 0 {
			sign = "+"
		}
		eloBadge = fmt.Sprintf(`<rect x="850" y="390" width="250" height="120" rx="24" fill="#4CC3FF"/>
  <text x="975" y="432" text-anchor="middle" fill="#1E1240" font-size="20" font-weight="800" font-family="sans-serif">ELO CHANGE</text>
  <text x="975" y="485" text-anchor="middle" fill="#1E1240" font-size="44" font-weight="900" font-family="sans-serif">%s%d</text>`, sign, rec.EloDelta)
	} else {
		eloBadge = fmt.Sprintf(`<rect x="850" y="390" width="250" height="120" rx="24" fill="#2ED6A1"/>
  <text x="975" y="432" text-anchor="middle" fill="#1E1240" font-size="20" font-weight="800" font-family="sans-serif">XP EARNED</text>
  <text x="975" y="485" text-anchor="middle" fill="#1E1240" font-size="42" font-weight="900" font-family="sans-serif">+%d XP</text>`, rec.XPEarned)
	}

	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630" viewBox="0 0 1200 630">
  <rect width="1200" height="630" fill="#3B1E8F"/>
  <circle cx="1080" cy="110" r="140" fill="#4E2BB2" opacity="0.55"/>
  <circle cx="110" cy="560" r="170" fill="#261162" opacity="0.6"/>
  <rect x="64" y="54" width="1072" height="522" rx="36" fill="#2D1574" stroke="#5D3CC4" stroke-width="3"/>

  <!-- Brand -->
  <text x="108" y="132" fill="#FFD43B" font-size="48" font-weight="900" font-family="sans-serif">quibble</text>
  <text x="310" y="128" fill="#E8E1FF" font-size="22" font-weight="600" font-family="sans-serif">Friendly debates, settled fast.</text>

  <!-- Outcome Pill -->
  <rect x="860" y="90" width="236" height="52" rx="26" fill="%s"/>
  <text x="978" y="124" text-anchor="middle" fill="#1E1240" font-size="22" font-weight="900" font-family="sans-serif">%s</text>

  <!-- Quiz Title -->
  <text x="108" y="232" fill="#FFFFFF" font-size="48" font-weight="900" font-family="sans-serif">%s</text>
  <text x="108" y="286" fill="#C9BFF2" font-size="28" font-weight="700" font-family="sans-serif">%s</text>

  <!-- Stat Tiles -->
  <rect x="108" y="390" width="330" height="120" rx="24" fill="#FFD43B"/>
  <text x="273" y="432" text-anchor="middle" fill="#1E1240" font-size="20" font-weight="800" font-family="sans-serif">FINAL SCORE</text>
  <text x="273" y="486" text-anchor="middle" fill="#1E1240" font-size="46" font-weight="900" font-family="sans-serif">%d</text>

  <rect x="470" y="390" width="348" height="120" rx="24" fill="#FFFFFF"/>
  <text x="644" y="432" text-anchor="middle" fill="#5D517E" font-size="20" font-weight="800" font-family="sans-serif">ACCURACY</text>
  <text x="644" y="486" text-anchor="middle" fill="#3B1E8F" font-size="46" font-weight="900" font-family="sans-serif">%d%% (%d/%d)</text>

  %s
</svg>`,
		badgeBg,
		badgeText,
		html.EscapeString(truncateForSVG(rec.QuizTitle, 38)),
		html.EscapeString(truncateForSVG(subline, 56)),
		rec.Score,
		rec.Accuracy,
		rec.CorrectCount,
		rec.TotalQuestions,
		eloBadge,
	)

	c.Header("Cache-Control", "public, max-age=3600")
	c.Data(http.StatusOK, "image/svg+xml; charset=utf-8", []byte(svg))
}

func (h *ShareHandler) publicOrigin(c *gin.Context) string {
	if origin := strings.TrimRight(strings.TrimSpace(c.GetHeader("Origin")), "/"); origin != "" && IsOriginAllowed(origin, h.cfg.CORSOrigins) {
		return origin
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
	if host != "" {
		return fmt.Sprintf("%s://%s", scheme, host)
	}
	return strings.TrimRight(h.cfg.FrontendURL, "/")
}

func shareHeadline(rec *matchShareRecord) string {
	switch rec.Outcome {
	case "win":
		return fmt.Sprintf("%s won on %s (%d pts)!", rec.Username, rec.QuizTitle, rec.Score)
	case "loss":
		return fmt.Sprintf("%s took on %s — comeback loading!", rec.Username, rec.QuizTitle)
	case "tie":
		return fmt.Sprintf("%s tied on %s (%d pts)!", rec.Username, rec.QuizTitle, rec.Score)
	default:
		return fmt.Sprintf("%s scored %d pts on %s!", rec.Username, rec.Score, rec.QuizTitle)
	}
}

func truncateForSVG(s string, max int) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= max {
		return string(runes)
	}
	return string(runes[:max-1]) + "…"
}
