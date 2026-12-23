package game

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"

	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

const maxLobbyPlayers = 20

type LobbyPlayer struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
	Ready    bool   `json:"ready"`
	IsHost   bool   `json:"is_host"`
}

type Lobby struct {
	Code       string        `json:"code"`
	HostID     int           `json:"host_id"`
	QuizID     int           `json:"quiz_id"`
	QuizTitle  string        `json:"quiz_title"`
	ClubID     *int          `json:"club_id,omitempty"`
	MaxPlayers int           `json:"max_players"`
	Status     string        `json:"status"` // waiting, started
	Players    []LobbyPlayer `json:"players"`
}

type LobbyService struct {
	Hub             *Hub
	GameRoomService *GameRoomService
	QuizService     *quiz.QuizService
	UserService     *users.UserService

	mu          sync.Mutex
	lobbies     map[string]*Lobby
	userLobbies map[int]string // userID -> lobby code
}

func generateRoomCode() string {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "QUIZ01"
	}
	return strings.ToUpper(hex.EncodeToString(b))
}

func (s *LobbyService) lookupPlayer(userID int, isHost bool) LobbyPlayer {
	p := LobbyPlayer{
		UserID:   userID,
		Username: "Player",
		Ready:    isHost,
		IsHost:   isHost,
	}
	if s.UserService != nil {
		if u, err := s.UserService.GetPublicUserByID(userID); err == nil {
			p.Username = u.Username
			p.Avatar = u.Avatar
		}
	}
	return p
}

func (s *LobbyService) CreateLobby(hostID, quizID int, clubID *int) (*Lobby, error) {
	if quizID <= 0 {
		return nil, errors.New("valid quiz_id is required")
	}

	// Leave any existing lobby first
	s.HandleUserDisconnect(hostID)

	quizTitle := "Trivia Quiz"
	if s.QuizService != nil {
		q, err := s.QuizService.GetQuizSummary(quizID)
		if err != nil {
			return nil, errors.New("quiz not found")
		}
		quizTitle = q.Title
	}

	s.mu.Lock()
	if s.lobbies == nil {
		s.lobbies = make(map[string]*Lobby)
		s.userLobbies = make(map[int]string)
	}

	code := generateRoomCode()
	for _, exists := s.lobbies[code]; exists; _, exists = s.lobbies[code] {
		code = generateRoomCode()
	}

	lobby := &Lobby{
		Code:       code,
		HostID:     hostID,
		QuizID:     quizID,
		QuizTitle:  quizTitle,
		ClubID:     clubID,
		MaxPlayers: maxLobbyPlayers,
		Status:     "waiting",
		Players:    []LobbyPlayer{s.lookupPlayer(hostID, true)},
	}

	s.lobbies[code] = lobby
	s.userLobbies[hostID] = code
	snapshot := cloneLobby(lobby)
	s.mu.Unlock()

	s.broadcastLobby(snapshot)
	return snapshot, nil
}

func (s *LobbyService) JoinLobby(code string, userID int) (*Lobby, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, errors.New("room code is required")
	}

	s.mu.Lock()
	lobby, ok := s.lobbies[code]
	if !ok || lobby.Status != "waiting" {
		s.mu.Unlock()
		return nil, errors.New("party room not found or already started")
	}

	// Check if already in this lobby
	for _, p := range lobby.Players {
		if p.UserID == userID {
			snapshot := cloneLobby(lobby)
			s.mu.Unlock()
			s.broadcastLobby(snapshot)
			return snapshot, nil
		}
	}

	if len(lobby.Players) >= lobby.MaxPlayers {
		s.mu.Unlock()
		return nil, errors.New("party room is full")
	}

	// Remove from any previous lobby
	if oldCode, hadOld := s.userLobbies[userID]; hadOld && oldCode != code {
		s.removePlayerLocked(oldCode, userID)
	}

	lobby.Players = append(lobby.Players, s.lookupPlayer(userID, false))
	s.userLobbies[userID] = code
	snapshot := cloneLobby(lobby)
	s.mu.Unlock()

	s.broadcastLobby(snapshot)
	return snapshot, nil
}

func (s *LobbyService) SetReady(code string, userID int, ready bool) (*Lobby, error) {
	code = strings.ToUpper(strings.TrimSpace(code))

	s.mu.Lock()
	lobby, ok := s.lobbies[code]
	if !ok {
		s.mu.Unlock()
		return nil, errors.New("party room not found")
	}
	found := false
	for i := range lobby.Players {
		if lobby.Players[i].UserID == userID {
			lobby.Players[i].Ready = ready
			found = true
			break
		}
	}
	if !found {
		s.mu.Unlock()
		return nil, errors.New("not in this party room")
	}
	snapshot := cloneLobby(lobby)
	s.mu.Unlock()

	s.broadcastLobby(snapshot)
	return snapshot, nil
}

func (s *LobbyService) LeaveLobby(code string, userID int) {
	code = strings.ToUpper(strings.TrimSpace(code))
	s.mu.Lock()
	snapshot := s.removePlayerLocked(code, userID)
	s.mu.Unlock()

	if snapshot != nil {
		s.broadcastLobby(snapshot)
	}
}

func (s *LobbyService) HandleUserDisconnect(userID int) {
	s.mu.Lock()
	code, ok := s.userLobbies[userID]
	if !ok {
		s.mu.Unlock()
		return
	}
	snapshot := s.removePlayerLocked(code, userID)
	s.mu.Unlock()

	if snapshot != nil {
		s.broadcastLobby(snapshot)
	}
}

func (s *LobbyService) removePlayerLocked(code string, userID int) *Lobby {
	lobby, ok := s.lobbies[code]
	if !ok {
		delete(s.userLobbies, userID)
		return nil
	}

	filtered := make([]LobbyPlayer, 0, len(lobby.Players))
	for _, p := range lobby.Players {
		if p.UserID != userID {
			filtered = append(filtered, p)
		}
	}
	delete(s.userLobbies, userID)

	if len(filtered) == 0 {
		delete(s.lobbies, code)
		return nil
	}

	// Transfer host if host left
	if lobby.HostID == userID {
		filtered[0].IsHost = true
		filtered[0].Ready = true
		lobby.HostID = filtered[0].UserID
	}
	lobby.Players = filtered
	return cloneLobby(lobby)
}

func (s *LobbyService) StartLobby(code string, actorID int) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))

	s.mu.Lock()
	lobby, ok := s.lobbies[code]
	if !ok || lobby.Status != "waiting" {
		s.mu.Unlock()
		return "", errors.New("party room not found or already started")
	}
	if lobby.HostID != actorID {
		s.mu.Unlock()
		return "", errors.New("only the room host can start the match")
	}
	if len(lobby.Players) < 2 {
		s.mu.Unlock()
		return "", errors.New("at least 2 players are required to start a party match")
	}

	lobby.Status = "started"
	playersCopy := append([]LobbyPlayer(nil), lobby.Players...)
	quizID := lobby.QuizID
	hostID := lobby.HostID
	clubID := lobby.ClubID
	for _, p := range lobby.Players {
		delete(s.userLobbies, p.UserID)
	}
	delete(s.lobbies, code)
	s.mu.Unlock()

	return s.GameRoomService.StartGroupMatch(hostID, quizID, code, clubID, playersCopy)
}

func (s *LobbyService) broadcastLobby(lobby *Lobby) {
	if s.Hub == nil || lobby == nil {
		return
	}
	for _, p := range lobby.Players {
		if client, ok := s.Hub.GetClient(p.UserID); ok {
			_ = client.SendMessage(MsgTypeRoomUpdated, lobby)
		}
	}
}

func cloneLobby(l *Lobby) *Lobby {
	cp := *l
	cp.Players = append([]LobbyPlayer(nil), l.Players...)
	return &cp
}

// ListActiveLobbies returns cloned snapshots of all open party rooms waiting to start.
func (s *LobbyService) ListActiveLobbies() []Lobby {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]Lobby, 0, len(s.lobbies))
	for _, l := range s.lobbies {
		if l != nil && l.Status == "waiting" {
			result = append(result, *cloneLobby(l))
		}
	}
	return result
}
