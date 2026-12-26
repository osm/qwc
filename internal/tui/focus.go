package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"
)

type focus int

const (
	listFocus focus = iota
	searchFocus
	statsFocus
)

var (
	gameModes = []string{"1on1", "2on2", "4on4"}
	// The empty filter includes every server format.
	serverModes = append([]string{""}, gameModes...)
)

func (m *Model) editing() bool { return m.focus == searchFocus }
func (m *Model) inStats() bool { return m.focus == statsFocus }

func (m *Model) startSearch() {
	m.draft = ""
	m.focus = searchFocus
}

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
		m.players.refreshRows(m.servers.data)
	}
	m.moveSelection(0)

	p := m.loadState(next)
	if p.pending == nil && (p.loadedAt.IsZero() || refresh) {
		return m.reload()
	}
	return nil
}

func cycleMode(modes []string, mode string, step int) string {
	i := slices.Index(modes, mode)
	if i < 0 && step < 0 {
		i = 0
	}
	return modes[(i+step+len(modes))%len(modes)]
}

func (m *Model) changeMode(step int) tea.Cmd {
	if m.active == serverTab {
		m.servers.mode = cycleMode(serverModes, m.servers.mode, step)
		m.servers.refreshRows()
		m.moveSelection(0)
		return nil
	}

	search := m.demos.search()
	search.Mode = cycleMode(gameModes, search.Mode, step)
	return m.load(request{tab: demosTab, search: search})
}
