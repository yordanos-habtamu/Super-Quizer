package game

import "math"

const (
	DefaultEloRating = 1000
	MinEloRating     = 100
	DefaultEloK      = 32
)

// CalculateEloDelta computes standard Elo rating changes for two players.
// scoreA is 1.0 if player A won, 0.5 for a draw, 0.0 if player A lost.
func CalculateEloDelta(ratingA, ratingB int, scoreA float64, kFactor int) (int, int) {
	if ratingA <= 0 {
		ratingA = DefaultEloRating
	}
	if ratingB <= 0 {
		ratingB = DefaultEloRating
	}
	if kFactor <= 0 {
		kFactor = DefaultEloK
	}

	expectedA := 1.0 / (1.0 + math.Pow(10.0, float64(ratingB-ratingA)/400.0))
	expectedB := 1.0 - expectedA
	scoreB := 1.0 - scoreA

	deltaA := int(math.Round(float64(kFactor) * (scoreA - expectedA)))
	deltaB := int(math.Round(float64(kFactor) * (scoreB - expectedB)))

	// Guarantee non-zero feedback on decisive outcomes
	if scoreA == 1.0 && deltaA < 1 {
		deltaA = 1
	}
	if scoreA == 0.0 && deltaB < 1 {
		deltaB = 1
	}

	return deltaA, deltaB
}

// EloTier maps an ELO rating to a competitive tier badge.
func EloTier(elo int) string {
	switch {
	case elo >= 1900:
		return "Legend"
	case elo >= 1700:
		return "Diamond"
	case elo >= 1500:
		return "Platinum"
	case elo >= 1300:
		return "Gold"
	case elo >= 1100:
		return "Silver"
	default:
		return "Bronze"
	}
}
