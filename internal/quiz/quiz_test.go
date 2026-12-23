package quiz

import (
	"errors"
	"testing"
)

func TestValidateQuestions(t *testing.T) {
	valid, err := ValidateQuestions([]Question{
		{Text: "  Capital of Japan? ", Options: []string{"Osaka", "Tokyo"}, Correct: 1, Points: 0},
	})
	if err != nil {
		t.Fatalf("expected valid question, got error: %v", err)
	}
	if valid[0].Points != 10 {
		t.Fatalf("expected default points=10 when <=0, got %d", valid[0].Points)
	}
	if valid[0].Text != "Capital of Japan?" {
		t.Fatalf("expected trimmed text, got %q", valid[0].Text)
	}

	cases := []struct {
		name      string
		questions []Question
	}{
		{"empty slice", nil},
		{"empty text", []Question{{Text: "   ", Options: []string{"A", "B"}, Correct: 0}}},
		{"too few options", []Question{{Text: "Q", Options: []string{"Only one"}, Correct: 0}}},
		{"correct out of bounds", []Question{{Text: "Q", Options: []string{"A", "B"}, Correct: 2}}},
		{"negative correct", []Question{{Text: "Q", Options: []string{"A", "B"}, Correct: -1}}},
		{"blank option", []Question{{Text: "Q", Options: []string{"A", "  "}, Correct: 0}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateQuestions(tc.questions)
			if !errors.Is(err, ErrInvalidQuiz) {
				t.Fatalf("expected ErrInvalidQuiz for %s, got %v", tc.name, err)
			}
		})
	}
}
