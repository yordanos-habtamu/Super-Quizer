package game

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

// RoomPlayer represents a player in a game room
type RoomPlayer struct {
	UserID       int         `json:"user_id"`
	Username     string      `json:"username"`
	IsBot        bool        `json:"is_bot,omitempty"`
	Score        int         `json:"score"`
	CorrectCount int         `json:"correct_count"`
	Answers      []int       `json:"answers"`      // indices of answered questions
	Answered     map[int]int    `json:"answered"`     // questionIdx -> selected option index
	AnswerLog    []AnswerRecord `json:"answer_log"`   // detailed per-question history
	AnswerTimes  []float64      `json:"answer_times"` // time taken for each answer
	Streak       int            `json:"streak"`
	BestStreak   int            `json:"best_streak"`
	EloDelta     int            `json:"elo_delta,omitempty"`
}

// StandingEntry represents a sorted live or final leaderboard entry inside a match.
type StandingEntry struct {
	Position     int    `json:"position"`
	UserID       int    `json:"user_id"`
	Username     string `json:"username"`
	IsBot        bool   `json:"is_bot,omitempty"`
	Score        int    `json:"score"`
	CorrectCount int    `json:"correct_count"`
	Accuracy     int    `json:"accuracy"`
	XPEarned     int    `json:"xp_earned,omitempty"`
}

// ActiveMatchSummary is returned by GET /api/v1/matches/active for reconnect recovery.
type ActiveMatchSummary struct {
	Active    bool   `json:"active"`
	MatchID   string `json:"match_id,omitempty"`
	QuizID    int    `json:"quiz_id,omitempty"`
	MatchType string `json:"match_type,omitempty"`
	Status    string `json:"status,omitempty"`
}

// LiveMatchPlayerSnapshot summarizes a participant in a currently running match.
type LiveMatchPlayerSnapshot struct {
	UserID       int    `json:"user_id"`
	Username     string `json:"username"`
	IsBot        bool   `json:"is_bot,omitempty"`
	Score        int    `json:"score"`
	CorrectCount int    `json:"correct_count"`
}

// LiveMatchSnapshot summarizes an active match for platform administrators.
type LiveMatchSnapshot struct {
	MatchID         string                    `json:"match_id"`
	QuizID          int                       `json:"quiz_id"`
	QuizTitle       string                    `json:"quiz_title"`
	Category        string                    `json:"category"`
	Difficulty      string                    `json:"difficulty"`
	MatchType       string                    `json:"match_type"`
	RoomCode        string                    `json:"room_code,omitempty"`
	Status          string                    `json:"status"`
	CurrentQuestion int                       `json:"current_question"`
	TotalQuestions  int                       `json:"total_questions"`
	StartedAt       time.Time                 `json:"started_at"`
	ElapsedSeconds  int                       `json:"elapsed_seconds"`
	Players         []LiveMatchPlayerSnapshot `json:"players"`
}

// RoomState represents the current state of a game room
type RoomState struct {
	MatchID         string          `json:"match_id"`
	QuizID          int             `json:"quiz_id"`
	QuizTitle       string          `json:"quiz_title,omitempty"`
	Category        string          `json:"category,omitempty"`
	MatchType       string          `json:"match_type"` // 1v1, solo, bot, group, club
	Difficulty      string          `json:"difficulty,omitempty"`
	RoomCode        string          `json:"room_code,omitempty"`
	HostID          int             `json:"host_id,omitempty"`
	ClubID          *int            `json:"club_id,omitempty"`
	Players         []RoomPlayer    `json:"players"`
	CurrentQuestion int             `json:"current_question"`
	TotalQuestions  int             `json:"total_questions"`
	StartedAt       time.Time       `json:"started_at"`
	QuestionStart   time.Time       `json:"question_started_at"`
	TimeLimit       int             `json:"time_limit"` // seconds per question
	Status          string          `json:"status"`     // starting, in_progress, completed
	Questions       []quiz.Question `json:"questions"`
}

// activeRoom guards a live match with a per-room mutex, cancellable timer, and reconnect timers.
type activeRoom struct {
	mu               sync.Mutex
	state            *RoomState
	questionSeq      int
	timerCancel      context.CancelFunc
	disconnectTimers map[int]*time.Timer
}

func (r *activeRoom) cancelTimerLocked() {
	if r.timerCancel != nil {
		r.timerCancel()
		r.timerCancel = nil
	}
}

func (r *activeRoom) cancelAllDisconnectTimersLocked() {
	for uid, t := range r.disconnectTimers {
		t.Stop()
		delete(r.disconnectTimers, uid)
	}
}

// GameRoomService manages live game rooms across all modes (1v1, solo, bot, group, club).
type GameRoomService struct {
	DB                  *sql.DB
	Redis               *redis.Client
	Hub                 *Hub
	QuizService         *quiz.QuizService
	GamificationService *GamificationService
	UserService         *users.UserService
	LeaderboardService  *LeaderboardService

	// QuestionDelay allows overriding inter-question pause in tests (defaults to 2s)
	QuestionDelay time.Duration
	// DisconnectGrace allows overriding reconnect grace period (defaults to 12s)
	DisconnectGrace time.Duration

	roomsMu     sync.RWMutex
	activeRooms map[string]*activeRoom
}

func (s *GameRoomService) questionPause() time.Duration {
	if s.QuestionDelay > 0 {
		return s.QuestionDelay
	}
	return 2 * time.Second
}

// ListActiveMatches returns thread-safe snapshots of all live matches currently running.
func (s *GameRoomService) ListActiveMatches() []LiveMatchSnapshot {
	s.roomsMu.RLock()
	rooms := make([]*activeRoom, 0, len(s.activeRooms))
	for _, r := range s.activeRooms {
		rooms = append(rooms, r)
	}
	s.roomsMu.RUnlock()

	now := time.Now().UTC()
	snapshots := make([]LiveMatchSnapshot, 0, len(rooms))
	for _, r := range rooms {
		r.mu.Lock()
		st := r.state
		if st != nil && st.Status != "completed" {
			players := make([]LiveMatchPlayerSnapshot, 0, len(st.Players))
			for _, p := range st.Players {
				players = append(players, LiveMatchPlayerSnapshot{
					UserID:       p.UserID,
					Username:     p.Username,
					IsBot:        p.IsBot,
					Score:        p.Score,
					CorrectCount: p.CorrectCount,
				})
			}
			sort.Slice(players, func(i, j int) bool {
				return players[i].Score > players[j].Score
			})
			elapsed := 0
			if !st.StartedAt.IsZero() {
				elapsed = int(now.Sub(st.StartedAt).Seconds())
				if elapsed < 0 {
					elapsed = 0
				}
			}
			title := st.QuizTitle
			if title == "" {
				title = fmt.Sprintf("Quiz #%d", st.QuizID)
			}
			snapshots = append(snapshots, LiveMatchSnapshot{
				MatchID:         st.MatchID,
				QuizID:          st.QuizID,
				QuizTitle:       title,
				Category:        st.Category,
				Difficulty:      st.Difficulty,
				MatchType:       st.MatchType,
				RoomCode:        st.RoomCode,
				Status:          st.Status,
				CurrentQuestion: st.CurrentQuestion + 1,
				TotalQuestions:  st.TotalQuestions,
				StartedAt:       st.StartedAt,
				ElapsedSeconds:  elapsed,
				Players:         players,
			})
		}
		r.mu.Unlock()
	}

	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].StartedAt.After(snapshots[j].StartedAt)
	})
	return snapshots
}

func (s *GameRoomService) disconnectGrace() time.Duration {
	if s.DisconnectGrace > 0 {
		return s.DisconnectGrace
	}
	return 12 * time.Second
}

func (s *GameRoomService) lookupUsername(userID int) string {
	if userID < 0 {
		return "QuizBot 🤖"
	}
	if s.UserService == nil {
		return fmt.Sprintf("Player %d", userID)
	}
	u, err := s.UserService.GetPublicUserByID(userID)
	if err != nil || u.Username == "" {
		return fmt.Sprintf("Player %d", userID)
	}
	return u.Username
}

func (s *GameRoomService) registerRoom(state *RoomState) *activeRoom {
	s.roomsMu.Lock()
	defer s.roomsMu.Unlock()
	if s.activeRooms == nil {
		s.activeRooms = make(map[string]*activeRoom)
	}
	room := &activeRoom{
		state:            state,
		disconnectTimers: make(map[int]*time.Timer),
	}
	s.activeRooms[state.MatchID] = room
	return room
}

func (s *GameRoomService) getOrLoadRoom(matchID string) (*activeRoom, error) {
	s.roomsMu.RLock()
	room, ok := s.activeRooms[matchID]
	s.roomsMu.RUnlock()
	if ok {
		return room, nil
	}

	state, err := s.getRoomStateFromRedis(matchID)
	if err != nil {
		return nil, err
	}

	s.roomsMu.Lock()
	defer s.roomsMu.Unlock()
	if s.activeRooms == nil {
		s.activeRooms = make(map[string]*activeRoom)
	}
	if existing, exists := s.activeRooms[matchID]; exists {
		return existing, nil
	}
	room = &activeRoom{
		state:            state,
		disconnectTimers: make(map[int]*time.Timer),
	}
	s.activeRooms[matchID] = room
	return room, nil
}

func (s *GameRoomService) removeActiveRoom(matchID string) {
	s.roomsMu.Lock()
	if room, ok := s.activeRooms[matchID]; ok {
		room.mu.Lock()
		room.cancelTimerLocked()
		room.cancelAllDisconnectTimersLocked()
		room.mu.Unlock()
		delete(s.activeRooms, matchID)
	}
	s.roomsMu.Unlock()
}

// GetActiveMatchForUser checks if userID currently participates in an active non-completed match.
func (s *GameRoomService) GetActiveMatchForUser(userID int) (*ActiveMatchSummary, bool) {
	s.roomsMu.RLock()
	rooms := make([]*activeRoom, 0, len(s.activeRooms))
	for _, r := range s.activeRooms {
		rooms = append(rooms, r)
	}
	s.roomsMu.RUnlock()

	for _, r := range rooms {
		r.mu.Lock()
		if r.state.Status != "completed" {
			for _, p := range r.state.Players {
				if p.UserID == userID {
					summary := &ActiveMatchSummary{
						Active:    true,
						MatchID:   r.state.MatchID,
						QuizID:    r.state.QuizID,
						MatchType: r.state.MatchType,
						Status:    r.state.Status,
					}
					r.mu.Unlock()
					return summary, true
				}
			}
		}
		r.mu.Unlock()
	}
	return &ActiveMatchSummary{Active: false}, false
}

// StartSoloMatch launches an immediate 1-player practice session for userID.
func (s *GameRoomService) StartSoloMatch(userID int, quizID int) (string, error) {
	matchID := fmt.Sprintf("solo_%s", uuid.NewString())
	username := s.lookupUsername(userID)

	state := &RoomState{
		MatchID:   matchID,
		QuizID:    quizID,
		MatchType: "solo",
		Players: []RoomPlayer{
			{UserID: userID, Username: username, Answered: map[int]int{}},
		},
		Status:    "starting",
		StartedAt: time.Now().UTC(),
	}

	s.registerRoom(state)
	_ = s.saveRoomState(matchID, state)

	if s.Hub != nil {
		s.Hub.SetClientRoom(userID, matchID)
		if client, ok := s.Hub.GetClient(userID); ok {
			_ = client.SendMessage(MsgTypeMatchFound, map[string]interface{}{
				"match_id":   matchID,
				"quiz_id":    quizID,
				"match_type": "solo",
				"players":    buildStandings(state.Players, 0, nil),
			})
		}
	}

	go func() {
		time.Sleep(600 * time.Millisecond)
		if err := s.StartMatch(matchID); err != nil {
			log.Printf("Failed to start solo match %s: %v", matchID, err)
		}
	}()

	return matchID, nil
}

// StartBotMatch launches a 1v1 match against a simulated AI bot opponent.
func (s *GameRoomService) StartBotMatch(userID int, quizID int) (string, error) {
	matchID := fmt.Sprintf("bot_%s", uuid.NewString())
	username := s.lookupUsername(userID)
	botID := -1
	botName := "QuizBot 🤖"

	state := &RoomState{
		MatchID:   matchID,
		QuizID:    quizID,
		MatchType: "bot",
		Players: []RoomPlayer{
			{UserID: userID, Username: username, Answered: map[int]int{}},
			{UserID: botID, Username: botName, IsBot: true, Answered: map[int]int{}},
		},
		Status:    "starting",
		StartedAt: time.Now().UTC(),
	}

	s.registerRoom(state)
	_ = s.saveRoomState(matchID, state)

	if s.Hub != nil {
		s.Hub.SetClientRoom(userID, matchID)
		if client, ok := s.Hub.GetClient(userID); ok {
			_ = client.SendMessage(MsgTypeMatchFound, map[string]interface{}{
				"match_id":          matchID,
				"quiz_id":           quizID,
				"match_type":        "bot",
				"opponent_id":       botID,
				"opponent_username": botName,
				"players":           buildStandings(state.Players, 0, nil),
			})
		}
	}

	go func() {
		time.Sleep(800 * time.Millisecond)
		if err := s.StartMatch(matchID); err != nil {
			log.Printf("Failed to start bot match %s: %v", matchID, err)
		}
	}()

	return matchID, nil
}

// StartDirectMatch launches a direct 1v1 match (e.g., Friend Challenge or Rematch).
func (s *GameRoomService) StartDirectMatch(player1ID, player2ID, quizID int) (string, error) {
	matchID := fmt.Sprintf("match_%s", uuid.NewString())
	p1Name := s.lookupUsername(player1ID)
	p2Name := s.lookupUsername(player2ID)

	state := &RoomState{
		MatchID:   matchID,
		QuizID:    quizID,
		MatchType: "1v1",
		Players: []RoomPlayer{
			{UserID: player1ID, Username: p1Name, Answered: map[int]int{}},
			{UserID: player2ID, Username: p2Name, Answered: map[int]int{}},
		},
		Status:    "starting",
		StartedAt: time.Now().UTC(),
	}

	s.registerRoom(state)
	_ = s.saveRoomState(matchID, state)

	if s.Hub != nil {
		standings := buildStandings(state.Players, 0, nil)
		if c1, ok := s.Hub.GetClient(player1ID); ok {
			s.Hub.SetClientRoom(player1ID, matchID)
			_ = c1.SendMessage(MsgTypeMatchFound, map[string]interface{}{
				"match_id":          matchID,
				"quiz_id":           quizID,
				"match_type":        "1v1",
				"opponent_id":       player2ID,
				"opponent_username": p2Name,
				"players":           standings,
			})
		}
		if c2, ok := s.Hub.GetClient(player2ID); ok {
			s.Hub.SetClientRoom(player2ID, matchID)
			_ = c2.SendMessage(MsgTypeMatchFound, map[string]interface{}{
				"match_id":          matchID,
				"quiz_id":           quizID,
				"match_type":        "1v1",
				"opponent_id":       player1ID,
				"opponent_username": p1Name,
				"players":           standings,
			})
		}
	}

	go func() {
		time.Sleep(1 * time.Second)
		if err := s.StartMatch(matchID); err != nil {
			log.Printf("Failed to start direct match %s: %v", matchID, err)
		}
	}()

	return matchID, nil
}

// StartGroupMatch launches a 2–20 player private party or club match.
func (s *GameRoomService) StartGroupMatch(hostID, quizID int, roomCode string, clubID *int, players []LobbyPlayer) (string, error) {
	matchID := fmt.Sprintf("party_%s", uuid.NewString())
	matchType := "group"
	if clubID != nil {
		matchType = "club"
	}

	roomPlayers := make([]RoomPlayer, 0, len(players))
	for _, lp := range players {
		name := lp.Username
		if name == "" {
			name = s.lookupUsername(lp.UserID)
		}
		roomPlayers = append(roomPlayers, RoomPlayer{
			UserID:   lp.UserID,
			Username: name,
			Answered: map[int]int{},
		})
	}

	state := &RoomState{
		MatchID:   matchID,
		QuizID:    quizID,
		MatchType: matchType,
		RoomCode:  roomCode,
		HostID:    hostID,
		ClubID:    clubID,
		Players:   roomPlayers,
		Status:    "starting",
		StartedAt: time.Now().UTC(),
	}

	s.registerRoom(state)
	_ = s.saveRoomState(matchID, state)

	if s.Hub != nil {
		standings := buildStandings(state.Players, 0, nil)
		for _, p := range roomPlayers {
			s.Hub.SetClientRoom(p.UserID, matchID)
			if client, ok := s.Hub.GetClient(p.UserID); ok {
				_ = client.SendMessage(MsgTypeMatchFound, map[string]interface{}{
					"match_id":   matchID,
					"quiz_id":    quizID,
					"match_type": matchType,
					"room_code":  roomCode,
					"players":    standings,
				})
			}
		}
	}

	go func() {
		time.Sleep(1 * time.Second)
		if err := s.StartMatch(matchID); err != nil {
			log.Printf("Failed to start group match %s: %v", matchID, err)
		}
	}()

	return matchID, nil
}

// StartMatch loads quiz questions and broadcasts the first question.
func (s *GameRoomService) StartMatch(matchID string) error {
	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		return err
	}

	room.mu.Lock()
	if room.state.Status == "completed" {
		room.mu.Unlock()
		return nil
	}

	quizData, err := s.QuizService.GetQuiz(room.state.QuizID)
	if err != nil {
		room.mu.Unlock()
		return err
	}

	room.state.Questions = quizData.Questions
	room.state.TotalQuestions = len(quizData.Questions)
	room.state.QuizTitle = quizData.Title
	room.state.Category = quizData.Category
	room.state.Difficulty = quizData.Difficulty
	if room.state.MatchType == "" {
		room.state.MatchType = "1v1"
	}
	room.state.Status = "in_progress"
	room.state.TimeLimit = 15
	room.state.StartedAt = time.Now().UTC()
	for i := range room.state.Players {
		if room.state.Players[i].Answered == nil {
			room.state.Players[i].Answered = make(map[int]int)
		}
		if room.state.Players[i].Username == "" {
			room.state.Players[i].Username = s.lookupUsername(room.state.Players[i].UserID)
		}
	}

	if err := s.saveRoomState(matchID, room.state); err != nil {
		room.mu.Unlock()
		return err
	}
	room.mu.Unlock()

	go s.BroadcastQuestion(matchID, 0)
	return nil
}

// BroadcastQuestion sends the current question to all players, starts a cancellable countdown,
// and schedules simulated answers for any bot players.
func (s *GameRoomService) BroadcastQuestion(matchID string, questionNum int) {
	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		log.Printf("Failed to get room state: %v", err)
		return
	}

	room.mu.Lock()
	if room.state.Status != "in_progress" {
		room.mu.Unlock()
		return
	}

	if questionNum >= len(room.state.Questions) {
		room.mu.Unlock()
		go s.EndMatch(matchID)
		return
	}

	room.cancelTimerLocked()
	room.questionSeq++
	seq := room.questionSeq

	question := room.state.Questions[questionNum]
	room.state.CurrentQuestion = questionNum
	room.state.QuestionStart = time.Now().UTC()

	_ = s.saveRoomState(matchID, room.state)

	questionData := map[string]interface{}{
		"question_num":    questionNum + 1,
		"total_questions": room.state.TotalQuestions,
		"question": map[string]interface{}{
			"text":    question.Text,
			"options": question.Options,
			"points":  question.Points,
		},
		"time_limit": room.state.TimeLimit,
	}

	timerCtx, cancel := context.WithCancel(context.Background())
	room.timerCancel = cancel
	timeLimit := room.state.TimeLimit
	difficulty := room.state.Difficulty

	// Collect any bot players to schedule simulated answers
	var botIDs []int
	for _, p := range room.state.Players {
		if p.IsBot {
			botIDs = append(botIDs, p.UserID)
		}
	}
	room.mu.Unlock()

	messageJSON, _ := json.Marshal(map[string]interface{}{
		"type": MsgTypeQuestion,
		"data": questionData,
	})
	if s.Hub != nil {
		s.Hub.SendToRoom(matchID, messageJSON)
	}

	go s.runQuestionTimer(timerCtx, matchID, seq, timeLimit)

	for _, botID := range botIDs {
		go s.scheduleBotAnswer(timerCtx, matchID, botID, question, difficulty, timeLimit)
	}
}

func (s *GameRoomService) scheduleBotAnswer(ctx context.Context, matchID string, botID int, q quiz.Question, difficulty string, timeLimit int) {
	// Realistic think time between 2.5s and 8.5s (bounded by timeLimit-2)
	maxSec := timeLimit - 2
	if maxSec < 3 {
		maxSec = 3
	}
	delayMs := 2500 + rand.Intn((maxSec-2)*1000)

	timer := time.NewTimer(time.Duration(delayMs) * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return
	case <-timer.C:
	}

	accuracy := 0.75
	switch difficulty {
	case "easy":
		accuracy = 0.65
	case "hard":
		accuracy = 0.85
	}

	chosen := q.Correct
	if rand.Float64() > accuracy && len(q.Options) > 1 {
		// Pick a random wrong option
		wrong := rand.Intn(len(q.Options) - 1)
		if wrong >= q.Correct {
			wrong++
		}
		chosen = wrong
	}

	s.ReceiveAnswer(matchID, botID, chosen)
}

func (s *GameRoomService) runQuestionTimer(ctx context.Context, matchID string, seq int, duration int) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	remaining := duration

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			remaining--
			messageJSON, _ := json.Marshal(map[string]interface{}{
				"type": MsgTypeTimerUpdate,
				"data": map[string]interface{}{
					"time_remaining": remaining,
				},
			})
			if s.Hub != nil {
				s.Hub.SendToRoom(matchID, messageJSON)
			}

			if remaining <= 0 {
				go s.scheduleNextQuestion(matchID, seq)
				return
			}
		}
	}
}

func (s *GameRoomService) scheduleNextQuestion(matchID string, expectedSeq int) {
	time.Sleep(s.questionPause())

	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		return
	}

	room.mu.Lock()
	if room.state.Status != "in_progress" || room.questionSeq != expectedSeq {
		room.mu.Unlock()
		return
	}
	nextQuestion := room.state.CurrentQuestion + 1
	totalQuestions := room.state.TotalQuestions
	room.mu.Unlock()

	if nextQuestion < totalQuestions {
		s.BroadcastQuestion(matchID, nextQuestion)
	} else {
		s.EndMatch(matchID)
	}
}

// ReceiveAnswer atomically validates and processes a player's answer.
func (s *GameRoomService) ReceiveAnswer(matchID string, userID int, answerIndex int) {
	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		log.Printf("Failed to get room state: %v", err)
		return
	}

	room.mu.Lock()

	state := room.state
	if state.Status != "in_progress" {
		room.mu.Unlock()
		return
	}

	currentQ := state.CurrentQuestion
	if currentQ < 0 || currentQ >= len(state.Questions) {
		room.mu.Unlock()
		return
	}

	question := state.Questions[currentQ]
	if answerIndex < 0 || answerIndex >= len(question.Options) {
		room.mu.Unlock()
		if s.Hub != nil && userID > 0 {
			if client, ok := s.Hub.GetClient(userID); ok {
				client.SendError("Invalid answer option")
			}
		}
		return
	}

	var player *RoomPlayer
	for i := range state.Players {
		if state.Players[i].UserID == userID {
			player = &state.Players[i]
			break
		}
	}
	if player == nil {
		room.mu.Unlock()
		return
	}

	if player.Answered == nil {
		player.Answered = make(map[int]int)
	}

	if _, alreadyAnswered := player.Answered[currentQ]; alreadyAnswered {
		room.mu.Unlock()
		return
	}

	isCorrect := answerIndex == question.Correct
	timeTaken := time.Since(state.QuestionStart).Seconds()
	timeRemaining := float64(state.TimeLimit) - timeTaken
	if timeRemaining < 0 {
		timeRemaining = 0
	}

	points := 0
	if isCorrect {
		basePoints := question.Points
		timeBonus := int(timeRemaining)
		points = basePoints + timeBonus

		player.CorrectCount++
		player.Streak++
		if player.Streak > player.BestStreak {
			player.BestStreak = player.Streak
		}
		if player.Streak >= 3 {
			points = int(float64(points) * 1.5)
		}
	} else {
		player.Streak = 0
	}

	player.Score += points
	player.Answered[currentQ] = answerIndex
	player.Answers = append(player.Answers, currentQ)
	player.AnswerTimes = append(player.AnswerTimes, timeTaken)
	player.AnswerLog = append(player.AnswerLog, AnswerRecord{
		QuestionIndex: currentQ,
		Selected:      answerIndex,
		Correct:       isCorrect,
		TimeMs:        int(math.Round(timeTaken * 1000)),
		Points:        points,
	})

	_ = s.saveRoomState(matchID, state)

	answerResultPayload := map[string]interface{}{
		"correct":        isCorrect,
		"correct_answer": question.Correct,
		"selected":       answerIndex,
		"points_earned":  points,
		"your_score":     player.Score,
		"streak":         player.Streak,
		"explanation":    question.Explanation,
	}

	scoresMap := make(map[string]int, len(state.Players))
	allAnswered := true
	for _, p := range state.Players {
		scoresMap[fmt.Sprintf("%d", p.UserID)] = p.Score
		if _, answered := p.Answered[currentQ]; !answered {
			allAnswered = false
		}
	}
	standings := buildStandings(state.Players, state.TotalQuestions, nil)
	isBotPlayer := player.IsBot

	var advanceSeq int
	if allAnswered {
		room.cancelTimerLocked()
		advanceSeq = room.questionSeq
	}

	room.mu.Unlock()

	if s.Hub != nil {
		if !isBotPlayer {
			if client, ok := s.Hub.GetClient(userID); ok {
				_ = client.SendMessage(MsgTypeAnswerResult, answerResultPayload)
			}
		}

		scoreJSON, _ := json.Marshal(map[string]interface{}{
			"type": MsgTypeScoreUpdate,
			"data": map[string]interface{}{
				"scores":    scoresMap,
				"standings": standings,
			},
		})
		s.Hub.SendToRoom(matchID, scoreJSON)
	}

	if allAnswered {
		go s.scheduleNextQuestion(matchID, advanceSeq)
	}
}

// RejoinMatch restores a player's live room membership and pushes a full state sync snapshot.
func (s *GameRoomService) RejoinMatch(matchID string, userID int) error {
	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		return err
	}

	room.mu.Lock()
	state := room.state
	if state.Status == "completed" {
		room.mu.Unlock()
		return fmt.Errorf("match already completed")
	}

	var me *RoomPlayer
	var opponent *RoomPlayer
	for i := range state.Players {
		if state.Players[i].UserID == userID {
			me = &state.Players[i]
		} else if opponent == nil {
			opponent = &state.Players[i]
		}
	}
	if me == nil {
		room.mu.Unlock()
		return fmt.Errorf("user not in match")
	}

	// Cancel pending disconnect grace timer for this user
	if t, ok := room.disconnectTimers[userID]; ok {
		t.Stop()
		delete(room.disconnectTimers, userID)
	}

	remaining := 0
	var currentQPayload map[string]interface{}
	answered := false
	var selectedOpt *int

	if state.Status == "in_progress" && state.CurrentQuestion < len(state.Questions) {
		q := state.Questions[state.CurrentQuestion]
		elapsed := int(time.Since(state.QuestionStart).Seconds())
		remaining = state.TimeLimit - elapsed
		if remaining < 0 {
			remaining = 0
		}
		currentQPayload = map[string]interface{}{
			"text":    q.Text,
			"options": q.Options,
			"points":  q.Points,
		}
		if sel, ok := me.Answered[state.CurrentQuestion]; ok {
			answered = true
			selectedOpt = &sel
		}
	}

	standings := buildStandings(state.Players, state.TotalQuestions, nil)
	syncData := map[string]interface{}{
		"match_id":         state.MatchID,
		"quiz_id":          state.QuizID,
		"match_type":       state.MatchType,
		"status":           state.Status,
		"question_num":     state.CurrentQuestion + 1,
		"total_questions":  state.TotalQuestions,
		"time_limit":       state.TimeLimit,
		"time_remaining":   remaining,
		"question":         currentQPayload,
		"your_score":       me.Score,
		"streak":           me.Streak,
		"answered":         answered,
		"selected_option":  selectedOpt,
		"standings":        standings,
	}
	if opponent != nil {
		syncData["opponent_id"] = opponent.UserID
		syncData["opponent_username"] = opponent.Username
		syncData["opponent_score"] = opponent.Score
	}
	room.mu.Unlock()

	if s.Hub != nil {
		s.Hub.SetClientRoom(userID, matchID)
		if client, ok := s.Hub.GetClient(userID); ok {
			_ = client.SendMessage(MsgTypeMatchStateSync, syncData)
		}
	}

	return nil
}

// HandleSocketDisconnect starts a reconnect grace window before forfeiting a disconnected player.
func (s *GameRoomService) HandleSocketDisconnect(matchID string, userID int) {
	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		return
	}

	room.mu.Lock()
	if room.state.Status == "completed" {
		room.mu.Unlock()
		return
	}
	// In multi-player group/club matches, a single disconnect does not terminate the whole room
	if room.state.MatchType == "group" || room.state.MatchType == "club" {
		room.mu.Unlock()
		return
	}

	if room.disconnectTimers == nil {
		room.disconnectTimers = make(map[int]*time.Timer)
	}
	if old, ok := room.disconnectTimers[userID]; ok {
		old.Stop()
	}
	grace := s.disconnectGrace()
	room.disconnectTimers[userID] = time.AfterFunc(grace, func() {
		s.HandlePlayerDisconnect(matchID, userID)
	})
	room.mu.Unlock()

	log.Printf("Player %d disconnected from %s; waiting %s for reconnect", userID, matchID, grace)
}

// EndMatch completes the match, awards XP/streaks/leaderboard updates, and broadcasts final standings.
func (s *GameRoomService) EndMatch(matchID string) {
	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		return
	}

	room.mu.Lock()
	state := room.state
	if state.Status == "completed" {
		room.mu.Unlock()
		return
	}

	state.Status = "completed"
	room.cancelTimerLocked()
	room.cancelAllDisconnectTimersLocked()
	_ = s.saveRoomState(matchID, state)
	room.mu.Unlock()

	isSolo := state.MatchType == "solo" || len(state.Players) == 1

	// Determine winner (0 if tie)
	winnerID := 0
	topScore := -1
	tie := false
	for _, p := range state.Players {
		if p.Score > topScore {
			topScore = p.Score
			winnerID = p.UserID
			tie = false
		} else if p.Score == topScore {
			tie = true
		}
	}
	if tie && !isSolo {
		winnerID = 0
	}

	durationSec := int(math.Round(time.Since(state.StartedAt).Seconds()))
	if durationSec < 0 {
		durationSec = 0
	}

	finalScores := make(map[string]int, len(state.Players))
	playerStats := make(map[string]map[string]interface{}, len(state.Players))
	xpByUser := make(map[int]int, len(state.Players))

	// Compute ELO rating deltas for 1v1 human matches
	if state.MatchType == "1v1" && len(state.Players) == 2 && !state.Players[0].IsBot && !state.Players[1].IsBot && s.UserService != nil {
		eloA, eloB := DefaultEloRating, DefaultEloRating
		if u0, err := s.UserService.GetPublicUserByID(state.Players[0].UserID); err == nil && u0.EloRating > 0 {
			eloA = u0.EloRating
		}
		if u1, err := s.UserService.GetPublicUserByID(state.Players[1].UserID); err == nil && u1.EloRating > 0 {
			eloB = u1.EloRating
		}
		scoreA := 0.5
		if winnerID == state.Players[0].UserID {
			scoreA = 1.0
		} else if winnerID == state.Players[1].UserID {
			scoreA = 0.0
		}
		dA, dB := CalculateEloDelta(eloA, eloB, scoreA, DefaultEloK)
		state.Players[0].EloDelta = dA
		state.Players[1].EloDelta = dB
		_, _ = s.UserService.UpdateElo(state.Players[0].UserID, dA)
		_, _ = s.UserService.UpdateElo(state.Players[1].UserID, dB)
	}

	for _, player := range state.Players {
		won := !isSolo && winnerID != 0 && player.UserID == winnerID
		totalTime := 0.0
		for _, t := range player.AnswerTimes {
			totalTime += t
		}

		xp := 0
		if !player.IsBot {
			if s.GamificationService != nil {
				xp = s.GamificationService.CalculateXP(
					player.CorrectCount,
					state.TotalQuestions,
					int(totalTime),
					won,
					player.BestStreak,
				)
				if isSolo {
					xp = xp / 2 // Practice mode grants 50% XP without altering PvP streaks
				} else {
					_ = s.GamificationService.UpdateStreak(player.UserID, won)
				}
			}

			if s.UserService != nil {
				if player.CorrectCount > 0 {
					_ = s.UserService.IncrementCorrectAnswers(player.UserID, player.CorrectCount)
				}
				if err := s.UserService.AddXP(player.UserID, xp); err != nil {
					log.Printf("Failed to award %d XP to user %d: %v", xp, player.UserID, err)
				} else if s.LeaderboardService != nil {
					if updatedUser, err := s.UserService.GetUserByID(player.UserID); err == nil {
						_ = s.LeaderboardService.UpdateLeaderboard(player.UserID, updatedUser.TotalXP)
					}
					if !isSolo && xp > 0 {
						_ = s.LeaderboardService.UpdateSeasonalLeaderboard(player.UserID, xp)
					}
				}
			}
		}

		accuracy := 0
		if state.TotalQuestions > 0 {
			accuracy = int(math.Round(float64(player.CorrectCount) / float64(state.TotalQuestions) * 100))
		}

		xpByUser[player.UserID] = xp
		uidKey := fmt.Sprintf("%d", player.UserID)
		finalScores[uidKey] = player.Score
		playerStats[uidKey] = map[string]interface{}{
			"xp_earned":     xp,
			"correct_count": player.CorrectCount,
			"accuracy":      accuracy,
			"best_streak":   player.BestStreak,
			"elo_delta":     player.EloDelta,
		}
	}

	standings := buildStandings(state.Players, state.TotalQuestions, xpByUser)

	dbMatchID := 0
	if s.DB != nil {
		dbWinner := winnerID
		if dbWinner < 0 || isSolo {
			dbWinner = 0
		}
		dbMatchID = s.saveMatchToDB(matchID, state, dbWinner)
	}

	matchComplete := map[string]interface{}{
		"db_match_id":      dbMatchID,
		"quiz_title":       state.QuizTitle,
		"category":         state.Category,
		"winner_id":        winnerID,
		"match_type":       state.MatchType,
		"forfeit":          false,
		"duration_seconds": durationSec,
		"total_questions":  state.TotalQuestions,
		"final_scores":     finalScores,
		"player_stats":     playerStats,
		"standings":        standings,
	}

	messageJSON, _ := json.Marshal(map[string]interface{}{
		"type": MsgTypeMatchComplete,
		"data": matchComplete,
	})

	if s.Hub != nil {
		s.Hub.SendToRoom(matchID, messageJSON)
		s.Hub.ClearRoom(matchID)
	}

	if s.GamificationService != nil {
		for _, player := range state.Players {
			if player.IsBot {
				continue
			}
			perfect := state.TotalQuestions > 0 && player.CorrectCount == state.TotalQuestions
			go func(uid int, dur int, perf bool) {
				_, _ = s.GamificationService.CheckAndUnlockAchievements(uid, dur, perf)
			}(player.UserID, durationSec, perfect)
		}
	}

	s.removeActiveRoom(matchID)
	log.Printf("Match %s (%s) completed. Winner: %d", matchID, state.MatchType, winnerID)
}

// HandlePlayerDisconnect immediately awards a forfeit win when a player leaves or grace expires.
func (s *GameRoomService) HandlePlayerDisconnect(matchID string, disconnectedUserID int) {
	room, err := s.getOrLoadRoom(matchID)
	if err != nil {
		return
	}

	room.mu.Lock()
	state := room.state
	if state.Status == "completed" {
		room.mu.Unlock()
		return
	}

	// Group/club matches keep running if one player leaves
	if state.MatchType == "group" || state.MatchType == "club" {
		room.mu.Unlock()
		return
	}

	state.Status = "completed"
	room.cancelTimerLocked()
	room.cancelAllDisconnectTimersLocked()
	_ = s.saveRoomState(matchID, state)
	room.mu.Unlock()

	log.Printf("Player %d forfeited match %s", disconnectedUserID, matchID)

	// Solo match: simply clean up without forfeit broadcast
	if state.MatchType == "solo" || len(state.Players) <= 1 {
		if s.Hub != nil {
			s.Hub.ClearRoom(matchID)
		}
		s.removeActiveRoom(matchID)
		return
	}

	var winner *RoomPlayer
	for i := range state.Players {
		if state.Players[i].UserID != disconnectedUserID {
			winner = &state.Players[i]
			break
		}
	}

	if winner == nil {
		s.removeActiveRoom(matchID)
		return
	}

	durationSec := int(math.Round(time.Since(state.StartedAt).Seconds()))
	if durationSec < 0 {
		durationSec = 0
	}

	finalScores := make(map[string]int, len(state.Players))
	playerStats := make(map[string]map[string]interface{}, len(state.Players))
	xpByUser := make(map[int]int, len(state.Players))

	for _, player := range state.Players {
		won := player.UserID == winner.UserID
		xp := 0
		if !player.IsBot {
			if s.GamificationService != nil {
				_ = s.GamificationService.UpdateStreak(player.UserID, won)
				if won {
					xp = s.GamificationService.CalculateXP(player.CorrectCount, state.TotalQuestions, durationSec, true, player.BestStreak)
				}
			}
			if s.UserService != nil {
				if player.CorrectCount > 0 {
					_ = s.UserService.IncrementCorrectAnswers(player.UserID, player.CorrectCount)
				}
				if won && xp > 0 {
					if err := s.UserService.AddXP(player.UserID, xp); err == nil && s.LeaderboardService != nil {
						if updatedUser, err := s.UserService.GetUserByID(player.UserID); err == nil {
							_ = s.LeaderboardService.UpdateLeaderboard(player.UserID, updatedUser.TotalXP)
						}
					}
				}
			}
		}

		accuracy := 0
		if state.TotalQuestions > 0 {
			accuracy = int(math.Round(float64(player.CorrectCount) / float64(state.TotalQuestions) * 100))
		}
		xpByUser[player.UserID] = xp
		uidKey := fmt.Sprintf("%d", player.UserID)
		finalScores[uidKey] = player.Score
		playerStats[uidKey] = map[string]interface{}{
			"xp_earned":     xp,
			"correct_count": player.CorrectCount,
			"accuracy":      accuracy,
			"best_streak":   player.BestStreak,
		}
	}

	standings := buildStandings(state.Players, state.TotalQuestions, xpByUser)

	dbMatchID := 0
	if s.DB != nil {
		dbWinner := winner.UserID
		if dbWinner < 0 {
			dbWinner = 0
		}
		dbMatchID = s.saveMatchToDB(matchID, state, dbWinner)
	}

	if s.Hub != nil {
		forfeitMsg, _ := json.Marshal(map[string]interface{}{
			"type": MsgTypePlayerDisconnected,
			"data": map[string]interface{}{
				"message":   "Your opponent left the match. You win by forfeit!",
				"winner_id": winner.UserID,
			},
		})
		s.Hub.SendToRoom(matchID, forfeitMsg)

		completeJSON, _ := json.Marshal(map[string]interface{}{
			"type": MsgTypeMatchComplete,
			"data": map[string]interface{}{
				"db_match_id":      dbMatchID,
				"quiz_title":       state.QuizTitle,
				"category":         state.Category,
				"winner_id":        winner.UserID,
				"match_type":       state.MatchType,
				"forfeit":          true,
				"duration_seconds": durationSec,
				"total_questions":  state.TotalQuestions,
				"final_scores":     finalScores,
				"player_stats":     playerStats,
				"standings":        standings,
			},
		})
		s.Hub.SendToRoom(matchID, completeJSON)
		s.Hub.ClearRoom(matchID)
	}

	if s.GamificationService != nil && !winner.IsBot {
		go func(uid int) {
			_, _ = s.GamificationService.CheckAndUnlockAchievements(uid, 0, false)
		}(winner.UserID)
	}
	s.removeActiveRoom(matchID)

	log.Printf("Match %s ended by forfeit. Winner: %d", matchID, winner.UserID)
}

func buildStandings(players []RoomPlayer, totalQuestions int, xpByUser map[int]int) []StandingEntry {
	entries := make([]StandingEntry, 0, len(players))
	for _, p := range players {
		acc := 0
		if totalQuestions > 0 {
			acc = int(math.Round(float64(p.CorrectCount) / float64(totalQuestions) * 100))
		}
		xp := 0
		if xpByUser != nil {
			xp = xpByUser[p.UserID]
		}
		entries = append(entries, StandingEntry{
			UserID:       p.UserID,
			Username:     p.Username,
			IsBot:        p.IsBot,
			Score:        p.Score,
			CorrectCount: p.CorrectCount,
			Accuracy:     acc,
			XPEarned:     xp,
		})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Score != entries[j].Score {
			return entries[i].Score > entries[j].Score
		}
		return entries[i].CorrectCount > entries[j].CorrectCount
	})
	for i := range entries {
		entries[i].Position = i + 1
	}
	return entries
}

// Helper methods

func (s *GameRoomService) getRoomStateFromRedis(matchID string) (*RoomState, error) {
	if s.Redis == nil {
		return nil, fmt.Errorf("room %s not found in memory and Redis is not configured", matchID)
	}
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
	if s.Redis == nil {
		return nil
	}
	ctx := context.Background()
	matchKey := fmt.Sprintf("match:%s", matchID)

	stateJSON, err := json.Marshal(state)
	if err != nil {
		return err
	}

	return s.Redis.Set(ctx, matchKey, stateJSON, time.Hour).Err()
}

func (s *GameRoomService) saveMatchToDB(matchID string, state *RoomState, winnerID int) int {
	matchType := state.MatchType
	if matchType == "" {
		matchType = "1v1"
	}

	query := `
		INSERT INTO matches (quiz_id, match_type, status, winner_id, room_code, host_id, club_id, completed_at)
		VALUES ($1, $2, 'completed', NULLIF($3, 0), NULLIF($4, ''), NULLIF($5, 0), $6, CURRENT_TIMESTAMP)
		RETURNING id
	`

	var dbMatchID int
	err := s.DB.QueryRow(query, state.QuizID, matchType, winnerID, state.RoomCode, state.HostID, state.ClubID).Scan(&dbMatchID)
	if err != nil {
		log.Printf("Failed to save match: %v", err)
		return 0
	}

	for _, player := range state.Players {
		if player.IsBot || player.UserID <= 0 {
			continue
		}
		var answersJSON []byte
		if len(player.AnswerLog) > 0 {
			answersJSON, _ = json.Marshal(player.AnswerLog)
		} else {
			answersJSON, _ = json.Marshal(player.Answered)
		}
		playerQuery := `
			INSERT INTO match_players (match_id, user_id, score, elo_delta, answers)
			VALUES ($1, $2, $3, $4, $5)
		`
		if _, err := s.DB.Exec(playerQuery, dbMatchID, player.UserID, player.Score, player.EloDelta, answersJSON); err != nil {
			log.Printf("Failed to save player %d: %v", player.UserID, err)
		}
	}

	log.Printf("Match %s saved to database (ID: %d)", matchID, dbMatchID)
	return dbMatchID
}
