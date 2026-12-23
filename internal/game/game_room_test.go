package game

import (
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/yordanos-habtamu/quizapp/internal/quiz"
)

func newTestRoomService(matchID string, questions []quiz.Question) (*GameRoomService, *Hub, *Client, *Client) {
	hub := NewHub()
	go hub.Run()

	c1 := &Client{UserID: 1, RoomID: matchID, Send: make(chan []byte, 64), Hub: hub}
	c2 := &Client{UserID: 2, RoomID: matchID, Send: make(chan []byte, 64), Hub: hub}
	hub.Register <- c1
	hub.Register <- c2
	// Give hub loop a moment to register clients
	time.Sleep(20 * time.Millisecond)

	state := &RoomState{
		MatchID:         matchID,
		QuizID:          1,
		CurrentQuestion: 0,
		TotalQuestions:  len(questions),
		StartedAt:       time.Now().UTC(),
		QuestionStart:   time.Now().UTC(),
		TimeLimit:       15,
		Status:          "in_progress",
		Questions:       questions,
		Players: []RoomPlayer{
			{UserID: 1, Answered: map[int]int{}},
			{UserID: 2, Answered: map[int]int{}},
		},
	}

	svc := &GameRoomService{
		Hub:                 hub,
		GamificationService: &GamificationService{},
		QuestionDelay:       40 * time.Millisecond,
		activeRooms: map[string]*activeRoom{
			matchID: {
				state:       state,
				questionSeq: 1,
			},
		},
	}

	return svc, hub, c1, c2
}

func drainMessages(c *Client) []Message {
	var msgs []Message
	for {
		select {
		case raw, ok := <-c.Send:
			if !ok {
				return msgs
			}
			var m Message
			if json.Unmarshal(raw, &m) == nil {
				msgs = append(msgs, m)
			}
		default:
			return msgs
		}
	}
}

func TestReceiveAnswerRejectsDuplicatesAndOutOfBounds(t *testing.T) {
	questions := []quiz.Question{
		{ID: 1, Text: "2+2?", Options: []string{"3", "4"}, Correct: 1, Points: 10},
		{ID: 2, Text: "3+3?", Options: []string{"5", "6"}, Correct: 1, Points: 10},
	}
	svc, _, c1, _ := newTestRoomService("match_dup", questions)

	// Out-of-bounds answer should be rejected and produce an error message
	svc.ReceiveAnswer("match_dup", 1, 99)
	room := svc.activeRooms["match_dup"]
	room.mu.Lock()
	if room.state.Players[0].Score != 0 {
		t.Fatalf("expected 0 score after invalid index, got %d", room.state.Players[0].Score)
	}
	room.mu.Unlock()

	// Valid answer
	svc.ReceiveAnswer("match_dup", 1, 1)
	room.mu.Lock()
	scoreAfterFirst := room.state.Players[0].Score
	correctAfterFirst := room.state.Players[0].CorrectCount
	room.mu.Unlock()

	if scoreAfterFirst <= 0 || correctAfterFirst != 1 {
		t.Fatalf("expected positive score and 1 correct answer, got score=%d correct=%d", scoreAfterFirst, correctAfterFirst)
	}

	// Duplicate answer for same question must be ignored
	svc.ReceiveAnswer("match_dup", 1, 1)
	room.mu.Lock()
	if room.state.Players[0].Score != scoreAfterFirst || room.state.Players[0].CorrectCount != 1 {
		t.Fatalf("duplicate answer mutated score/correctCount: score=%d correct=%d", room.state.Players[0].Score, room.state.Players[0].CorrectCount)
	}
	room.mu.Unlock()

	// Drain channel to ensure error + answer_result were delivered cleanly
	msgs := drainMessages(c1)
	if len(msgs) < 2 {
		t.Fatalf("expected at least error + answer_result messages, got %d", len(msgs))
	}
}

func TestConcurrentAnswersAndEndMatchAccuracy(t *testing.T) {
	questions := []quiz.Question{
		{ID: 1, Text: "Q1", Options: []string{"A", "B"}, Correct: 1, Points: 10},
	}
	svc, hub, c1, _ := newTestRoomService("match_concurrent", questions)

	// Simulate both players answering simultaneously (player 1 correct, player 2 wrong)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		svc.ReceiveAnswer("match_concurrent", 1, 1)
	}()
	go func() {
		defer wg.Done()
		svc.ReceiveAnswer("match_concurrent", 2, 0)
	}()
	wg.Wait()

	// Wait for QuestionDelay + EndMatch
	time.Sleep(150 * time.Millisecond)

	// Verify match_complete payload received by player 1 has real accuracy and XP
	msgs := drainMessages(c1)
	var foundComplete bool
	for _, m := range msgs {
		if m.Type == MsgTypeMatchComplete {
			foundComplete = true
			var payload struct {
				WinnerID    int `json:"winner_id"`
				PlayerStats map[string]struct {
					XPEarned     int `json:"xp_earned"`
					CorrectCount int `json:"correct_count"`
					Accuracy     int `json:"accuracy"`
				} `json:"player_stats"`
			}
			if err := json.Unmarshal(m.Data, &payload); err != nil {
				t.Fatalf("failed to unmarshal match_complete: %v", err)
			}
			if payload.WinnerID != 1 {
				t.Fatalf("expected winner_id=1, got %d", payload.WinnerID)
			}
			if payload.PlayerStats["1"].CorrectCount != 1 || payload.PlayerStats["1"].Accuracy != 100 {
				t.Fatalf("unexpected stats for player 1: %+v", payload.PlayerStats["1"])
			}
			if payload.PlayerStats["2"].CorrectCount != 0 || payload.PlayerStats["2"].Accuracy != 0 {
				t.Fatalf("unexpected stats for player 2 (wrong answer must not count as correct): %+v", payload.PlayerStats["2"])
			}
		}
	}
	if !foundComplete {
		t.Fatalf("did not receive match_complete message")
	}

	// Verify RoomID was cleared on both clients (via thread-safe accessor)
	if r1, r2 := hub.GetClientRoom(1), hub.GetClientRoom(2); r1 != "" || r2 != "" {
		t.Fatalf("expected RoomID cleared after EndMatch, got c1=%q c2=%q", r1, r2)
	}
}

func TestHandlePlayerDisconnectForfeit(t *testing.T) {
	questions := []quiz.Question{
		{ID: 1, Text: "Q1", Options: []string{"A", "B"}, Correct: 1, Points: 10},
		{ID: 2, Text: "Q2", Options: []string{"A", "B"}, Correct: 0, Points: 10},
	}
	svc, _, c1, _ := newTestRoomService("match_forfeit", questions)

	// Player 2 disconnects -> Player 1 should win by forfeit
	svc.HandlePlayerDisconnect("match_forfeit", 2)

	msgs := drainMessages(c1)
	var sawDisconnect, sawComplete bool
	for _, m := range msgs {
		if m.Type == MsgTypePlayerDisconnected {
			sawDisconnect = true
		}
		if m.Type == MsgTypeMatchComplete {
			sawComplete = true
			var payload struct {
				WinnerID int  `json:"winner_id"`
				Forfeit  bool `json:"forfeit"`
			}
			if err := json.Unmarshal(m.Data, &payload); err != nil {
				t.Fatalf("failed to decode match_complete: %v", err)
			}
			if payload.WinnerID != 1 || !payload.Forfeit {
				t.Fatalf("expected winner=1 forfeit=true, got winner=%d forfeit=%v", payload.WinnerID, payload.Forfeit)
			}
		}
	}
	if !sawDisconnect || !sawComplete {
		t.Fatalf("expected both player_disconnected and match_complete, got disconnect=%v complete=%v", sawDisconnect, sawComplete)
	}
}
