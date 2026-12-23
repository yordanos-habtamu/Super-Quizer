package game

import (
	"testing"
	"time"
)

func TestFindBestPairAvoidsHeadOfLineBlocking(t *testing.T) {
	now := time.Now().UTC()
	candidates := []queuedCandidate{
		{entry: QueueEntry{UserID: 1, QuizID: 150, Level: 1, JoinedAt: now}},
		{entry: QueueEntry{UserID: 2, QuizID: 150, Level: 25, JoinedAt: now}},
		{entry: QueueEntry{UserID: 3, QuizID: 150, Level: 2, JoinedAt: now}},
	}

	i, j, found := findBestPair(candidates, now)
	if !found {
		t.Fatalf("expected compatible pair (user 1 and user 3) to match despite user 2 in between")
	}
	if candidates[i].entry.UserID != 1 || candidates[j].entry.UserID != 3 {
		t.Fatalf("expected users 1 and 3, got %d and %d", candidates[i].entry.UserID, candidates[j].entry.UserID)
	}
}

func TestAreLevelsCompatibleWidensOverWaitTime(t *testing.T) {
	now := time.Now().UTC()
	p1 := QueueEntry{UserID: 1, Level: 1, JoinedAt: now}
	p2 := QueueEntry{UserID: 2, Level: 6, JoinedAt: now}

	// Immediately joined: diff 5 > 2 -> incompatible
	if areLevelsCompatible(p1, p2, now) {
		t.Fatalf("expected diff 5 to be incompatible at 0s wait")
	}

	// After 10s wait: allowed diff = 2 + (10/5)*2 = 6 -> compatible
	p1.JoinedAt = now.Add(-10 * time.Second)
	if !areLevelsCompatible(p1, p2, now) {
		t.Fatalf("expected diff 5 to become compatible after 10s wait")
	}

	// After 20s wait: any level diff is compatible
	p3 := QueueEntry{UserID: 3, Level: 50, JoinedAt: now}
	p1.JoinedAt = now.Add(-21 * time.Second)
	if !areLevelsCompatible(p1, p3, now) {
		t.Fatalf("expected any level diff to match after 20s wait")
	}
}
