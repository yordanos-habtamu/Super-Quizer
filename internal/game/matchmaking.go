package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

// QueueEntry represents a player in the matchmaking queue
type QueueEntry struct {
	UserID   int       `json:"user_id"`
	QuizID   int       `json:"quiz_id"`
	Level    int       `json:"level"`
	JoinedAt time.Time `json:"joined_at"`
}

// MatchmakingService handles player matching
type MatchmakingService struct {
	Redis           *redis.Client
	Hub             *Hub
	GameRoomService *GameRoomService
}

const (
	queueKeyPrefix = "queue:"
	matchKeyPrefix = "match:"
	queueTimeout   = 30 * time.Second
)

// JoinQueue adds a player to the matchmaking queue
func (s *MatchmakingService) JoinQueue(userID int, quizID int, level int) error {
	ctx := context.Background()

	entry := QueueEntry{
		UserID:   userID,
		QuizID:   quizID,
		Level:    level,
		JoinedAt: time.Now(),
	}

	entryJSON, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	queueKey := fmt.Sprintf("%s%d", queueKeyPrefix, quizID)

	// Add to queue
	err = s.Redis.RPush(ctx, queueKey, entryJSON).Err()
	if err != nil {
		return err
	}

	// Set expiration on the queue key (30 seconds)
	// This prevents stale entries from accumulating
	s.Redis.Expire(ctx, queueKey, 30*time.Second)

	log.Printf("User %d joined queue for quiz %d", userID, quizID)

	// Try to find a match immediately
	go s.tryFindMatch(quizID)

	return nil
}

// LeaveQueue removes a player from the matchmaking queue
func (s *MatchmakingService) LeaveQueue(userID int, quizID int) error {
	ctx := context.Background()
	queueKey := fmt.Sprintf("%s%d", queueKeyPrefix, quizID)

	// Get all entries and remove the matching one
	entries, err := s.Redis.LRange(ctx, queueKey, 0, -1).Result()
	if err != nil {
		return err
	}

	for _, entryJSON := range entries {
		var entry QueueEntry
		if err := json.Unmarshal([]byte(entryJSON), &entry); err != nil {
			continue
		}

		if entry.UserID == userID {
			s.Redis.LRem(ctx, queueKey, 1, entryJSON)
			log.Printf("User %d left queue for quiz %d", userID, quizID)
			return nil
		}
	}

	return errors.New("user not in queue")
}

// tryFindMatch attempts to match players in the queue
func (s *MatchmakingService) tryFindMatch(quizID int) {
	ctx := context.Background()
	queueKey := fmt.Sprintf("%s%d", queueKeyPrefix, quizID)

	// Get at least 2 players
	entries, err := s.Redis.LRange(ctx, queueKey, 0, -1).Result()
	if err != nil || len(entries) < 2 {
		return
	}

	// Filter out expired entries (older than 30 seconds)
	var validEntries []QueueEntry
	now := time.Now()
	for _, entryJSON := range entries {
		var entry QueueEntry
		if err := json.Unmarshal([]byte(entryJSON), &entry); err != nil {
			continue
		}

		// Check if entry is still valid (within 30 seconds)
		if now.Sub(entry.JoinedAt) < 30*time.Second {
			validEntries = append(validEntries, entry)
		} else {
			// Remove expired entry
			s.Redis.LRem(ctx, queueKey, 1, entryJSON)
			log.Printf("Removed expired queue entry for user %d", entry.UserID)
		}
	}

	if len(validEntries) < 2 {
		return // Not enough valid players
	}

	player1 := validEntries[0]
	player2 := validEntries[1]

	// Prevent matching user with themselves
	if player1.UserID == player2.UserID {
		log.Printf("Skipping match: same user (%d) in queue twice", player1.UserID)
		// Remove the duplicate entry
		// To remove the specific duplicate, we need its JSON representation
		player2JSON, _ := json.Marshal(player2)
		s.Redis.LRem(ctx, queueKey, 1, player2JSON)
		return
	}

	// Check level compatibility (±2 levels)
	levelDiff := player1.Level - player2.Level
	if levelDiff < 0 {
		levelDiff = -levelDiff
	}
	if levelDiff > 2 {
		// Not a good match, try again later
		return
	}

	// Remove both players from queue
	player1JSON, _ := json.Marshal(player1)
	player2JSON, _ := json.Marshal(player2)
	s.Redis.LRem(ctx, queueKey, 1, player1JSON)
	s.Redis.LRem(ctx, queueKey, 1, player2JSON)

	// Create match
	matchID, err := s.CreateMatch(player1.UserID, player2.UserID, quizID)
	if err != nil {
		log.Printf("Failed to create match: %v", err)
		return
	}

	log.Printf("Match created: %s (Users: %d vs %d)", matchID, player1.UserID, player2.UserID)
}

// CreateMatch initializes a new match
func (s *MatchmakingService) CreateMatch(player1ID, player2ID, quizID int) (string, error) {
	ctx := context.Background()

	// Generate match ID (timestamp-based for simplicity)
	matchID := fmt.Sprintf("match_%d_%d", time.Now().Unix(), quizID)

	// Initial match state
	matchState := map[string]interface{}{
		"match_id": matchID,
		"quiz_id":  quizID,
		"players": []map[string]interface{}{
			{"user_id": player1ID, "score": 0, "answers": []int{}},
			{"user_id": player2ID, "score": 0, "answers": []int{}},
		},
		"current_question": 0,
		"status":           "starting",
		"created_at":       time.Now(),
	}

	stateJSON, err := json.Marshal(matchState)
	if err != nil {
		return "", err
	}

	// Store in Redis with 1 hour TTL
	matchKey := fmt.Sprintf("%s%s", matchKeyPrefix, matchID)
	err = s.Redis.Set(ctx, matchKey, stateJSON, time.Hour).Err()
	if err != nil {
		return "", err
	}

	// Notify both players via WebSocket
	s.notifyMatchFound(player1ID, player2ID, matchID, quizID)

	// Start the match (send first question)
	if s.GameRoomService != nil {
		go func() {
			// Small delay to ensure clients receive match_found first
			time.Sleep(1 * time.Second)
			err := s.GameRoomService.StartMatch(matchID)
			if err != nil {
				log.Printf("Failed to start match %s: %v", matchID, err)
			}
		}()
	}

	return matchID, nil
}

// notifyMatchFound sends match found notification to both players
func (s *MatchmakingService) notifyMatchFound(player1ID, player2ID int, matchID string, quizID int) {
	// Notify player 1
	if client1, ok := s.Hub.GetClient(player1ID); ok {
		client1.RoomID = matchID
		client1.SendMessage(MsgTypeMatchFound, map[string]interface{}{
			"match_id":    matchID,
			"quiz_id":     quizID,
			"opponent_id": player2ID,
		})
	}

	// Notify player 2
	if client2, ok := s.Hub.GetClient(player2ID); ok {
		client2.RoomID = matchID
		client2.SendMessage(MsgTypeMatchFound, map[string]interface{}{
			"match_id":    matchID,
			"quiz_id":     quizID,
			"opponent_id": player1ID,
		})
	}
}

// StartMatchmakingWorker starts a background worker to process the queue
func (s *MatchmakingService) StartMatchmakingWorker() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			// Try to match players for different quizzes
			// In a real system, you'd track active quiz IDs
			for quizID := 1; quizID <= 100; quizID++ {
				s.tryFindMatch(quizID)
			}
		}
	}()

	log.Println("Matchmaking worker started")
}
