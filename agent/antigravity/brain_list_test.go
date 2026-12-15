package antigravity

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestListAgyBrainSessions(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	convID := "11111111-2222-3333-4444-555555555555"
	logDir := filepath.Join(home, ".gemini", "antigravity-cli", "brain", convID, ".system_generated", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	transcript := filepath.Join(logDir, "transcript.jsonl")
	content := `{"type":"USER_INPUT","content":"Check nix flake build"}` + "\n" +
		`{"type":"PLANNER_RESPONSE","content":"Looking into it."}` + "\n"
	if err := os.WriteFile(transcript, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	a := &Agent{workDir: home}
	sessions, err := a.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	if sessions[0].ID != convID {
		t.Fatalf("expected ID %s, got %s", convID, sessions[0].ID)
	}
	if sessions[0].Summary != "Check nix flake build" {
		t.Fatalf("unexpected summary: %q", sessions[0].Summary)
	}
	if sessions[0].MessageCount != 2 {
		t.Fatalf("expected 2 messages, got %d", sessions[0].MessageCount)
	}

	if err := a.DeleteSession(context.Background(), convID); err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "antigravity-cli", "brain", convID)); !os.IsNotExist(err) {
		t.Fatalf("expected brain dir to be removed")
	}
}
