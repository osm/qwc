package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type serverList struct {
	pane
	loadState
	serverRoster
	data        browser.ServerSnapshot
	rows        []quake.Server
	query, mode string
}

// Each tab keeps its own scroll position in the server's full roster.
type serverRoster struct {
	ranked    []quake.Player
	playerTop int
}

func (r *serverRoster) scroll(delta, rows int) {
	r.playerTop = max(0, min(r.playerTop+delta, len(r.ranked)-rows))
}

func (m *Model) selectedServer() *quake.Server {
	if !m.active.usesServerFeed() || m.count() == 0 {
		return nil
	}
	return m.serverAt(m.pane(m.active).cursor)
}

func (m *Model) serverAt(cursor int) *quake.Server {
	if m.active == playersTab {
		return m.players.rows[cursor].Server
	}
	return &m.servers.rows[cursor]
}

func (m *Model) updateServers(data browser.ServerSnapshot) {
	m.servers.data = data
	m.servers.refreshRows()
	if m.active == playersTab {
		m.players.refreshRows(data)
	}
}

// Reconcile the selection by address after a refresh or mode change.
func (l *serverList) refreshRows() {
	old := l.rows
	l.rows = l.data.Rows(l.query, l.mode)

	cursor := -1
	if len(old) != 0 {
		address := old[l.cursor].Address
		cursor = slices.IndexFunc(l.rows, func(s quake.Server) bool {
			return s.Address == address
		})
	}

	if cursor < 0 {
		l.top, l.playerTop = 0, 0
	}
	l.selectServer(max(0, cursor))
}

// Rank once when the selection or source data changes, never during drawing.
func (l *serverList) selectServer(cursor int) {
	l.cursor = cursor
	l.ranked = nil
	if len(l.rows) > 0 {
		l.ranked = l.rows[cursor].RankedPlayers()
	}
}

func (l *serverList) search(query string) {
	l.query = query
	l.rows = l.data.Rows(query, l.mode)
	l.top, l.playerTop = 0, 0
	l.selectServer(0)
}

func (m *Model) toggleEmpty() tea.Cmd {
	includeEmpty := m.servers.data.IncludeEmpty
	if m.servers.pending != nil {
		includeEmpty = m.servers.pending.includeEmpty
	}
	return m.load(request{tab: serverTab, includeEmpty: !includeEmpty})
}
