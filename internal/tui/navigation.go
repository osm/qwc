package tui

import tea "charm.land/bubbletea/v2"

const wheelStep = 3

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
	} else if m.active == localTab {
		m.local.moveTo(cursor)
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
	case localTab:
		m.local.roster.move(delta, rows)
	}
}

func (m *Model) arrow(dx, dy int) tea.Cmd {
	if m.inStats() {
		m.moveSelection(dy)
		return nil
	}
	if m.active == demosTab {
		if dx > 0 {
			return m.scrollDemos(demoRight)
		}
		if dy > 0 {
			return m.scrollDemos(demoDown)
		}
	}
	cursor := m.position()
	next := cursor + m.layout().ArrowStep(cursor, dx, dy)
	if next >= 0 && next < m.count() && next != cursor {
		m.moveTo(next)
	}
	return nil
}

func (m *Model) pageDown() tea.Cmd {
	if m.active == demosTab && !m.inStats() {
		return m.scrollDemos(demoPageDown)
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
		m.moveSelection(-wheelStep)
	case tea.MouseWheelDown:
		if m.active == demosTab && !m.inStats() {
			return m.scrollDemos(demoWheelDown)
		}
		m.moveSelection(wheelStep)
	}
	return nil
}
