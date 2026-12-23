package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/yordanos-habtamu/quizapp/internal/users"
)

// QueueEntry represents a player in the matchmaking queue
type QueueEntry struct {
	UserID   int       `json:"user_id"`
	QuizID   int       `json:"quiz_id"`
	Level    int       `json:"level"`
	Elo      int       `json:"elo,omitempty"`
	JoinedAt time.Time `json:"joined_at"`
}

// MatchmakingService handles player matching
type MatchmakingService struct {
	Redis           *redis.Client
	Hub             *Hub
	GameRoomService *GameRoomService
	UserService     *users.UserService

	mu sync.Mutex
}

const (
	activeQueuesKey    = "queues:active"
	queueKeyPrefix     = "queue:"
	userQueueKeyPrefix = "user:queue:"
	matchKeyPrefix     = "match:"
	queueTimeout       = 60 * time.Second
)

// JoinQueue adds a player to the matchmaking queue for a quiz
func (s *MatchmakingService) JoinQueue(userID int, quizID int, level int) error {
	return s.JoinQueueWithElo(userID, quizID, level, DefaultEloRating)
}

// JoinQueueWithElo adds a player to the matchmaking queue with their skill ELO rating
func (s *MatchmakingService) JoinQueueWithElo(userID int, quizID int, level int, elo int) error {
	if quizID <= 0 {
		return errors.New("invalid quiz_id")
	}

	ctx := context.Background()

	// Remove player from any previously joined queue first (prevents duplicate queuing)
	s.LeaveAllQueues(userID)

	if level < 1 {
		level = 1
	}
	if elo <= 0 {
		elo = DefaultEloRating
	}

	entry := QueueEntry{
		UserID:   userID,
		QuizID:   quizID,
		Level:    level,
		Elo:      elo,
		JoinedAt: time.Now().UTC(),
	}

	entryJSON, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	queueKey := fmt.Sprintf("%s%d", queueKeyPrefix, quizID)
	userQueueKey := fmt.Sprintf("%s%d", userQueueKeyPrefix, userID)

	pipe := s.Redis.Pipeline()
	pipe.RPush(ctx, queueKey, entryJSON)
	pipe.Expire(ctx, queueKey, queueTimeout*2)
	pipe.SAdd(ctx, activeQueuesKey, quizID)
	pipe.Set(ctx, userQueueKey, quizID, queueTimeout*2)
	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}

	log.Printf("User %d (level %d) joined queue for quiz %d", userID, level, quizID)

	// Try to find a match immediately
	go s.tryFindMatch(quizID)

	return nil
}

// LeaveQueue removes a player from a specific matchmaking queue
func (s *MatchmakingService) LeaveQueue(userID int, quizID int) error {
	ctx := context.Background()
	queueKey := fmt.Sprintf("%s%d", queueKeyPrefix, quizID)
	userQueueKey := fmt.Sprintf("%s%d", userQueueKeyPrefix, userID)

	entries, err := s.Redis.LRange(ctx, queueKey, 0, -1).Result()
	if err != nil {
		return err
	}

	removed := false
	for _, entryJSON := range entries {
		var entry QueueEntry
		if err := json.Unmarshal([]byte(entryJSON), &entry); err != nil {
			continue
		}
		if entry.UserID == userID {
			s.Redis.LRem(ctx, queueKey, 0, entryJSON)
			removed = true
		}
	}

	s.Redis.Del(ctx, userQueueKey)

	// Clean up active queue set if queue is now empty
	if length, err := s.Redis.LLen(ctx, queueKey).Result(); err == nil && length == 0 {
		s.Redis.SRem(ctx, activeQueuesKey, quizID)
	}

	if !removed {
		return errors.New("user not in queue")
	}

	log.Printf("User %d left queue for quiz %d", userID, quizID)
	return nil
}

// LeaveAllQueues removes a player from whichever queue they are currently in (O(1) lookup).
func (s *MatchmakingService) LeaveAllQueues(userID int) {
	if s.Redis == nil {
		return
	}
	ctx := context.Background()
	userQueueKey := fmt.Sprintf("%s%d", userQueueKeyPrefix, userID)

	quizIDStr, err := s.Redis.Get(ctx, userQueueKey).Result()
	if err != nil {
		return
	}

	quizID, err := strconv.Atoi(quizIDStr)
	if err != nil {
		s.Redis.Del(ctx, userQueueKey)
		return
	}

	_ = s.LeaveQueue(userID, quizID)
}

type queuedCandidate struct {
	entry QueueEntry
	raw   string
}

// areLevelsCompatible checks whether two queued players can be matched,
// using ELO range when available (or level diff fallback), widening over wait time.
func areLevelsCompatible(a, b QueueEntry, now time.Time) bool {
	waitA := now.Sub(a.JoinedAt).Seconds()
	waitB := now.Sub(b.JoinedAt).Seconds()
	maxWait := waitA
	if waitB > maxWait {
		maxWait = waitB
	}

	// After 20s waiting, match with any skill rating to prevent indefinite stalls
	if maxWait >= 20 {
		return true
	}

	if a.Elo > 0 && b.Elo > 0 {
		eloDiff := a.Elo - b.Elo
		if eloDiff < 0 {
			eloDiff = -eloDiff
		}
		allowedElo := 150 + int(maxWait/5)*100
		return eloDiff <= allowedElo
	}

	diff := a.Level - b.Level
	if diff < 0 {
		diff = -diff
	}
	allowedDiff := 2 + int(maxWait/5)*2
	return diff <= allowedDiff
}

// findBestPair scans all valid queue entries (avoiding head-of-line blocking)
// and returns indices (i, j) of the closest compatible pair.
func findBestPair(candidates []queuedCandidate, now time.Time) (int, int, bool) {
	bestI, bestJ := -1, -1
	bestDiff := int(^uint(0) >> 1) // max int

	for i := 0; i < len(candidates); i++ {
		for j := i + 1; j < len(candidates); j++ {
			if candidates[i].entry.UserID == candidates[j].entry.UserID {
				continue
			}
			if !areLevelsCompatible(candidates[i].entry, candidates[j].entry, now) {
				continue
			}
			diff := candidates[i].entry.Level - candidates[j].entry.Level
			if diff < 0 {
				diff = -diff
			}
			if diff < bestDiff {
				bestDiff = diff
				bestI, bestJ = i, j
			}
		}
	}

	return bestI, bestJ, bestI != -1
}

// tryFindMatch attempts to match compatible players in the queue
func (s *MatchmakingService) tryFindMatch(quizID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ctx := context.Background()
	queueKey := fmt.Sprintf("%s%d", queueKeyPrefix, quizID)

	rawEntries, err := s.Redis.LRange(ctx, queueKey, 0, -1).Result()
	if err != nil {
		return
	}
	if len(rawEntries) == 0 {
		s.Redis.SRem(ctx, activeQueuesKey, quizID)
		return
	}

	now := time.Now().UTC()
	seenUsers := make(map[int]bool)
	valid := make([]queuedCandidate, 0, len(rawEntries))

	for _, raw := range rawEntries {
		var entry QueueEntry
		if err := json.Unmarshal([]byte(raw), &entry); err != nil {
			s.Redis.LRem(ctx, queueKey, 1, raw)
			continue
		}

		// Expire stale entries
		if now.Sub(entry.JoinedAt) >= queueTimeout {
			s.Redis.LRem(ctx, queueKey, 1, raw)
			s.Redis.Del(ctx, fmt.Sprintf("%s%d", userQueueKeyPrefix, entry.UserID))
			log.Printf("Removed expired queue entry for user %d", entry.UserID)
			continue
		}

		// Deduplicate same user
		if seenUsers[entry.UserID] {
			s.Redis.LRem(ctx, queueKey, 1, raw)
			continue
		}

		// Drop entries whose WebSocket is no longer connected
		if s.Hub != nil {
			if _, connected := s.Hub.GetClient(entry.UserID); !connected {
				s.Redis.LRem(ctx, queueKey, 1, raw)
				s.Redis.Del(ctx, fmt.Sprintf("%s%d", userQueueKeyPrefix, entry.UserID))
				continue
			}
		}

		seenUsers[entry.UserID] = true
		valid = append(valid, queuedCandidate{entry: entry, raw: raw})
	}

	if len(valid) < 2 {
		if len(valid) == 0 {
			s.Redis.SRem(ctx, activeQueuesKey, quizID)
		} else if len(valid) == 1 && now.Sub(valid[0].entry.JoinedAt) >= 15*time.Second && s.Hub != nil {
			// Offer bot opponent fallback after 15s waiting alone in queue
			if client, ok := s.Hub.GetClient(valid[0].entry.UserID); ok {
				_ = client.SendMessage(MsgTypeBotMatchAvailable, map[string]interface{}{
					"quiz_id": quizID,
					"message": "No human opponent found yet — want to challenge QuizBot instead?",
				})
			}
		}
		return
	}

	i, j, found := findBestPair(valid, now)
	if !found {
		return
	}

	p1 := valid[i]
	p2 := valid[j]

	// Remove both matched players using their exact raw JSON strings
	pipe := s.Redis.Pipeline()
	pipe.LRem(ctx, queueKey, 1, p1.raw)
	pipe.LRem(ctx, queueKey, 1, p2.raw)
	pipe.Del(ctx, fmt.Sprintf("%s%d", userQueueKeyPrefix, p1.entry.UserID))
	pipe.Del(ctx, fmt.Sprintf("%s%d", userQueueKeyPrefix, p2.entry.UserID))
	_, _ = pipe.Exec(ctx)

	if length, err := s.Redis.LLen(ctx, queueKey).Result(); err == nil && length == 0 {
		s.Redis.SRem(ctx, activeQueuesKey, quizID)
	}

	matchID, err := s.CreateMatch(p1.entry.UserID, p2.entry.UserID, quizID)
	if err != nil {
		log.Printf("Failed to create match: %v", err)
		return
	}

	log.Printf("Match created: %s (Users: %d vs %d, Quiz: %d)", matchID, p1.entry.UserID, p2.entry.UserID, quizID)
}

// CreateMatch initializes a new match with a collision-free UUID
func (s *MatchmakingService) CreateMatch(player1ID, player2ID, quizID int) (string, error) {
	ctx := context.Background()

	matchID := fmt.Sprintf("match_%s", uuid.NewString())

	matchState := RoomState{
		MatchID: matchID,
		QuizID:  quizID,
		Players: []RoomPlayer{
			{UserID: player1ID, Score: 0, Answers: []int{}, AnswerTimes: []float64{}, Answered: map[int]int{}},
			{UserID: player2ID, Score: 0, Answers: []int{}, AnswerTimes: []float64{}, Answered: map[int]int{}},
		},
		CurrentQuestion: 0,
		Status:          "starting",
		StartedAt:       time.Now().UTC(),
	}

	stateJSON, err := json.Marshal(matchState)
	if err != nil {
		return "", err
	}

	matchKey := fmt.Sprintf("%s%s", matchKeyPrefix, matchID)
	if err := s.Redis.Set(ctx, matchKey, stateJSON, time.Hour).Err(); err != nil {
		return "", err
	}

	s.notifyMatchFound(player1ID, player2ID, matchID, quizID)

	if s.GameRoomService != nil {
		go func() {
			time.Sleep(1 * time.Second)
			if err := s.GameRoomService.StartMatch(matchID); err != nil {
				log.Printf("Failed to start match %s: %v", matchID, err)
			}
		}()
	}

	return matchID, nil
}

func (s *MatchmakingService) lookupUsername(userID int) string {
	if s.UserService == nil {
		return "Opponent"
	}
	u, err := s.UserService.GetPublicUserByID(userID)
	if err != nil || u.Username == "" {
		return "Opponent"
	}
	return u.Username
}

// notifyMatchFound sends match found notification to both players
func (s *MatchmakingService) notifyMatchFound(player1ID, player2ID int, matchID string, quizID int) {
	if s.Hub == nil {
		return
	}

	p1Name := s.lookupUsername(player1ID)
	p2Name := s.lookupUsername(player2ID)

	if client1, ok := s.Hub.GetClient(player1ID); ok {
		s.Hub.SetClientRoom(player1ID, matchID)
		_ = client1.SendMessage(MsgTypeMatchFound, map[string]interface{}{
			"match_id":          matchID,
			"quiz_id":           quizID,
			"opponent_id":       player2ID,
			"opponent_username": p2Name,
		})
	}

	if client2, ok := s.Hub.GetClient(player2ID); ok {
		s.Hub.SetClientRoom(player2ID, matchID)
		_ = client2.SendMessage(MsgTypeMatchFound, map[string]interface{}{
			"match_id":          matchID,
			"quiz_id":           quizID,
			"opponent_id":       player1ID,
			"opponent_username": p1Name,
		})
	}
}

// StartMatchmakingWorker starts a background worker to process only active queues
func (s *MatchmakingService) StartMatchmakingWorker() {
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			ctx := context.Background()
			members, err := s.Redis.SMembers(ctx, activeQueuesKey).Result()
			if err != nil {
				continue
			}
			for _, m := range members {
				quizID, err := strconv.Atoi(m)
				if err != nil {
					continue
				}
				s.tryFindMatch(quizID)
			}
		}
	}()

	log.Println("Matchmaking worker started")
}

// QueueSnapshot summarizes players currently waiting in a quiz matchmaking queue.
type QueueSnapshot struct {
	QuizID        int    `json:"quiz_id"`
	QuizTitle     string `json:"quiz_title,omitempty"`
	WaitingCount  int    `json:"waiting_count"`
	OldestWaitSec int    `json:"oldest_wait_sec"`
}

// ListActiveQueues inspects Redis for all non-empty matchmaking queues.
func (s *MatchmakingService) ListActiveQueues() []QueueSnapshot {
	if s.Redis == nil {
		return []QueueSnapshot{}
	}
	ctx := context.Background()
	members, err := s.Redis.SMembers(ctx, activeQueuesKey).Result()
	if err != nil {
		return []QueueSnapshot{}
	}

	now := time.Now().UTC()
	snapshots := make([]QueueSnapshot, 0, len(members))
	for _, m := range members {
		quizID, err := strconv.Atoi(m)
		if err != nil {
			continue
		}
		queueKey := fmt.Sprintf("%s%d", queueKeyPrefix, quizID)
		items, err := s.Redis.LRange(ctx, queueKey, 0, -1).Result()
		if err != nil || len(items) == 0 {
			continue
		}
		oldestWait := 0
		for _, raw := range items {
			var entry QueueEntry
			if json.Unmarshal([]byte(raw), &entry) == nil && !entry.JoinedAt.IsZero() {
				wait := int(now.Sub(entry.JoinedAt).Seconds())
				if wait > oldestWait {
					oldestWait = wait
				}
			}
		}
		snapshots = append(snapshots, QueueSnapshot{
			QuizID:        quizID,
			WaitingCount:  len(items),
			OldestWaitSec: oldestWait,
		})
	}
	return snapshots
}
