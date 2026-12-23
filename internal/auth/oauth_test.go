package auth

import (
	"net/url"
	"strings"
	"testing"
)

func TestBuildOAuthAuthURL_GoogleAndFacebook(t *testing.T) {
	googleURL, err := BuildOAuthAuthURL("google", "g-client-123", "http://localhost:5173/api/v1/auth/oauth/google/callback", "state-abc")
	if err != nil {
		t.Fatalf("expected google auth URL, got error: %v", err)
	}
	parsedG, err := url.Parse(googleURL)
	if err != nil {
		t.Fatalf("failed parsing google URL: %v", err)
	}
	if parsedG.Host != "accounts.google.com" {
		t.Fatalf("unexpected google host: %s", parsedG.Host)
	}
	if parsedG.Query().Get("client_id") != "g-client-123" || parsedG.Query().Get("state") != "state-abc" {
		t.Fatalf("missing google query parameters: %s", googleURL)
	}
	if !strings.Contains(parsedG.Query().Get("scope"), "email") {
		t.Fatalf("expected email scope in google URL, got %q", parsedG.Query().Get("scope"))
	}

	fbURL, err := BuildOAuthAuthURL("facebook", "fb-app-456", "http://localhost:5173/api/v1/auth/oauth/facebook/callback", "state-xyz")
	if err != nil {
		t.Fatalf("expected facebook auth URL, got error: %v", err)
	}
	parsedFB, err := url.Parse(fbURL)
	if err != nil {
		t.Fatalf("failed parsing facebook URL: %v", err)
	}
	if parsedFB.Host != "www.facebook.com" {
		t.Fatalf("unexpected facebook host: %s", parsedFB.Host)
	}
	if parsedFB.Query().Get("client_id") != "fb-app-456" || parsedFB.Query().Get("state") != "state-xyz" {
		t.Fatalf("missing facebook query parameters: %s", fbURL)
	}

	if _, err := BuildOAuthAuthURL("unknown", "x", "y", "z"); err == nil {
		t.Fatalf("expected error for unsupported provider")
	}
}

func TestSanitizeOAuthUsername(t *testing.T) {
	got := sanitizeOAuthUsername("Selam Tesfaye!", "selam@example.com")
	if got != "Selam_Tesfaye" {
		t.Fatalf("expected Selam_Tesfaye, got %q", got)
	}

	fallback := sanitizeOAuthUsername("", "quiz.fan@example.com")
	if fallback != "quiz.fan" {
		t.Fatalf("expected quiz.fan, got %q", fallback)
	}

	short := sanitizeOAuthUsername("a", "")
	if !strings.HasPrefix(short, "player_") || len(short) < 10 {
		t.Fatalf("expected generated fallback username, got %q", short)
	}
}
