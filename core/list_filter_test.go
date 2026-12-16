package core

import (
	"testing"
)

func TestParseListArgs(t *testing.T) {
	tests := []struct {
		args      []string
		wantQuery string
		wantPage  int
	}{
		{nil, "", 1},
		{[]string{"2"}, "", 2},
		{[]string{"nix-config"}, "nix-config", 1},
		{[]string{"nix-config", "2"}, "nix-config", 2},
		{[]string{"MAA", "Full", "3"}, "MAA Full", 3},
		{[]string{"~/nix-config"}, "~/nix-config", 1},
		{[]string{"0"}, "0", 1},
	}

	for _, tt := range tests {
		gotQuery, gotPage := parseListArgs(tt.args)
		if gotQuery != tt.wantQuery || gotPage != tt.wantPage {
			t.Errorf("parseListArgs(%v) = (%q, %d), want (%q, %d)",
				tt.args, gotQuery, gotPage, tt.wantQuery, tt.wantPage)
		}
	}
}

func TestFilterIndexedSessions(t *testing.T) {
	sessions := []AgentSessionInfo{
		{ID: "sess-1", Summary: "fix wecom card", WorkDir: "/home/nemo/cc-connect"},
		{ID: "sess-2", Summary: "update nix-config flake", WorkDir: "/home/nemo/other-repo"},
		{ID: "sess-3", Summary: "clean agent-swarm", WorkDir: "/home/nemo/nix-config"},
		{ID: "sess-4", Summary: "MAA Full Auto dev", WorkDir: ""},
	}

	// Substring query matches both WorkDir and Summary, keeping 1-based global indexes.
	got := filterIndexedSessions(sessions, nil, "nix-config")
	if len(got) != 2 || got[0].index != 2 || got[1].index != 3 {
		t.Fatalf("query=nix-config: got %+v, want global indexes [2, 3]", got)
	}

	// Path-prefixed query matches strictly against WorkDir (not Summary).
	gotPath := filterIndexedSessions(sessions, nil, "/nix-config")
	if len(gotPath) != 1 || gotPath[0].index != 3 {
		t.Fatalf("query=/nix-config: got %+v, want global index [3]", gotPath)
	}

	// Case-insensitive literal match works for Antigravity sessions without WorkDir.
	gotAgy := filterIndexedSessions(sessions, nil, "maa full")
	if len(gotAgy) != 1 || gotAgy[0].index != 4 {
		t.Fatalf("query=maa full: got %+v, want global index [4]", gotAgy)
	}
}
