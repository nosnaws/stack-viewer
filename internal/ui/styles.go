package ui

import "charm.land/lipgloss/v2"

// theme holds all adaptive styles, resolved based on terminal background.
type theme struct {
	commitNormal       lipgloss.Style
	commitSelected     lipgloss.Style
	commitHash         lipgloss.Style
	commitHashSelected lipgloss.Style
	paneTitle          lipgloss.Style
	statusBarStyle     lipgloss.Style
	statusModeStyle    lipgloss.Style
	borderStyle        lipgloss.Style
	activeBorderStyle  lipgloss.Style
}

func newTheme(isDark bool) theme {
	ld := lipgloss.LightDark(isDark)

	subtle := ld(lipgloss.Color("#555555"), lipgloss.Color("#626262"))
	accent := ld(lipgloss.Color("#6B3FA0"), lipgloss.Color("#7D56F4"))
	fg := ld(lipgloss.Color("#1a1a2e"), lipgloss.Color("#FAFAFA"))
	hashColor := ld(lipgloss.Color("#B8860B"), lipgloss.Color("#FFD866"))
	titleColor := ld(lipgloss.Color("#0E8A16"), lipgloss.Color("#73F59F"))
	statusBg := ld(lipgloss.Color("#D0D0D0"), lipgloss.Color("#333333"))
	statusModeFg := ld(lipgloss.Color("#FAFAFA"), lipgloss.Color("#1a1a2e"))
	normalFg := ld(lipgloss.Color("#333333"), lipgloss.Color("#DDDDDD"))

	return theme{
		commitNormal: lipgloss.NewStyle().
			Foreground(normalFg),

		commitSelected: lipgloss.NewStyle().
			Foreground(fg).
			Background(accent).
			Bold(true),

		commitHash: lipgloss.NewStyle().
			Foreground(hashColor),

		commitHashSelected: lipgloss.NewStyle().
			Foreground(hashColor).
			Background(accent).
			Bold(true),

		paneTitle: lipgloss.NewStyle().
			Foreground(titleColor).
			Bold(true).
			PaddingLeft(1),

		statusBarStyle: lipgloss.NewStyle().
			Foreground(fg).
			Background(statusBg).
			PaddingLeft(1).
			PaddingRight(1),

		statusModeStyle: lipgloss.NewStyle().
			Foreground(statusModeFg).
			Background(accent).
			Bold(true).
			PaddingLeft(1).
			PaddingRight(1),

		borderStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(subtle),

		activeBorderStyle: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(accent),
	}
}
