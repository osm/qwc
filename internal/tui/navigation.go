package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/quake"
)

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

	m.fitList(position)
	m.fitPlayers(0)
}

func (m *Model) fitList(position int) {
	p := m.pane(m.active)
	count := m.count()
	cursor := max(0, min(position, count-1))
	if cursor != p.cursor {
		m.selectListRow(cursor)
	}

	l := m.layout()
	if m.active == playersTab {
		p.top = l.Top
		return
	}
	var archive []quake.Game
	if m.active == demosTab {
		archive = m.demos.archive.Games
	}

	first := l.FirstVisible(archive, p.cursor)
	last := l.FirstVisible(archive, count-1)
	p.top = max(first, min(p.top, p.cursor, last))
}

func (m *Model) selectListRow(cursor int) {
	switch m.active {
	case serverTab:
		m.servers.moveTo(cursor)
	case playersTab:
		m.players.cursor = cursor
	case demosTab:
		m.demos.cursor = cursor
	}
}

// Scrolling the roster leaves the upper pane's selection alone.
func (m *Model) movePlayer(delta int) {
	if !m.canUseSelection() {
		return
	}
	m.fitPlayers(delta)
}

func (m *Model) pageRoster(direction int) {
	m.movePlayer(direction * m.layout().PlayerRows())
}

func (m *Model) fitPlayers(delta int) {
	rows := m.layout().PlayerRows()
	switch m.active {
	case serverTab:
		m.servers.scroll(delta, rows)
		return
	case playersTab:
		return
	}

	m.demos.movePlayer(delta, rows)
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

// The destination must show the first unseen entry, even if fewer rows fit.
func (m *Model) pageStep(direction int) int {
	if m.inStats() {
		return direction * m.dialogLayout().VisibleRows
	}

	if m.active == demosTab {
		return m.demoPageStep(direction)
	}
	if m.active == playersTab {
		return direction * m.layout().Rows
	}
	return m.serverPageStep(direction)
}

func (m *Model) demoPageStep(direction int) int {
	l, d := m.layout(), &m.demos
	games := d.archive.Games
	size := l.DemoPageSize(games, d.top)
	if direction < 0 {
		first := l.FirstVisible(games, d.top-1)
		return -min(size, d.cursor-first)
	}

	next := d.top + size
	// Newly loaded games can fill a blank row on the previous page.
	// For a deferred jump, keep every game past the cursor in view.
	if len(d.pendingMoves) > 0 {
		next = d.cursor + 1
	}
	last := next + l.DemoPageSize(games, next) - 1
	return min(size, last-d.cursor)
}

// A server can have a taller preview than the previous selection.
func (m *Model) serverPageStep(direction int) int {
	p, size := m.pane(m.active), m.layout().Rows
	target := max(0, min(p.cursor+direction*size, m.count()-1))

	for target != p.cursor {
		needed := p.top - target
		if direction > 0 {
			needed = target - (p.top + size) + 1
		}
		if needed <= m.serverLayout(target).Rows {
			break
		}
		target -= direction
	}
	return target - p.cursor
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
