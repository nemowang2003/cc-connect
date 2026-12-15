package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveNewSessionDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	proj := filepath.Join(home, "nix-config")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}

	if !isPathLikeArg("~/nix-config") || !isPathLikeArg("/tmp") || isPathLikeArg("my-session") {
		t.Fatalf("unexpected isPathLikeArg results")
	}

	got, err := resolveNewSessionDir("~/nix-config")
	if err != nil {
		t.Fatalf("resolveNewSessionDir failed: %v", err)
	}
	if got != proj {
		t.Fatalf("expected %s, got %s", proj, got)
	}

	if _, err := resolveNewSessionDir("~/does-not-exist"); err == nil {
		t.Fatalf("expected error for missing directory")
	}
}
