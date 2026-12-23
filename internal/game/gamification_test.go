package game

import "testing"

func TestEvaluateCondition(t *testing.T) {
	snap := UserAchievementSnapshot{
		Wins:             3,
		LongestWinStreak: 5,
		QuizzesCreated:   1,
		FriendsCount:     9,
		ClubsCreated:     1,
		CorrectAnswers:   105,
		MatchDurationSec: 25,
		PerfectQuiz:      true,
	}

	cases := []struct {
		name string
		cond UnlockCondition
		want bool
	}{
		{"wins met", UnlockCondition{Metric: "wins", Target: 1}, true},
		{"wins not met", UnlockCondition{Metric: "wins", Target: 5}, false},
		{"streak met", UnlockCondition{Metric: "win_streak", Target: 5}, true},
		{"quiz creator met", UnlockCondition{Metric: "quizzes_created", Target: 1}, true},
		{"friends not met", UnlockCondition{Metric: "friends_count", Target: 10}, false},
		{"club founder met", UnlockCondition{Metric: "clubs_created", Target: 1}, true},
		{"correct answers met", UnlockCondition{Metric: "correct_answers", Target: 100}, true},
		{"speed demon met", UnlockCondition{Metric: "fast_match_seconds", Target: 30}, true},
		{"speed demon too slow", UnlockCondition{Metric: "fast_match_seconds", Target: 20}, false},
		{"perfect score met", UnlockCondition{Metric: "perfect_quiz", Target: 1}, true},
		{"unknown metric", UnlockCondition{Metric: "invalid", Target: 1}, false},
		{"zero target", UnlockCondition{Metric: "wins", Target: 0}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := EvaluateCondition(tc.cond, snap); got != tc.want {
				t.Fatalf("EvaluateCondition(%+v) = %v, want %v", tc.cond, got, tc.want)
			}
		})
	}
}
