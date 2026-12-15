package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitState(t *testing.T) {
	tests := []struct {
		name      string
		file      string // written after the commit; empty means no change
		wantDirty bool
	}{
		{"clean", "", false},
		{"modified file", "tracked.txt", true},
		{"untracked file", "new.txt", true},
		{"ignored file", "ignored.txt", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, content string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			git := func(args ...string) string {
				t.Helper()
				out, err := runGit(dir, args...)
				if err != nil {
					t.Fatal(err)
				}
				return out
			}

			write("tracked.txt", "one")
			write(".gitignore", "ignored.txt\n")
			git("init")
			git("add", ".")
			git("-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-m", "first")
			if tt.file != "" {
				write(tt.file, "changed")
			}

			commit, dirty, err := gitState(dir)
			if err != nil {
				t.Fatalf("gitState returned an error: %v", err)
			}
			full := git("rev-parse", "HEAD")
			if commit == "" || commit == full || !strings.HasPrefix(full, commit) {
				t.Errorf("commit = %q, want a short form of %q", commit, full)
			}
			if dirty != tt.wantDirty {
				t.Errorf("dirty = %v, want %v", dirty, tt.wantDirty)
			}
		})
	}
}

func TestGitStateOutsideRepo(t *testing.T) {
	_, _, err := gitState(t.TempDir())
	if err == nil {
		t.Fatal("expected an error outside a git repository, got nil")
	}
	if !strings.Contains(err.Error(), "git rev-parse") {
		t.Errorf("expected a git rev-parse error, got %q", err)
	}
}
