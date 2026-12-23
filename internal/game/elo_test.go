package game

import "testing"

func TestCalculateEloDelta(t *testing.T) {
	// Equal rating win -> +16 / -16 with K=32
	dA, dB := CalculateEloDelta(1000, 1000, 1.0, 32)
	if dA != 16 || dB != -16 {
		t.Fatalf("equal win: got (%d, %d), want (16, -16)", dA, dB)
	}

	// Equal rating draw -> 0 / 0
	dA, dB = CalculateEloDelta(1200, 1200, 0.5, 32)
	if dA != 0 || dB != 0 {
		t.Fatalf("equal draw: got (%d, %d), want (0, 0)", dA, dB)
	}

	// Underdog win -> larger gain (> 16)
	dA, dB = CalculateEloDelta(1000, 1400, 1.0, 32)
	if dA <= 20 || dB >= -20 {
		t.Fatalf("underdog win expected big swing, got (%d, %d)", dA, dB)
	}
}

func TestEloTier(t *testing.T) {
	cases := []struct {
		elo  int
		want string
	}{
		{900, "Bronze"},
		{1100, "Silver"},
		{1350, "Gold"},
		{1550, "Platinum"},
		{1750, "Diamond"},
		{2000, "Legend"},
	}
	for _, tc := range cases {
		if got := EloTier(tc.elo); got != tc.want {
			t.Fatalf("EloTier(%d) = %q, want %q", tc.elo, got, tc.want)
		}
	}
}
