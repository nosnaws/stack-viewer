package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

func renderStatusBar(mode Mode, diffType DiffType, width int, commitInfo string, t theme) string {
	modeStr := "SELECT"
	if mode == ModeView {
		modeStr = "VIEW"
	}

	modeTag := t.statusModeStyle.Render(modeStr)
	diffTag := t.statusModeStyle.Render(diffType.String())

	var hints string
	switch mode {
	case ModeSelect:
		hints = "j/k: navigate  Enter: view  d: toggle diff  q: quit"
	case ModeView:
		hints = "j/k: scroll  Esc: back  d: toggle diff  q: quit"
	}

	left := fmt.Sprintf("%s %s  %s", modeTag, diffTag, commitInfo)
	leftWidth := lipgloss.Width(left)
	hintsWidth := lipgloss.Width(hints)

	gap := width - leftWidth - hintsWidth - 2
	if gap < 1 {
		gap = 1
	}

	bar := left + strings.Repeat(" ", gap) + hints

	return t.statusBarStyle.Width(width).Render(bar)
}
