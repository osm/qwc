package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type serverFeed struct {
	loadState
	data browser.ServerSnapshot
}

type serverList struct {
	pane
	serverRoster
	rows  []quake.Server
	query string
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
	m.feed.data = data
	m.servers.refreshRows(data)
	if m.active == playersTab {
		m.players.refreshRows(data)
	}
}

// Joining or leaving a server can change its rank. The address stays
// stable even when the server also includes team names in its title.
func (l *serverList) refreshRows(data browser.ServerSnapshot) {
	old := l.rows
	l.rows = data.Rows(l.query)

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

func (l *serverList) search(data browser.ServerSnapshot, query string) {
	*l = serverList{query: query}
	l.refreshRows(data)
}

func (m *Model) toggleEmpty() tea.Cmd {
	includeEmpty := m.feed.data.IncludeEmpty
	if m.feed.pending != nil {
		includeEmpty = m.feed.pending.includeEmpty
	}
	return m.load(request{tab: serverTab, includeEmpty: !includeEmpty})
}
