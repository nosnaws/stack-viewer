package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"stack-viewer/internal/git"
	"stack-viewer/internal/ui"
)

func main() {
	defaultBranch, err := git.DetectDefaultBranch()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "Make sure you're in a git repo with a main/master branch.\n")
		os.Exit(1)
	}

	commits, err := git.ListCommits(defaultBranch)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing commits: %v\n", err)
		os.Exit(1)
	}

	model := ui.NewModel(commits, defaultBranch)
	p := tea.NewProgram(model)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
