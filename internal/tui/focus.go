package tui

import tea "charm.land/bubbletea/v2"

type focus int

const (
	listFocus focus = iota
	searchFocus
	statsFocus
)

func (m *Model) editing() bool { return m.focus == searchFocus }
func (m *Model) inStats() bool { return m.focus == statsFocus }

func (m *Model) cycleTab(step tab) tea.Cmd {
	return m.switchTab((m.active + step + tabCount) % tabCount)
}

func (m *Model) switchTab(next tab) tea.Cmd {
	if next == m.active {
		return nil
	}

	refresh := m.refresh > 0 && next.usesServerFeed() &&
		!m.active.usesServerFeed()
	m.active, m.focus = next, listFocus
	if next == playersTab {
		m.players.refreshRows(m.feed.data)
	}
	m.moveSelection(0)

	p := m.loadState(next)
	if p.pending == nil && (p.loadedAt.IsZero() || refresh) {
		return m.reload()
	}
	return nil
}
