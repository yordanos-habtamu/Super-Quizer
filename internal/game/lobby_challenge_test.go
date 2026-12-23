package game

import (
	"testing"
	"time"

	"github.com/yordanos-habtamu/quizapp/internal/quiz"
)

func TestLobbyLifecycleAndHostTransfer(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	c1 := &Client{UserID: 10, Send: make(chan []byte, 32), Hub: hub}
	c2 := &Client{UserID: 20, Send: make(chan []byte, 32), Hub: hub}
	c3 := &Client{UserID: 30, Send: make(chan []byte, 32), Hub: hub}
	hub.Register <- c1
	hub.Register <- c2
	hub.Register <- c3
	time.Sleep(20 * time.Millisecond)

	lobbySvc := &LobbyService{Hub: hub}

	lobby, err := lobbySvc.CreateLobby(10, 1, nil)
	if err != nil {
		t.Fatalf("CreateLobby failed: %v", err)
	}
	if len(lobby.Code) != 6 || lobby.HostID != 10 {
		t.Fatalf("unexpected lobby: %+v", lobby)
	}

	lobby, err = lobbySvc.JoinLobby(lobby.Code, 20)
	if err != nil || len(lobby.Players) != 2 {
		t.Fatalf("JoinLobby failed: %v %+v", err, lobby)
	}

	lobby, err = lobbySvc.JoinLobby(lobby.Code, 30)
	if err != nil || len(lobby.Players) != 3 {
		t.Fatalf("JoinLobby 3rd player failed: %v", err)
	}

	// Non-host cannot start
	if _, err := lobbySvc.StartLobby(lobby.Code, 20); err == nil {
		t.Fatalf("expected non-host StartLobby to fail")
	}

	// Host leaves -> user 20 becomes new host
	lobbySvc.LeaveLobby(lobby.Code, 10)
	lobby, err = lobbySvc.SetReady(lobby.Code, 30, true)
	if err != nil {
		t.Fatalf("SetReady failed: %v", err)
	}
	if lobby.HostID != 20 || len(lobby.Players) != 2 {
		t.Fatalf("expected host transfer to user 20 with 2 players, got host=%d len=%d", lobby.HostID, len(lobby.Players))
	}
}

func TestRejoinMatchCancelsDisconnectGrace(t *testing.T) {
	questions := []quiz.Question{
		{ID: 1, Text: "Q1", Options: []string{"A", "B"}, Correct: 0, Points: 10},
	}
	svc, hub, c1, _ := newTestRoomService("match_rejoin", questions)
	svc.DisconnectGrace = 120 * time.Millisecond

	// Simulate socket disconnect -> starts grace timer
	svc.HandleSocketDisconnect("match_rejoin", 1)

	// Rejoin before grace expires
	time.Sleep(30 * time.Millisecond)
	if err := svc.RejoinMatch("match_rejoin", 1); err != nil {
		t.Fatalf("RejoinMatch failed: %v", err)
	}

	// Wait past original grace period; match must NOT have been forfeited
	time.Sleep(150 * time.Millisecond)

	summary, active := svc.GetActiveMatchForUser(1)
	if !active || summary.MatchID != "match_rejoin" {
		t.Fatalf("expected match_rejoin to remain active after rejoin, got active=%v summary=%+v", active, summary)
	}
	if hub.GetClientRoom(1) != "match_rejoin" {
		t.Fatalf("expected hub room reattached, got %q", hub.GetClientRoom(1))
	}

	msgs := drainMessages(c1)
	var sawSync bool
	for _, m := range msgs {
		if m.Type == MsgTypeMatchStateSync {
			sawSync = true
		}
	}
	if !sawSync {
		t.Fatalf("expected match_state_sync message on rejoin")
	}
}
