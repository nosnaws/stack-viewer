package git

import (
	"fmt"
	"os/exec"
	"strings"
)

type Commit struct {
	Hash    string
	Subject string
}

func DetectDefaultBranch() (string, error) {
	// Try origin/main first
	for _, ref := range []string{"origin/main", "origin/master"} {
		if err := exec.Command("git", "rev-parse", "--verify", ref).Run(); err == nil {
			return ref, nil
		}
	}
	// Fall back to local main/master
	for _, ref := range []string{"main", "master"} {
		if err := exec.Command("git", "rev-parse", "--verify", ref).Run(); err == nil {
			return ref, nil
		}
	}
	return "", fmt.Errorf("could not detect default branch")
}

func ListCommits(defaultBranch string) ([]Commit, error) {
	out, err := exec.Command("git", "log", "--oneline", "--no-decorate",
		fmt.Sprintf("%s..HEAD", defaultBranch)).Output()
	if err != nil {
		return nil, fmt.Errorf("git log: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil, nil
	}
	commits := make([]Commit, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}
		commits = append(commits, Commit{Hash: parts[0], Subject: parts[1]})
	}
	return commits, nil
}

func DiffPatch(hash string) (string, error) {
	out, err := exec.Command("git", "diff", hash+"~1.."+hash).Output()
	if err != nil {
		return "", fmt.Errorf("git diff patch: %w", err)
	}
	return string(out), nil
}

func DiffBranch(defaultBranch, hash string) (string, error) {
	out, err := exec.Command("git", "diff", defaultBranch+".."+hash).Output()
	if err != nil {
		return "", fmt.Errorf("git diff branch: %w", err)
	}
	return string(out), nil
}
