package claudecode

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestListSessionsAcrossAllProjects(t *testing.T) {
	configHome := t.TempDir()
	dirA := filepath.Join(t.TempDir(), "proj-a")
	dirB := filepath.Join(t.TempDir(), "proj-b")
	if err := os.MkdirAll(dirA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirB, 0o755); err != nil {
		t.Fatal(err)
	}

	projA := filepath.Join(configHome, "projects", "-tmp-proj-a")
	projB := filepath.Join(configHome, "projects", "-tmp-proj-b")
	if err := os.MkdirAll(projA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(projB, 0o755); err != nil {
		t.Fatal(err)
	}

	writeTranscript := func(path, cwd, text string) {
		line := `{"type":"user","cwd":"` + cwd + `","message":{"role":"user","content":"` + text + `"}}` + "\n"
		if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeTranscript(filepath.Join(projA, "sess-a.jsonl"), dirA, "Hello from A")
	writeTranscript(filepath.Join(projB, "sess-b.jsonl"), dirB, "Hello from B")
	// Subagent transcript should be ignored.
	writeTranscript(filepath.Join(projB, "agent-sub.jsonl"), dirB, "Subagent")

	a := &Agent{
		workDir:   dirA,
		configEnv: []string{"CLAUDE_CONFIG_DIR=" + configHome},
	}
	sessions, err := a.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions across projects, got %d", len(sessions))
	}
	byID := map[string]string{}
	for _, s := range sessions {
		byID[s.ID] = s.WorkDir
	}
	if byID["sess-a"] != dirA || byID["sess-b"] != dirB {
		t.Fatalf("unexpected workdirs: %+v", byID)
	}

	// Deleting sess-b should work even when current workDir is dirA.
	if err := a.DeleteSession(context.Background(), "sess-b"); err != nil {
		t.Fatalf("DeleteSession cross-dir failed: %v", err)
	}
}
