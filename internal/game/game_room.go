package game

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

// RoomPlayer represents a player in a game room
type RoomPlayer struct {
	UserID      int       `json:"user_id"`
	Score       int       `json:"score"`
	Answers     []int     `json:"answers"`      // indices of answered questions
	AnswerTimes []float64 `json:"answer_times"` // time taken for each answer
	Streak      int       `json:"streak"`
}

// RoomState represents the current state of a game room
type RoomState struct {
	MatchID         string          `json:"match_id"`
	QuizID          int             `json:"quiz_id"`
	Players         []RoomPlayer    `json:"players"`
	CurrentQuestion int             `json:"current_question"`
	TotalQuestions  int             `json:"total_questions"`
	QuestionStart   time.Time       `json:"question_started_at"`
	TimeLimit       int             `json:"time_limit"` // seconds per question
	Status          string          `json:"status"`     // starting, in_progress, completed
	Questions       []quiz.Question `json:"questions"`
}

// GameRoomService manages game rooms
type GameRoomService struct {
	DB                  *sql.DB
	Redis               *redis.Client
	Hub                 *Hub
	QuizService         *quiz.QuizService
	GamificationService *GamificationService
	UserService         *users.UserService
	LeaderboardService  *LeaderboardService
}

// StartMatch initializes and starts a match
func (s *GameRoomService) StartMatch(matchID string) error {
	ctx := context.Background()
	matchKey := fmt.Sprintf("match:%s", matchID)

	// Get match state from Redis
	stateJSON, err := s.Redis.Get(ctx, matchKey).Result()
	if err != nil {
		return err
	}

	var state RoomState
	if err := json.Unmarshal([]byte(stateJSON), &state); err != nil {
		return err
	}

	// Load quiz questions
	quizData, err := s.QuizService.GetQuiz(state.QuizID)
	if err != nil {
		return err
	}

	state.Questions = quizData.Questions
	state.TotalQuestions = len(quizData.Questions)
	state.Status = "in_progress"
	state.TimeLimit = 15 // 15 seconds per question

	// Save updated state
	if err := s.saveRoomState(matchID, &state); err != nil {
		return err
	}

	// Start the first question
	go s.BroadcastQuestion(matchID, 0)

	return nil
}

// BroadcastQuestion sends the current question to all players
func (s *GameRoomService) BroadcastQuestion(matchID string, questionNum int) {
	state, err := s.getRoomState(matchID)
	if err != nil {
		log.Printf("Failed to get room state: %v", err)
		return
	}

	if questionNum >= len(state.Questions) {
		// No more questions, end the match
		go s.EndMatch(matchID)
		return
	}

	question := state.Questions[questionNum]
	state.CurrentQuestion = questionNum
	state.QuestionStart = time.Now()

	// Save state
	s.saveRoomState(matchID, state)

	// Broadcast question to all players (without correct answer)
	questionData := map[string]interface{}{
		"question_num":    questionNum + 1,
		"total_questions": state.TotalQuestions,
		"question": map[string]interface{}{
			"text":    question.Text,
			"options": question.Options,
			"points":  question.Points,
		},
		"time_limit": state.TimeLimit,
	}

	messageJSON, _ := json.Marshal(map[string]interface{}{
		"type": MsgTypeQuestion,
		"data": questionData,
	})

	s.Hub.SendToRoom(matchID, messageJSON)

	// Start timer
	go s.StartQuestionTimer(matchID, state.TimeLimit)
}

// StartQuestionTimer manages the countdown and broadcasts time updates
func (s *GameRoomService) StartQuestionTimer(matchID string, duration int) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	remaining := duration

	for range ticker.C {
		remaining--

		// Broadcast time update
		timeUpdate := map[string]interface{}{
			"time_remaining": remaining,
		}
		messageJSON, _ := json.Marshal(map[string]interface{}{
			"type": MsgTypeTimerUpdate,
			"data": timeUpdate,
		})
		s.Hub.SendToRoom(matchID, messageJSON)

		if remaining <= 0 {
			// Time's up, move to next question
			go s.HandleTimeout(matchID)
			break
		}
	}
}

// HandleTimeout processes when time runs out
func (s *GameRoomService) HandleTimeout(matchID string) {
	state, err := s.getRoomState(matchID)
	if err != nil {
		return
	}

	// Move to next question
	time.Sleep(2 * time.Second) // Brief pause
	nextQuestion := state.CurrentQuestion + 1

	if nextQuestion < state.TotalQuestions {
		s.BroadcastQuestion(matchID, nextQuestion)
	} else {
		s.EndMatch(matchID)
	}
}

// ReceiveAnswer processes a player's answer
func (s *GameRoomService) ReceiveAnswer(matchID string, userID int, answerIndex int) {
	state, err := s.getRoomState(matchID)
	if err != nil {
		log.Printf("Failed to get room state: %v", err)
		return
	}

	// Check if answer is for current question
	currentQ := state.CurrentQuestion
	if currentQ >= len(state.Questions) {
		return
	}

	question := state.Questions[currentQ]
	isCorrect := answerIndex == question.Correct

	// Calculate time taken
	timeTaken := time.Since(state.QuestionStart).Seconds()
	timeRemaining := float64(state.TimeLimit) - timeTaken
	if timeRemaining < 0 {
		timeRemaining = 0
	}

	// Find player and update score
	var playerIndex int
	var player *RoomPlayer
	for i := range state.Players {
		if state.Players[i].UserID == userID {
			playerIndex = i
			player = &state.Players[i]
			break
		}
	}

	if player == nil {
		return
	}

	// Calculate points
	points := 0
	if isCorrect {
		basePoints := question.Points
		timeBonus := int(timeRemaining)
		points = basePoints + timeBonus

		player.Streak++
		// Streak bonus: +50% for 3+ streak
		if player.Streak >= 3 {
			points = int(float64(points) * 1.5)
		}
	} else {
		player.Streak = 0
	}

	player.Score += points
	player.Answers = append(player.Answers, currentQ)
	player.AnswerTimes = append(player.AnswerTimes, timeTaken)

	state.Players[playerIndex] = *player

	// Save state
	s.saveRoomState(matchID, state)

	// Send result to answering player
	if client, ok := s.Hub.GetClient(userID); ok {
		client.SendMessage(MsgTypeAnswerResult, map[string]interface{}{
			"correct":        isCorrect,
			"correct_answer": question.Correct,
			"points_earned":  points,
			"your_score":     player.Score,
			"streak":         player.Streak,
		})
	}

	// Broadcast scores to ALL players in the room (for real-time opponent score)
	scoreUpdate := map[string]interface{}{
		"scores": map[string]int{
			fmt.Sprintf("%d", state.Players[0].UserID): state.Players[0].Score,
			fmt.Sprintf("%d", state.Players[1].UserID): state.Players[1].Score,
		},
	}
	scoreJSON, _ := json.Marshal(map[string]interface{}{
		"type": "score_update",
		"data": scoreUpdate,
	})
	s.Hub.SendToRoom(matchID, scoreJSON)

	// Check if both players answered
	if len(state.Players[0].Answers) > currentQ && len(state.Players[1].Answers) > currentQ {
		// Both answered, move to next question
		time.Sleep(2 * time.Second)
		nextQuestion := currentQ + 1
		if nextQuestion < state.TotalQuestions {
			go s.BroadcastQuestion(matchID, nextQuestion)
		} else {
			go s.EndMatch(matchID)
		}
	}
}

// EndMatch completes the match and awards XP
func (s *GameRoomService) EndMatch(matchID string) {
	state, err := s.getRoomState(matchID)
	if err != nil {
		return
	}

	if state.Status == "completed" {
		return // Already ended
	}

	state.Status = "completed"
	s.saveRoomState(matchID, state)

	// Determine winner
	var winnerID int
	if state.Players[0].Score > state.Players[1].Score {
		winnerID = state.Players[0].UserID
	} else if state.Players[1].Score > state.Players[0].Score {
		winnerID = state.Players[1].UserID
	}

	// Calculate and award XP for both players
	for _, player := range state.Players {
		won := player.UserID == winnerID
		correctAnswers := len(player.Answers)
		totalTime := 0.0
		for _, t := range player.AnswerTimes {
			totalTime += t
		}

		xp := s.GamificationService.CalculateXP(
			correctAnswers,
			state.TotalQuestions,
			int(totalTime),
			won,
			player.Streak,
		)

		// Update streak in DB
		s.GamificationService.UpdateStreak(player.UserID, won)

		// Award XP and update level/rank
		if s.UserService != nil {
			err := s.UserService.AddXP(player.UserID, xp)
			if err != nil {
				log.Printf("Failed to award %d XP to user %d: %v", xp, player.UserID, err)
			} else {
				log.Printf("User %d earned %d XP (won: %v)", player.UserID, xp, won)
			}
		} else {
			log.Printf("User %d earned %d XP (won: %v) - UserService not available", player.UserID, xp, won)
		}
	}

	// Broadcast match complete
	matchComplete := map[string]interface{}{
		"winner_id": winnerID,
		"final_scores": map[string]int{
			fmt.Sprintf("%d", state.Players[0].UserID): state.Players[0].Score,
			fmt.Sprintf("%d", state.Players[1].UserID): state.Players[1].Score,
		},
	}

	messageJSON, _ := json.Marshal(map[string]interface{}{
		"type": MsgTypeMatchComplete,
		"data": matchComplete,
	})

	s.Hub.SendToRoom(matchID, messageJSON)

	// Save match to database
	s.saveMatchToDB(matchID, state, winnerID)

	log.Printf("Match %s completed. Winner: %d", matchID, winnerID)
}

// Helper methods

func (s *GameRoomService) getRoomState(matchID string) (*RoomState, error) {
	ctx := context.Background()
	matchKey := fmt.Sprintf("match:%s", matchID)

	stateJSON, err := s.Redis.Get(ctx, matchKey).Result()
	if err != nil {
		return nil, err
	}

	var state RoomState
	if err := json.Unmarshal([]byte(stateJSON), &state); err != nil {
		return nil, err
	}

	return &state, nil
}

func (s *GameRoomService) saveRoomState(matchID string, state *RoomState) error {
	ctx := context.Background()
	matchKey := fmt.Sprintf("match:%s", matchID)

	stateJSON, err := json.Marshal(state)
	if err != nil {
		return err
	}

	return s.Redis.Set(ctx, matchKey, stateJSON, time.Hour).Err()
}

func (s *GameRoomService) saveMatchToDB(matchID string, state *RoomState, winnerID int) {
	// Create match record
	query := `
		INSERT INTO matches (quiz_id, match_type, status, winner_id, completed_at)
		VALUES ($1, '1v1', 'completed', NULLIF($2, 0), CURRENT_TIMESTAMP)
		RETURNING id
	`

	var dbMatchID int
	err := s.DB.QueryRow(query, state.QuizID, winnerID).Scan(&dbMatchID)
	if err != nil {
		log.Printf("Failed to save match: %v", err)
		return
	}

	// Save players results
	for _, player := range state.Players {
		answersJSON, _ := json.Marshal(player.Answers)
		playerQuery := `
			INSERT INTO match_players (match_id, user_id, score, answers)
			VALUES ($1, $2, $3, $4)
		`
		_, err := s.DB.Exec(playerQuery, dbMatchID, player.UserID, player.Score, answersJSON)
		if err != nil {
			log.Printf("Failed to save player %d: %v", player.UserID, err)
		}
	}

	log.Printf("Match %s saved to database (ID: %d)", matchID, dbMatchID)
}

// HandlePlayerDisconnect awards win to remaining player when opponent disconnects
func (s *GameRoomService) HandlePlayerDisconnect(matchID string, disconnectedUserID int) {
	state, err := s.getRoomState(matchID)
	if err != nil || state.Status == "completed" {
		return
	}

	log.Printf("Player %d disconnected from match %s", disconnectedUserID, matchID)

	// Mark match as completed
	state.Status = "completed"
	s.saveRoomState(matchID, state)

	// Determine remaining player and award win
	var winnerID int
	for _, player := range state.Players {
		if player.UserID != disconnectedUserID {
			winnerID = player.UserID
			break
		}
	}

	if winnerID == 0 {
		return // No remaining player
	}

	// Notify remaining player of forfeit win
	forfeitMessage := map[string]interface{}{
		"type": "player_disconnected",
		"data": map[string]interface{}{
			"message":   "Your opponent disconnected. You win by forfeit!",
			"winner_id": winnerID,
		},
	}
	msgJSON, _ := json.Marshal(forfeitMessage)
	s.Hub.SendToRoom(matchID, msgJSON)

	// Send match_complete with forfeit flag
	time.Sleep(2 * time.Second)
	matchComplete := map[string]interface{}{
		"winner_id": winnerID,
		"forfeit":   true,
		"final_scores": map[string]int{
			fmt.Sprintf("%d", state.Players[0].UserID): state.Players[0].Score,
			fmt.Sprintf("%d", state.Players[1].UserID): state.Players[1].Score,
		},
	}

	completeJSON, _ := json.Marshal(map[string]interface{}{
		"type": MsgTypeMatchComplete,
		"data": matchComplete,
	})
	s.Hub.SendToRoom(matchID, completeJSON)

	// Save to database
	s.saveMatchToDB(matchID, state, winnerID)

	log.Printf("Match %s ended by forfeit. Winner: %d", matchID, winnerID)
}
