package game

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/yordanos-habtamu/quizapp/internal/quiz"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

type Challenge struct {
	ID           string    `json:"challenge_id"`
	FromUserID   int       `json:"from_user_id"`
	FromUsername string    `json:"from_username"`
	ToUserID     int       `json:"to_user_id"`
	QuizID       int       `json:"quiz_id"`
	QuizTitle    string    `json:"quiz_title"`
	IsRematch    bool      `json:"is_rematch"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type ChallengeService struct {
	Hub             *Hub
	GameRoomService *GameRoomService
	QuizService     *quiz.QuizService
	UserService     *users.UserService

	mu         sync.Mutex
	challenges map[string]*Challenge
}

const challengeTTL = 45 * time.Second

func (s *ChallengeService) SendChallenge(fromUserID, toUserID, quizID int, isRematch bool) (*Challenge, error) {
	if fromUserID == toUserID {
		return nil, errors.New("cannot challenge yourself")
	}
	if toUserID <= 0 || quizID <= 0 {
		return nil, errors.New("invalid challenge target or quiz")
	}

	targetClient, online := s.Hub.GetClient(toUserID)
	if !online {
		return nil, errors.New("player is currently offline")
	}
	if s.Hub.GetClientRoom(toUserID) != "" {
		return nil, errors.New("player is currently in a match")
	}

	fromName := "Challenger"
	if s.UserService != nil {
		if u, err := s.UserService.GetPublicUserByID(fromUserID); err == nil && u.Username != "" {
			fromName = u.Username
		}
	}

	quizTitle := "Trivia Quiz"
	if s.QuizService != nil {
		if q, err := s.QuizService.GetQuizSummary(quizID); err == nil && q.Title != "" {
			quizTitle = q.Title
		}
	}

	ch := &Challenge{
		ID:           uuid.NewString(),
		FromUserID:   fromUserID,
		FromUsername: fromName,
		ToUserID:     toUserID,
		QuizID:       quizID,
		QuizTitle:    quizTitle,
		IsRematch:    isRematch,
		ExpiresAt:    time.Now().UTC().Add(challengeTTL),
	}

	s.mu.Lock()
	if s.challenges == nil {
		s.challenges = make(map[string]*Challenge)
	}
	s.challenges[ch.ID] = ch
	s.mu.Unlock()

	// Auto-expire challenge after TTL
	time.AfterFunc(challengeTTL, func() {
		s.mu.Lock()
		delete(s.challenges, ch.ID)
		s.mu.Unlock()
	})

	_ = targetClient.SendMessage(MsgTypeChallengeReceived, ch)
	if sender, ok := s.Hub.GetClient(fromUserID); ok {
		_ = sender.SendMessage(MsgTypeChallengeSent, ch)
	}

	return ch, nil
}

func (s *ChallengeService) AcceptChallenge(challengeID string, acceptorID int) (string, error) {
	s.mu.Lock()
	ch, ok := s.challenges[challengeID]
	if !ok || ch.ToUserID != acceptorID || time.Now().UTC().After(ch.ExpiresAt) {
		delete(s.challenges, challengeID)
		s.mu.Unlock()
		return "", errors.New("challenge expired or not found")
	}
	delete(s.challenges, challengeID)
	s.mu.Unlock()

	if _, online := s.Hub.GetClient(ch.FromUserID); !online {
		return "", errors.New("challenger is no longer online")
	}

	return s.GameRoomService.StartDirectMatch(ch.FromUserID, ch.ToUserID, ch.QuizID)
}

func (s *ChallengeService) DeclineChallenge(challengeID string, declinerID int) error {
	s.mu.Lock()
	ch, ok := s.challenges[challengeID]
	if !ok || ch.ToUserID != declinerID {
		s.mu.Unlock()
		return errors.New("challenge not found")
	}
	delete(s.challenges, challengeID)
	s.mu.Unlock()

	if sender, ok := s.Hub.GetClient(ch.FromUserID); ok {
		_ = sender.SendMessage(MsgTypeChallengeDeclined, map[string]interface{}{
			"challenge_id": challengeID,
			"message":      "Your match challenge was declined.",
		})
	}
	return nil
}
