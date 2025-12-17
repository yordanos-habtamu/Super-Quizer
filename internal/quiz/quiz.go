package quiz

import (
	"database/sql"
	"encoding/json"
	"time"
)

type Question struct {
	ID      int      `json:"id"`
	Text    string   `json:"text"`
	Options []string `json:"options"`
	Correct int      `json:"correct"` // index of correct answer
	Points  int      `json:"points"`
}

type Quiz struct {
	ID          int        `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Category    string     `json:"category"`
	Difficulty  string     `json:"difficulty"`
	CreatorID   int        `json:"creator_id"`
	ClubID      *int       `json:"club_id,omitempty"`
	Questions   []Question `json:"questions"`
	CreatedAt   time.Time  `json:"created_at"`
}

type QuizCreate struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Category    string     `json:"category" binding:"required"`
	Difficulty  string     `json:"difficulty" binding:"required"`
	ClubID      *int       `json:"club_id,omitempty"`
	Questions   []Question `json:"questions" binding:"required,min=1"`
}

type QuizService struct {
	DB *sql.DB
}

// CreateQuiz creates a new quiz
func (s *QuizService) CreateQuiz(creatorID int, quizData QuizCreate) (*Quiz, error) {
	// Convert questions to JSONB
	questionsJSON, err := json.Marshal(quizData.Questions)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO quizzes (title, description, category, difficulty, creator_id, club_id, questions)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	quiz := &Quiz{
		Title:       quizData.Title,
		Description: quizData.Description,
		Category:    quizData.Category,
		Difficulty:  quizData.Difficulty,
		CreatorID:   creatorID,
		ClubID:      quizData.ClubID,
		Questions:   quizData.Questions,
	}

	err = s.DB.QueryRow(
		query,
		quiz.Title, quiz.Description, quiz.Category,
		quiz.Difficulty, quiz.CreatorID, quiz.ClubID, questionsJSON,
	).Scan(&quiz.ID, &quiz.CreatedAt)

	if err != nil {
		return nil, err
	}

	return quiz, nil
}

// GetQuiz retrieves a quiz by ID
func (s *QuizService) GetQuiz(quizID int) (*Quiz, error) {
	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, questions, created_at
		FROM quizzes WHERE id = $1
	`

	quiz := &Quiz{}
	var questionsJSON []byte

	err := s.DB.QueryRow(query, quizID).Scan(
		&quiz.ID, &quiz.Title, &quiz.Description, &quiz.Category,
		&quiz.Difficulty, &quiz.CreatorID, &quiz.ClubID, &questionsJSON, &quiz.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Parse JSONB questions
	err = json.Unmarshal(questionsJSON, &quiz.Questions)
	if err != nil {
		return nil, err
	}

	return quiz, nil
}

// GetQuizzes retrieves quizzes with optional filters
func (s *QuizService) GetQuizzes(category string, difficulty string, limit int) ([]Quiz, error) {
	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, questions, created_at
		FROM quizzes
		WHERE ($1 = '' OR category = $1) AND ($2 = '' OR difficulty = $2)
		ORDER BY created_at DESC
		LIMIT $3
	`

	rows, err := s.DB.Query(query, category, difficulty, limit)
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
			&quiz.Difficulty, &quiz.CreatorID, &quiz.ClubID, &questionsJSON, &quiz.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Parse JSONB questions
		err = json.Unmarshal(questionsJSON, &quiz.Questions)
		if err != nil {
			return nil, err
		}

		quizzes = append(quizzes, quiz)
	}

	return quizzes, nil
}

// GetUserQuizzes retrieves quizzes created by a specific user
func (s *QuizService) GetUserQuizzes(userID int) ([]Quiz, error) {
	query := `
		SELECT id, title, description, category, difficulty, creator_id, club_id, questions, created_at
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
			&quiz.Difficulty, &quiz.CreatorID, &quiz.ClubID, &questionsJSON, &quiz.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(questionsJSON, &quiz.Questions)
		if err != nil {
			return nil, err
		}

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
