package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"stack-viewer/internal/git"
)

type CommitList struct {
	commits  []git.Commit
	cursor   int
	width    int
	height   int
	offset   int // scroll offset for visible window
}

func NewCommitList(commits []git.Commit) CommitList {
	return CommitList{commits: commits}
}

func (c *CommitList) SetSize(w, h int) {
	c.width = w
	c.height = h
}

func (c *CommitList) Selected() int {
	return c.cursor
}

func (c *CommitList) MoveUp() {
	if c.cursor > 0 {
		c.cursor--
		if c.cursor < c.offset {
			c.offset = c.cursor
		}
	}
}

func (c *CommitList) MoveDown() {
	if c.cursor < len(c.commits)-1 {
		c.cursor++
		if c.cursor >= c.offset+c.height {
			c.offset = c.cursor - c.height + 1
		}
	}
}

func (c *CommitList) View(t theme) string {
	if len(c.commits) == 0 {
		return "No commits"
	}

	var b strings.Builder
	end := c.offset + c.height
	if end > len(c.commits) {
		end = len(c.commits)
	}

	maxW := c.width
	if maxW < 1 {
		maxW = 40
	}

	for i := c.offset; i < end; i++ {
		commit := c.commits[i]
		indicator := "  "
		if i == c.cursor {
			indicator = "> "
		}

		hash := commit.Hash
		if len(hash) > 7 {
			hash = hash[:7]
		}

		// Available width for subject: total - indicator - hash - space
		subjectWidth := maxW - len(indicator) - 7 - 1
		subject := commit.Subject
		if subjectWidth > 0 && len(subject) > subjectWidth {
			subject = subject[:subjectWidth-1] + "…"
		}

		line := fmt.Sprintf("%s%s %s", indicator, hash, subject)

		if i == c.cursor {
			hashPart := t.commitHashSelected.Render(hash)
			subjectPart := t.commitSelected.Render(" " + subject)
			selectorPart := t.commitSelected.Render("> ")
			line = selectorPart + hashPart + subjectPart
		} else {
			hashPart := t.commitHash.Render(hash)
			subjectPart := t.commitNormal.Render(" " + subject)
			line = "  " + hashPart + subjectPart
		}

		// Pad to full width
		lineWidth := lipgloss.Width(line)
		if lineWidth < maxW {
			pad := strings.Repeat(" ", maxW-lineWidth)
			if i == c.cursor {
				line += t.commitSelected.Render(pad)
			} else {
				line += pad
			}
		}

		b.WriteString(line)
		if i < end-1 {
			b.WriteString("\n")
		}
	}

	// Fill remaining lines
	rendered := end - c.offset
	for i := rendered; i < c.height; i++ {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(strings.Repeat(" ", maxW))
	}

	return b.String()
}
