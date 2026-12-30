package tui

import tea "charm.land/bubbletea/v2"

func (m *Model) position() int {
	if m.inStats() {
		return m.demos.stats.scroll
	}
	return m.pane(m.active).cursor
}

func (m *Model) moveSelection(delta int) {
	m.moveTo(m.position() + delta)
}

func (m *Model) moveTo(position int) {
	if m.active == demosTab {
		m.demos.pendingMoves = nil
	}
	m.fitSelection(position)
}

// A resize can arrive while a page is loading. Going through moveTo
// here would discard the keystrokes waiting for that page.
func (m *Model) reflow() {
	m.fitSelection(m.position())
}

func (m *Model) fitSelection(position int) {
	if m.inStats() {
		m.demos.stats.scroll = m.dialogLayout().ClampScroll(position)
		position = m.demos.cursor
	}

	p := m.pane(m.active)
	cursor := max(0, min(position, m.count()-1))
	if m.active == serverTab {
		m.servers.moveTo(cursor)
	} else {
		p.cursor = cursor
	}

	layout := m.layout()
	p.top = layout.Top
	m.fitPlayers(0, layout.PlayerRows())
}

func (m *Model) movePlayer(delta int) {
	if !m.canUseSelection() {
		return
	}
	m.fitPlayers(delta, m.layout().PlayerRows())
}

func (m *Model) pageRoster(direction int) {
	m.movePlayer(direction * m.layout().PlayerRows())
}

func (m *Model) fitPlayers(delta, rows int) {
	switch m.active {
	case serverTab:
		m.servers.scroll(delta, rows)
	case demosTab:
		m.demos.movePlayer(delta, rows)
	}
}

func (m *Model) forward(rows int) tea.Cmd {
	if m.active != demosTab || m.inStats() {
		m.moveSelection(rows)
		return nil
	}

	return m.scrollDemos(demoMove{rows: rows})
}

func (m *Model) pageDown() tea.Cmd {
	if m.active == demosTab && !m.inStats() {
		return m.scrollDemos(demoMove{page: true})
	}

	m.moveSelection(m.pageStep(1))
	return nil
}

func (m *Model) pageStep(direction int) int {
	if m.inStats() {
		return direction * m.dialogLayout().VisibleRows
	}

	return m.layout().PageStep(m.position(), direction)
}

func (m *Model) wheel(msg tea.MouseWheelMsg) tea.Cmd {
	if m.editing() || m.tooSmall() {
		return nil
	}

	m.banner = nil
	switch msg.Button {
	case tea.MouseWheelUp:
		m.moveSelection(-3)
	case tea.MouseWheelDown:
		return m.forward(3)
	}
	return nil
}
