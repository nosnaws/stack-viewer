package ui

import (
	"fmt"

	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"

	"stack-viewer/internal/git"
	"stack-viewer/internal/highlight"
)

const wideThreshold = 120

type diffResultMsg struct {
	content string
	hash    string
}

type Model struct {
	commits       []git.Commit
	defaultBranch string
	mode          Mode
	diffType      DiffType
	width         int
	height        int
	commitList    CommitList
	diffView      DiffView
	currentDiff   string
	lastDiffHash  string
	loading       bool
	err           error
	hasDarkBG     bool
	theme         theme
}

func NewModel(commits []git.Commit, defaultBranch string) Model {
	t := newTheme(true) // default to dark until we detect
	return Model{
		commits:       commits,
		defaultBranch: defaultBranch,
		mode:          ModeSelect,
		diffType:      DiffPatch,
		commitList:    NewCommitList(commits),
		diffView:      NewDiffView(),
		hasDarkBG:     true,
		theme:         t,
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.RequestBackgroundColor}
	if len(m.commits) > 0 {
		cmds = append(cmds, m.loadDiff(m.commits[0].Hash))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		isDark := msg.IsDark()
		if isDark != m.hasDarkBG {
			m.hasDarkBG = isDark
			m.theme = newTheme(isDark)
			// Reload diff with correct highlight theme
			if len(m.commits) > 0 {
				hash := m.commits[m.commitList.Selected()].Hash
				return m, m.loadDiff(hash)
			}
		}
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateLayout()
		return m, nil

	case diffResultMsg:
		m.loading = false
		m.currentDiff = msg.content
		m.lastDiffHash = msg.hash
		m.diffView.SetContent(msg.content)
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKey(msg)

	case tea.MouseWheelMsg:
		if m.mode == ModeView || m.isWide() {
			cmd := m.diffView.Update(msg)
			return m, cmd
		}
		return m, nil
	}

	return m, nil
}

func (m Model) View() tea.View {
	if m.width == 0 {
		v := tea.NewView("Loading...")
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	var content string
	statusHeight := 1
	mainHeight := m.height - statusHeight

	if len(m.commits) == 0 {
		content = lipgloss.Place(m.width, mainHeight, lipgloss.Center, lipgloss.Center,
			"No commits ahead of "+m.defaultBranch)
	} else if m.isWide() {
		content = m.viewWide(mainHeight)
	} else {
		content = m.viewNarrow(mainHeight)
	}

	commitInfo := ""
	if len(m.commits) > 0 {
		sel := m.commitList.Selected()
		c := m.commits[sel]
		hash := c.Hash
		if len(hash) > 7 {
			hash = hash[:7]
		}
		commitInfo = fmt.Sprintf("%s %s", hash, c.Subject)
		maxInfo := m.width / 2
		if len(commitInfo) > maxInfo {
			commitInfo = commitInfo[:maxInfo-1] + "…"
		}
	}

	bar := renderStatusBar(m.mode, m.diffType, m.width, commitInfo, m.theme)
	result := content + "\n" + bar

	v := tea.NewView(result)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m Model) isWide() bool {
	return m.width >= wideThreshold
}

func (m *Model) updateLayout() {
	statusHeight := 1
	mainHeight := m.height - statusHeight - 1 // -1 for the newline before status bar

	if m.isWide() {
		listWidth := m.width / 4
		diffWidth := m.width - listWidth - 5 // borders take ~5 cols
		m.commitList.SetSize(listWidth, mainHeight-2)
		m.diffView.SetSize(diffWidth, mainHeight-2)
	} else {
		m.commitList.SetSize(m.width-2, mainHeight-2)
		m.diffView.SetSize(m.width-2, mainHeight-2)
	}
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys
	switch key {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "d":
		if m.diffType == DiffPatch {
			m.diffType = DiffBranch
		} else {
			m.diffType = DiffPatch
		}
		if len(m.commits) > 0 {
			hash := m.commits[m.commitList.Selected()].Hash
			return m, m.loadDiff(hash)
		}
		return m, nil
	}

	switch m.mode {
	case ModeSelect:
		return m.handleSelectKey(key)
	case ModeView:
		return m.handleViewKey(key, msg)
	}
	return m, nil
}

func (m Model) handleSelectKey(key string) (tea.Model, tea.Cmd) {
	prevSelected := m.commitList.Selected()

	switch key {
	case "j", "down":
		m.commitList.MoveDown()
	case "k", "up":
		m.commitList.MoveUp()
	case "enter":
		m.mode = ModeView
		return m, nil
	}

	// If selection changed, load new diff
	if m.commitList.Selected() != prevSelected && len(m.commits) > 0 {
		hash := m.commits[m.commitList.Selected()].Hash
		return m, m.loadDiff(hash)
	}

	return m, nil
}

func (m Model) handleViewKey(key string, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.mode = ModeSelect
		return m, nil
	case "j", "down":
		m.diffView.viewport.ScrollDown(1)
		return m, nil
	case "k", "up":
		m.diffView.viewport.ScrollUp(1)
		return m, nil
	case "ctrl+d":
		m.diffView.viewport.HalfPageDown()
		return m, nil
	case "ctrl+u":
		m.diffView.viewport.HalfPageUp()
		return m, nil
	case "pgdown", "space":
		m.diffView.viewport.PageDown()
		return m, nil
	case "pgup":
		m.diffView.viewport.PageUp()
		return m, nil
	default:
		cmd := m.diffView.Update(msg)
		return m, cmd
	}
}

func (m Model) loadDiff(hash string) tea.Cmd {
	diffType := m.diffType
	defaultBranch := m.defaultBranch
	isDark := m.hasDarkBG
	return func() tea.Msg {
		var raw string
		var err error
		if diffType == DiffPatch {
			raw, err = git.DiffPatch(hash)
		} else {
			raw, err = git.DiffBranch(defaultBranch, hash)
		}
		if err != nil {
			raw = fmt.Sprintf("Error loading diff: %v", err)
		}
		highlighted := highlight.Diff(raw, isDark)
		return diffResultMsg{content: highlighted, hash: hash}
	}
}

func (m Model) viewWide(height int) string {
	listWidth := m.width / 4
	diffWidth := m.width - listWidth - 1

	// Diff pane (left)
	diffContent := m.diffView.View()
	diffBorder := m.theme.borderStyle
	if m.mode == ModeView {
		diffBorder = m.theme.activeBorderStyle
	}
	diffPane := diffBorder.
		Width(diffWidth - 2).
		Height(height - 2).
		Render(diffContent)

	// Commit list pane (right)
	listContent := m.commitList.View(m.theme)
	listBorder := m.theme.borderStyle
	if m.mode == ModeSelect {
		listBorder = m.theme.activeBorderStyle
	}
	listPane := listBorder.
		Width(listWidth - 2).
		Height(height - 2).
		Render(listContent)

	return lipgloss.JoinHorizontal(lipgloss.Top, diffPane, listPane)
}

func (m Model) viewNarrow(height int) string {
	switch m.mode {
	case ModeSelect:
		content := m.commitList.View(m.theme)
		return m.theme.activeBorderStyle.
			Width(m.width - 2).
			Height(height - 2).
			Render(content)
	case ModeView:
		content := m.diffView.View()
		return m.theme.activeBorderStyle.
			Width(m.width - 2).
			Height(height - 2).
			Render(content)
	}
	return ""
}
