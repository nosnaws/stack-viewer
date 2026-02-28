package ui

import (
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type DiffView struct {
	viewport viewport.Model
	ready    bool
}

func NewDiffView() DiffView {
	return DiffView{}
}

func (d *DiffView) SetSize(w, h int) {
	if !d.ready {
		d.viewport = viewport.New(
			viewport.WithWidth(w),
			viewport.WithHeight(h),
		)
		d.viewport.MouseWheelEnabled = true
		d.viewport.MouseWheelDelta = 3
		d.ready = true
	} else {
		d.viewport.SetWidth(w)
		d.viewport.SetHeight(h)
	}
}

func (d *DiffView) SetContent(content string) {
	if d.ready {
		d.viewport.SetContent(content)
		d.viewport.GotoTop()
	}
}

func (d *DiffView) Update(msg tea.Msg) tea.Cmd {
	if !d.ready {
		return nil
	}
	var cmd tea.Cmd
	d.viewport, cmd = d.viewport.Update(msg)
	return cmd
}

func (d *DiffView) View() string {
	if !d.ready {
		return "Loading..."
	}
	return d.viewport.View()
}

func (d *DiffView) ScrollPercent() float64 {
	if !d.ready {
		return 0
	}
	return d.viewport.ScrollPercent()
}
