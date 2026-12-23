package quiz

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidQuiz = errors.New("invalid quiz payload")
	ErrForbidden   = errors.New("forbidden")
	ErrNotFound    = errors.New("quiz not found")
)

type Question struct {
	ID          int      `json:"id"`
	Text        string   `json:"text"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"` // index of correct answer
	Points      int      `json:"points"`
	Explanation string   `json:"explanation,omitempty"`
}

// Quiz contains the full quiz including answer keys (for internal game engine and creator management only).
type Quiz struct {
	ID            int        `json:"id"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Category      string     `json:"category"`
	Difficulty    string     `json:"difficulty"`
	CreatorID     *int       `json:"creator_id,omitempty"`
	ClubID        *int       `json:"club_id,omitempty"`
	IsPublic      bool       `json:"is_public"`
	AIGenerated   bool       `json:"ai_generated"`
	SourcePrompt  string     `json:"source_prompt,omitempty"`
	QuestionCount int        `json:"question_count"`
	Questions     []Question `json:"questions"`
	CreatedAt     time.Time  `json:"created_at"`
}

// QuizSummary omits question text and answer keys so players cannot peek at questions/answers before a match.
type QuizSummary struct {
	ID            int       `json:"id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Category      string    `json:"category"`
	Difficulty    string    `json:"difficulty"`
	CreatorID     *int      `json:"creator_id,omitempty"`
	ClubID        *int      `json:"club_id,omitempty"`
	IsPublic      bool      `json:"is_public"`
	AIGenerated   bool      `json:"ai_generated"`
	QuestionCount int       `json:"question_count"`
	CreatedAt     time.Time `json:"created_at"`
}

type QuizCreate struct {
	Title       string     `json:"title" binding:"required,min=3,max=200"`
	Description string     `json:"description" binding:"max=1000"`
	Category    string     `json:"category" binding:"required,max=50"`
	Difficulty  string     `json:"difficulty" binding:"required,oneof=easy medium hard"`
	ClubID       *int       `json:"club_id,omitempty"`
	IsPublic     *bool      `json:"is_public,omitempty"`
	AIGenerated  bool       `json:"ai_generated"`
	SourcePrompt string     `json:"source_prompt"`
	Questions    []Question `json:"questions" binding:"required,min=1,max=50"`
}

type QuizUpdate struct {
	Title       string     `json:"title" binding:"required,min=3,max=200"`
	Description string     `json:"description" binding:"max=1000"`
	Category    string     `json:"category" binding:"required,max=50"`
	Difficulty  string     `json:"difficulty" binding:"required,oneof=easy medium hard"`
	ClubID       *int       `json:"club_id,omitempty"`
	IsPublic     *bool      `json:"is_public,omitempty"`
	AIGenerated  bool       `json:"ai_generated"`
	SourcePrompt string     `json:"source_prompt"`
	Questions    []Question `json:"questions" binding:"required,min=1,max=50"`
}

type QuizService struct {
	DB *sql.DB
}

// ValidateQuestions checks that every question has valid text, options, correct index, and points.
func ValidateQuestions(questions []Question) ([]Question, error) {
	if len(questions) == 0 {
		return nil, fmt.Errorf("%w: at least one question is required", ErrInvalidQuiz)
	}

	sanitized := make([]Question, len(questions))
	for i, q := range questions {
		text := strings.TrimSpace(q.Text)
		if text == "" {
			return nil, fmt.Errorf("%w: question %d text cannot be empty", ErrInvalidQuiz, i+1)
		}
		if len(q.Options) < 2 || len(q.Options) > 6 {
			return nil, fmt.Errorf("%w: question %d must have between 2 and 6 options", ErrInvalidQuiz, i+1)
		}
		cleanOpts := make([]string, len(q.Options))
		for j, opt := range q.Options {
			trimmed := strings.TrimSpace(opt)
			if trimmed == "" {
				return nil, fmt.Errorf("%w: question %d option %d cannot be empty", ErrInvalidQuiz, i+1, j+1)
			}
			cleanOpts[j] = trimmed
		}
		if q.Correct < 0 || q.Correct >= len(cleanOpts) {
			return nil, fmt.Errorf("%w: question %d correct index %d out of range", ErrInvalidQuiz, i+1, q.Correct)
		}
		points := q.Points
		if points <= 0 {
			points = 10
		}
		sanitized[i] = Question{
			ID:          i + 1,
			Text:        text,
			Options:     cleanOpts,
			Correct:     q.Correct,
			Points:      points,
			Explanation: strings.TrimSpace(q.Explanation),
		}
	}

	return sanitized, nil
}

// CreateQuiz creates a new quiz
func (s *QuizService) CreateQuiz(creatorID int, quizData QuizCreate) (*Quiz, error) {
	validatedQuestions, err := ValidateQuestions(quizData.Questions)
	if err != nil {
		return nil, err
	}

	questionsJSON, err := json.Marshal(validatedQuestions)
	if err != nil {
		return nil, err
	}

	isPublic := true
	if quizData.IsPublic != nil {
		isPublic = *quizData.IsPublic
	}

	query := `
		INSERT INTO quizzes (title, description, category, difficulty, creator_id, club_id, is_public, ai_generated, source_prompt, questions)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), $10)
		RETURNING id, created_at
	`

	cid := creatorID
	quiz := &Quiz{
		Title:         strings.TrimSpace(quizData.Title),
		Description:   strings.TrimSpace(quizData.Description),
		Category:      strings.TrimSpace(quizData.Category),
		Difficulty:    quizData.Difficulty,
		CreatorID:     &cid,
		ClubID:        quizData.ClubID,
		IsPublic:      isPublic,
		AIGenerated:   quizData.AIGenerated,
		SourcePrompt:  strings.TrimSpace(quizData.SourcePrompt),
		QuestionCount: len(validatedQuestions),
		Questions:     validatedQuestions,
	}

	err = s.DB.QueryRow(
		query,
		quiz.Title, quiz.Description, quiz.Category,
		quiz.Difficulty, creatorID, quiz.ClubID, quiz.IsPublic,
		quiz.AIGenerated, quiz.SourcePrompt, questionsJSON,
	).Scan(&quiz.ID, &quiz.CreatedAt)
	if err != nil {
		return nil, err
	}

	return quiz, nil
}

// UpdateQuiz updates an existing quiz (creator only)
func (s *QuizService) UpdateQuiz(quizID int, userID int, data QuizUpdate) (*Quiz, error) {
	existing, err := s.GetQuiz(quizID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if existing.CreatorID == nil || *existing.CreatorID != userID {
		return nil, ErrForbidden
	}

	validatedQuestions, err := ValidateQuestions(data.Questions)
	if err != nil {
		return nil, err
	}

	questionsJSON, err := json.Marshal(validatedQuestions)
	if err != nil {
		return nil, err
	}

	isPublic := existing.IsPublic
	if data.IsPublic != nil {
		isPublic = *data.IsPublic
	}

	query := `
		UPDATE quizzes
		SET title = $1, description = $2, category = $3, difficulty = $4,
		    club_id = $5, is_public = $6, questions = $7, updated_at = CURRENT_TIMESTAMP
		WHERE id = $8 AND creator_id = $9
	`
	_, err = s.DB.Exec(
		query,
		strings.TrimSpace(data.Title), strings.TrimSpace(data.Description),
		strings.TrimSpace(data.Category), data.Difficulty,
		data.ClubID, isPublic, questionsJSON, quizID, userID,
	)
	if err != nil {
		return nil, err
	}

	return s.GetQuiz(quizID)
}

// GetQuiz retrieves a full quiz by ID (including answer keys — internal / creator use only).
func (s *QuizService) GetQuiz(quizID int) (*Quiz, error) {
	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, is_public, questions, created_at
		FROM quizzes WHERE id = $1
	`

	quiz := &Quiz{}
	var questionsJSON []byte

	err := s.DB.QueryRow(query, quizID).Scan(
		&quiz.ID, &quiz.Title, &quiz.Description, &quiz.Category,
		&quiz.Difficulty, &quiz.CreatorID, &quiz.ClubID, &quiz.IsPublic, &questionsJSON, &quiz.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(questionsJSON, &quiz.Questions); err != nil {
		return nil, err
	}
	quiz.QuestionCount = len(quiz.Questions)

	return quiz, nil
}

// GetQuizSummary retrieves public quiz metadata without exposing question text or answer keys.
func (s *QuizService) GetQuizSummary(quizID int) (*QuizSummary, error) {
	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, is_public,
		       COALESCE(ai_generated, false), jsonb_array_length(questions) AS question_count, created_at
		FROM quizzes WHERE id = $1
	`

	summary := &QuizSummary{}
	err := s.DB.QueryRow(query, quizID).Scan(
		&summary.ID, &summary.Title, &summary.Description, &summary.Category,
		&summary.Difficulty, &summary.CreatorID, &summary.ClubID, &summary.IsPublic,
		&summary.AIGenerated, &summary.QuestionCount, &summary.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return summary, nil
}

// GetQuizForCreator retrieves full quiz data only if requested by the quiz creator.
func (s *QuizService) GetQuizForCreator(quizID int, userID int) (*Quiz, error) {
	q, err := s.GetQuiz(quizID)
	if err != nil {
		return nil, err
	}
	if q.CreatorID == nil || *q.CreatorID != userID {
		return nil, ErrForbidden
	}
	return q, nil
}

// GetQuizzes retrieves public quiz summaries with optional filters, search, and pagination.
func (s *QuizService) GetQuizzes(category string, difficulty string, search string, limit int, offset int) ([]QuizSummary, error) {
	searchPattern := ""
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		searchPattern = "%" + trimmed + "%"
	}

	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, is_public,
		       COALESCE(ai_generated, false), jsonb_array_length(questions) AS question_count, created_at
		FROM quizzes
		WHERE is_public = true
		  AND ($1 = '' OR category = $1)
		  AND ($2 = '' OR difficulty = $2)
		  AND ($3 = '' OR title ILIKE $3 OR COALESCE(description, '') ILIKE $3 OR category ILIKE $3)
		ORDER BY created_at DESC
		LIMIT $4 OFFSET $5
	`

	rows, err := s.DB.Query(query, category, difficulty, searchPattern, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	quizzes := []QuizSummary{}
	for rows.Next() {
		q := QuizSummary{}
		err := rows.Scan(
			&q.ID, &q.Title, &q.Description, &q.Category,
			&q.Difficulty, &q.CreatorID, &q.ClubID, &q.IsPublic, &q.AIGenerated, &q.QuestionCount, &q.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		quizzes = append(quizzes, q)
	}

	return quizzes, nil
}

// GetCategories returns distinct categories from public quizzes sorted alphabetically.
func (s *QuizService) GetCategories() ([]string, error) {
	rows, err := s.DB.Query(`
		SELECT DISTINCT category FROM quizzes
		WHERE is_public = true AND category IS NOT NULL AND category <> ''
		ORDER BY category ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []string{}
	for rows.Next() {
		var cat string
		if err := rows.Scan(&cat); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, nil
}

// GetClubQuizzes retrieves public summaries of quizzes belonging to a specific club.
func (s *QuizService) GetClubQuizzes(clubID int) ([]QuizSummary, error) {
	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, is_public,
		       COALESCE(ai_generated, false), jsonb_array_length(questions) AS question_count, created_at
		FROM quizzes
		WHERE club_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.DB.Query(query, clubID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	quizzes := []QuizSummary{}
	for rows.Next() {
		q := QuizSummary{}
		if err := rows.Scan(
			&q.ID, &q.Title, &q.Description, &q.Category,
			&q.Difficulty, &q.CreatorID, &q.ClubID, &q.IsPublic, &q.AIGenerated, &q.QuestionCount, &q.CreatedAt,
		); err != nil {
			return nil, err
		}
		quizzes = append(quizzes, q)
	}
	return quizzes, nil
}

// GetUserQuizzes retrieves full quizzes created by a specific user.
func (s *QuizService) GetUserQuizzes(userID int) ([]Quiz, error) {
	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, is_public, questions, created_at
		FROM quizzes
		WHERE creator_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	quizzes := []Quiz{}
	for rows.Next() {
		quiz := Quiz{}
		var questionsJSON []byte

		err := rows.Scan(
			&quiz.ID, &quiz.Title, &quiz.Description, &quiz.Category,
			&quiz.Difficulty, &quiz.CreatorID, &quiz.ClubID, &quiz.IsPublic, &questionsJSON, &quiz.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(questionsJSON, &quiz.Questions); err != nil {
			return nil, err
		}
		quiz.QuestionCount = len(quiz.Questions)
		quizzes = append(quizzes, quiz)
	}

	return quizzes, nil
}

// DeleteQuiz deletes a quiz (only by creator)
func (s *QuizService) DeleteQuiz(quizID int, userID int) error {
	query := `DELETE FROM quizzes WHERE id = $1 AND creator_id = $2`
	result, err := s.DB.Exec(query, quizID, userID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}
