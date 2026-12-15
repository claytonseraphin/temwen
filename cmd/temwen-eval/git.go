package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// gitState returns the short commit SHA of the repository at dir, and whether
// it has uncommitted changes. Untracked files count; ignored files do not.
func gitState(dir string) (commit string, dirty bool, err error) {
	commit, err = runGit(dir, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", false, err
	}
	// --porcelain prints one line per change, and nothing when clean.
	status, err := runGit(dir, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return "", false, err
	}
	return commit, status != "", nil
}

func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr strings.Builder
	cmd.Stderr = &stderr

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}
