package llm

import "testing"

func TestParseQuizDraftJSON(t *testing.T) {
	// Wrapped in markdown fences as LLMs sometimes return
	raw := "```json\n" + `{
		"title": "Solar System Basics",
		"description": "Explore our neighborhood",
		"category": "Science",
		"difficulty": "easy",
		"questions": [
			{"text": "Closest planet to the Sun?", "options": ["Venus", "Mercury", "Mars", "Earth"], "correct": 1, "points": 10},
			{"text": "Largest planet?", "options": ["Saturn", "Jupiter", "Neptune", "Uranus"], "correct": 1, "points": 15}
		]
	}` + "\n```"

	draft, err := ParseQuizDraftJSON(raw, "Planets", "Science", "medium")
	if err != nil {
		t.Fatalf("ParseQuizDraftJSON failed: %v", err)
	}
	if draft.Title != "Solar System Basics" || len(draft.Questions) != 2 {
		t.Fatalf("unexpected draft: %+v", draft)
	}
	if draft.Questions[0].Correct != 1 || draft.Questions[1].Points != 15 {
		t.Fatalf("unexpected question parsing: %+v", draft.Questions)
	}

	if _, err := ParseQuizDraftJSON("not json at all", "Topic", "Science", "easy"); err == nil {
		t.Fatalf("expected error on invalid JSON")
	}
}

func TestDefaultGeminiModel(t *testing.T) {
	if got := DefaultModelFor("gemini"); got != "gemini-3.8-flash" {
		t.Fatalf("expected gemini default model to be gemini-3.8-flash, got %q", got)
	}
	chain := buildGeminiModelChain("gemini-3.6-flash")
	if len(chain) < 3 || chain[0] != "gemini-3.6-flash" || chain[1] != "gemini-3.8-flash" {
		t.Fatalf("unexpected gemini fallback chain: %v", chain)
	}
}
