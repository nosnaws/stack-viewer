package ui

import "charm.land/lipgloss/v2"

var (
	subtle = lipgloss.Color("#626262")
	accent = lipgloss.Color("#7D56F4")
	white  = lipgloss.Color("#FAFAFA")
	green  = lipgloss.Color("#73F59F")

	commitNormal = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#DDDDDD"))

	commitSelected = lipgloss.NewStyle().
			Foreground(white).
			Background(accent).
			Bold(true)

	commitHash = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD866"))

	commitHashSelected = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFD866")).
				Background(accent).
				Bold(true)

	paneTitle = lipgloss.NewStyle().
			Foreground(green).
			Bold(true).
			PaddingLeft(1)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(white).
			Background(lipgloss.Color("#333333")).
			PaddingLeft(1).
			PaddingRight(1)

	statusModeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#1a1a2e")).
			Background(accent).
			Bold(true).
			PaddingLeft(1).
			PaddingRight(1)

	borderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(subtle)

	activeBorderStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(accent)
)
