package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupExistingGitWorktree(t *testing.T) {
	bin := buildWG(t)
	repo := initRepo(t)
	target := filepath.Join(filepath.Dir(repo), "custom-worktree")
	runGit(t, repo, "worktree", "add", "-b", "feature/setup", target)
	capture := filepath.Join(filepath.Dir(repo), "setup-existing.env")
	installSetupScript(t, repo, "#!/bin/sh\n{ printf 'PWD=%s\\n' \"$PWD\"; env | grep '^WG_' | sort; } > "+shellQuote(capture)+"\n")

	_, stderr, code := runWGCommand(t, bin, target, "setup")
	if code != 0 {
		t.Fatalf("wg setup exited %d: %s", code, stderr)
	}
	values := parseCapturedSetup(t, capture)
	for key, want := range map[string]string{"PWD": target, "WG_WORKTREE_PATH": target, "WG_BRANCH": "feature/setup", "WG_PRIMARY_WORKTREE_PATH": repo, "WG_BASE": ""} {
		if got, exists := values[key]; !exists || got != want {
			t.Errorf("%s = %q (present: %t), want %q", key, got, exists, want)
		}
	}
	if err := os.Remove(capture); err != nil {
		t.Fatal(err)
	}
	_, stderr, code = runWGCommand(t, bin, repo, "setup", "feature/setup")
	if code != 0 {
		t.Fatalf("named wg setup exited %d: %s", code, stderr)
	}
	values = parseCapturedSetup(t, capture)
	if values["PWD"] != target || values["WG_BRANCH"] != "feature/setup" {
		t.Fatalf("named setup ran in the wrong context: %#v", values)
	}
}

func TestSetupWithoutHookSucceedsAndTellsTheAgentWhatToAsk(t *testing.T) {
	bin := buildWG(t)
	repo := initRepo(t)
	linked := addWorktree(t, repo, "feature-setup", "demo.feature-setup")

	stdout, stderr, code := runWGCommand(t, bin, linked, "setup")

	if code != 0 || stdout != "" {
		t.Fatalf("expected a quiet success, got exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	hook := filepath.Join(mustCanonicalPath(t, repo), ".config", "setup.sh")
	for _, want := range []string{hook, "Agent: ask the user", "`wg init`", "`wg init --empty`"} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("expected stderr to contain %q, got %q", want, stderr)
		}
	}
}

func TestSetupFailsWhenTheHookFails(t *testing.T) {
	bin := buildWG(t)
	repo := initRepo(t)
	installSetupScript(t, repo, "#!/bin/sh\nexit 7\n")

	if _, stderr, code := runWGCommand(t, bin, repo, "setup"); code == 0 || !strings.Contains(stderr, "exit code 7") {
		t.Fatalf("expected the hook's failure, got exit %d: %s", code, stderr)
	}
}
