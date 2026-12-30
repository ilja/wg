package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupOutsideRepositoryHasNothingToDo(t *testing.T) {
	bin := buildWG(t)
	folder := t.TempDir()

	stdout, stderr, code := runWGCommand(t, bin, folder, "setup")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr: %q", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("unexpected stdout: %q", stdout)
	}
	if !strings.Contains(stderr, "not a Git repository; nothing to set up") {
		t.Fatalf("stderr does not say why nothing ran: %q", stderr)
	}
}

func TestSetupStillFailsWhenAWorktreeWasExpected(t *testing.T) {
	bin := buildWG(t)

	t.Run("named worktree outside a repository", func(t *testing.T) {
		if _, stderr, code := runWGCommand(t, bin, t.TempDir(), "setup", "feature"); code == 0 {
			t.Fatalf("expected failure, stderr: %q", stderr)
		}
	})
	t.Run("worktree whose repository is gone", func(t *testing.T) {
		folder := t.TempDir()
		gitFile := filepath.Join(folder, ".git")
		if err := os.WriteFile(gitFile, []byte("gitdir: /nonexistent/.git/worktrees/x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, stderr, code := runWGCommand(t, bin, folder, "setup"); code == 0 {
			t.Fatalf("expected failure, stderr: %q", stderr)
		}
	})
}
