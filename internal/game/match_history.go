package game

import (
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/yordanos-habtamu/quizapp/internal/quiz"
)

var (
	ErrMatchNotFound    = errors.New("match not found")
	ErrMatchNotFinished = errors.New("match review is only available for completed matches")
	ErrNotParticipant   = errors.New("you did not participate in this match")
)

// AnswerRecord stores detailed per-question telemetry in match_players.answers JSONB.
type AnswerRecord struct {
	QuestionIndex int  `json:"question_index"`
	Selected      int  `json:"selected"`
	Correct       bool `json:"correct"`
	TimeMs        int  `json:"time_ms"`
	Points        int  `json:"points"`
}

type MatchHistoryItem struct {
	MatchID     int        `json:"match_id"`
	QuizID      int        `json:"quiz_id"`
	QuizTitle   string     `json:"quiz_title"`
	Category    string     `json:"category"`
	Difficulty  string     `json:"difficulty"`
	MatchType   string     `json:"match_type"`
	Score       int        `json:"score"`
	EloDelta    int        `json:"elo_delta"`
	Outcome     string     `json:"outcome"` // win, loss, tie, practice
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type MatchPlayerSummary struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
	Score    int    `json:"score"`
	EloDelta int    `json:"elo_delta"`
	IsWinner bool   `json:"is_winner"`
}

type MatchQuestionReview struct {
	QuestionIndex int      `json:"question_index"`
	Text          string   `json:"text"`
	Options       []string `json:"options"`
	CorrectIndex  int      `json:"correct_index"`
	Explanation   string   `json:"explanation,omitempty"`
	SelectedIndex *int     `json:"selected_index,omitempty"`
	IsCorrect     bool     `json:"is_correct"`
	TimeMs        int      `json:"time_ms"`
	Points        int      `json:"points"`
}

type MatchDetail struct {
	MatchID     int                   `json:"match_id"`
	QuizID      int                   `json:"quiz_id"`
	QuizTitle   string                `json:"quiz_title"`
	Category    string                `json:"category"`
	Difficulty  string                `json:"difficulty"`
	MatchType   string                `json:"match_type"`
	WinnerID    *int                  `json:"winner_id,omitempty"`
	CompletedAt *time.Time            `json:"completed_at,omitempty"`
	Players     []MatchPlayerSummary  `json:"players"`
	Questions   []MatchQuestionReview `json:"questions"`
}

type CategoryAnalytics struct {
	Category      string  `json:"category"`
	MatchesPlayed int     `json:"matches_played"`
	Wins          int     `json:"wins"`
	WinRate       float64 `json:"win_rate"`
	AvgScore      float64 `json:"avg_score"`
	Accuracy      int     `json:"accuracy"`
	AvgResponseMs int     `json:"avg_response_ms"`
}

type UserAnalytics struct {
	TotalMatches    int                 `json:"total_matches"`
	OverallAccuracy int                 `json:"overall_accuracy"`
	AvgResponseMs   int                 `json:"avg_response_ms"`
	EloRating       int                 `json:"elo_rating"`
	EloTier         string              `json:"elo_tier"`
	Categories      []CategoryAnalytics `json:"categories"`
}

// GetUserMatchHistory retrieves paginated completed matches for userID.
func (s *GameRoomService) GetUserMatchHistory(userID, limit, offset int) ([]MatchHistoryItem, error) {
	query := `
		SELECT
			m.id, m.quiz_id, COALESCE(q.title, 'Trivia Quiz'), COALESCE(q.category, 'General'),
			COALESCE(q.difficulty, 'medium'), m.match_type, mp.score, mp.elo_delta,
			m.winner_id, m.completed_at
		FROM match_players mp
		JOIN matches m ON mp.match_id = m.id
		LEFT JOIN quizzes q ON m.quiz_id = q.id
		WHERE mp.user_id = $1 AND m.status = 'completed'
		ORDER BY m.completed_at DESC NULLS LAST, m.id DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := s.DB.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []MatchHistoryItem{}
	for rows.Next() {
		var item MatchHistoryItem
		var winnerID sql.NullInt64
		var completedAt sql.NullTime
		if err := rows.Scan(
			&item.MatchID, &item.QuizID, &item.QuizTitle, &item.Category,
			&item.Difficulty, &item.MatchType, &item.Score, &item.EloDelta,
			&winnerID, &completedAt,
		); err != nil {
			return nil, err
		}
		if completedAt.Valid {
			t := completedAt.Time
			item.CompletedAt = &t
		}
		switch {
		case item.MatchType == "solo":
			item.Outcome = "practice"
		case !winnerID.Valid:
			item.Outcome = "tie"
		case int(winnerID.Int64) == userID:
			item.Outcome = "win"
		default:
			item.Outcome = "loss"
		}
		items = append(items, item)
	}
	return items, nil
}

// GetMatchDetail returns full question-by-question review for a completed match (participants only).
func (s *GameRoomService) GetMatchDetail(matchID int, viewerID int) (*MatchDetail, error) {
	var status string
	var winnerID sql.NullInt64
	var completedAt sql.NullTime
	var questionsJSON []byte

	detail := &MatchDetail{MatchID: matchID}
	err := s.DB.QueryRow(`
		SELECT m.quiz_id, COALESCE(q.title, 'Trivia Quiz'), COALESCE(q.category, 'General'),
		       COALESCE(q.difficulty, 'medium'), m.match_type, m.status, m.winner_id, m.completed_at,
		       COALESCE(q.questions, '[]'::jsonb)
		FROM matches m
		LEFT JOIN quizzes q ON m.quiz_id = q.id
		WHERE m.id = $1
	`, matchID).Scan(
		&detail.QuizID, &detail.QuizTitle, &detail.Category,
		&detail.Difficulty, &detail.MatchType, &status, &winnerID, &completedAt,
		&questionsJSON,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrMatchNotFound
		}
		return nil, err
	}
	if status != "completed" {
		return nil, ErrMatchNotFinished
	}
	if winnerID.Valid {
		w := int(winnerID.Int64)
		detail.WinnerID = &w
	}
	if completedAt.Valid {
		t := completedAt.Time
		detail.CompletedAt = &t
	}

	rows, err := s.DB.Query(`
		SELECT mp.user_id, u.username, u.avatar, mp.score, mp.elo_delta, COALESCE(mp.answers, '[]'::jsonb)
		FROM match_players mp
		JOIN users u ON mp.user_id = u.id
		WHERE mp.match_id = $1
		ORDER BY mp.score DESC, mp.user_id ASC
	`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	isParticipant := false
	var viewerAnswersJSON []byte
	for rows.Next() {
		var p MatchPlayerSummary
		var ansJSON []byte
		if err := rows.Scan(&p.UserID, &p.Username, &p.Avatar, &p.Score, &p.EloDelta, &ansJSON); err != nil {
			return nil, err
		}
		p.IsWinner = detail.WinnerID != nil && p.UserID == *detail.WinnerID
		detail.Players = append(detail.Players, p)
		if p.UserID == viewerID {
			isParticipant = true
			viewerAnswersJSON = ansJSON
		}
	}

	if !isParticipant {
		return nil, ErrNotParticipant
	}

	var questions []quiz.Question
	_ = json.Unmarshal(questionsJSON, &questions)

	recordsByIndex := parseAnswerRecords(viewerAnswersJSON, questions)

	detail.Questions = make([]MatchQuestionReview, 0, len(questions))
	for i, q := range questions {
		review := MatchQuestionReview{
			QuestionIndex: i,
			Text:          q.Text,
			Options:       q.Options,
			CorrectIndex:  q.Correct,
			Explanation:   q.Explanation,
		}
		if rec, ok := recordsByIndex[i]; ok {
			sel := rec.Selected
			review.SelectedIndex = &sel
			review.IsCorrect = rec.Correct
			review.TimeMs = rec.TimeMs
			review.Points = rec.Points
		}
		detail.Questions = append(detail.Questions, review)
	}

	return detail, nil
}

// parseAnswerRecords supports both the rich []AnswerRecord format and older map[int]int snapshots.
func parseAnswerRecords(raw []byte, questions []quiz.Question) map[int]AnswerRecord {
	out := make(map[int]AnswerRecord)
	if len(raw) == 0 {
		return out
	}

	var list []AnswerRecord
	if err := json.Unmarshal(raw, &list); err == nil && len(list) > 0 {
		for _, rec := range list {
			out[rec.QuestionIndex] = rec
		}
		return out
	}

	var legacyMap map[int]int
	if err := json.Unmarshal(raw, &legacyMap); err == nil {
		for qIdx, sel := range legacyMap {
			correct := qIdx >= 0 && qIdx < len(questions) && questions[qIdx].Correct == sel
			out[qIdx] = AnswerRecord{
				QuestionIndex: qIdx,
				Selected:      sel,
				Correct:       correct,
			}
		}
	}
	return out
}

// GetUserAnalytics computes category mastery, overall accuracy, and average response time.
func (s *GameRoomService) GetUserAnalytics(userID int) (*UserAnalytics, error) {
	analytics := &UserAnalytics{
		EloRating:  DefaultEloRating,
		EloTier:    EloTier(DefaultEloRating),
		Categories: []CategoryAnalytics{},
	}

	var elo int
	if err := s.DB.QueryRow(`SELECT elo_rating FROM users WHERE id = $1`, userID).Scan(&elo); err == nil {
		analytics.EloRating = elo
		analytics.EloTier = EloTier(elo)
	}

	rows, err := s.DB.Query(`
		SELECT COALESCE(q.category, 'General'), mp.score,
		       (m.winner_id = $1) AS won,
		       COALESCE(mp.answers, '[]'::jsonb),
		       COALESCE(q.questions, '[]'::jsonb)
		FROM match_players mp
		JOIN matches m ON mp.match_id = m.id
		LEFT JOIN quizzes q ON m.quiz_id = q.id
		WHERE mp.user_id = $1 AND m.status = 'completed'
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type catAgg struct {
		matches      int
		wins         int
		totalScore   int
		totalAns     int
		correctAns   int
		totalTimeMs  int
		timedSamples int
	}
	byCat := make(map[string]*catAgg)
	var globalAns, globalCorrect, globalTimeMs, globalTimed int

	for rows.Next() {
		var cat string
		var score int
		var won sql.NullBool
		var ansJSON, qJSON []byte
		if err := rows.Scan(&cat, &score, &won, &ansJSON, &qJSON); err != nil {
			return nil, err
		}

		analytics.TotalMatches++
		agg := byCat[cat]
		if agg == nil {
			agg = &catAgg{}
			byCat[cat] = agg
		}
		agg.matches++
		agg.totalScore += score
		if won.Valid && won.Bool {
			agg.wins++
		}

		var qs []quiz.Question
		_ = json.Unmarshal(qJSON, &qs)
		recs := parseAnswerRecords(ansJSON, qs)
		for _, rec := range recs {
			agg.totalAns++
			globalAns++
			if rec.Correct {
				agg.correctAns++
				globalCorrect++
			}
			if rec.TimeMs > 0 {
				agg.totalTimeMs += rec.TimeMs
				agg.timedSamples++
				globalTimeMs += rec.TimeMs
				globalTimed++
			}
		}
	}

	if globalAns > 0 {
		analytics.OverallAccuracy = int(math.Round(float64(globalCorrect) / float64(globalAns) * 100))
	}
	if globalTimed > 0 {
		analytics.AvgResponseMs = globalTimeMs / globalTimed
	}

	for cat, agg := range byCat {
		item := CategoryAnalytics{
			Category:      cat,
			MatchesPlayed: agg.matches,
			Wins:          agg.wins,
			WinRate:       math.Round(float64(agg.wins)/float64(agg.matches)*1000) / 10,
			AvgScore:      math.Round(float64(agg.totalScore)/float64(agg.matches)*10) / 10,
		}
		if agg.totalAns > 0 {
			item.Accuracy = int(math.Round(float64(agg.correctAns) / float64(agg.totalAns) * 100))
		}
		if agg.timedSamples > 0 {
			item.AvgResponseMs = agg.totalTimeMs / agg.timedSamples
		}
		analytics.Categories = append(analytics.Categories, item)
	}

	return analytics, nil
}
