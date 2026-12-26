package tui

import (
	"slices"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type playerList struct {
	pane
	serverRoster
	rows  []quake.ActivePlayer
	query string
}

func (l *playerList) search(data browser.ServerSnapshot, query string) {
	*l = playerList{query: query}
	l.refreshRows(data)
}

func (l *playerList) refreshRows(data browser.ServerSnapshot) {
	old := l.rows
	l.rows = data.Players(l.query)
	if len(l.rows) == 0 {
		l.pane = pane{}
		l.serverRoster = serverRoster{}
		return
	}

	if len(old) > 0 {
		l.restoreSelection(old[l.cursor])
	}
	l.ranked = l.rows[l.cursor].Server.RankedPlayers()
}

// Names can repeat across servers. Frags, ping and team can change.
func (l *playerList) restoreSelection(selected quake.ActivePlayer) {
	index := slices.IndexFunc(l.rows, func(p quake.ActivePlayer) bool {
		return p.Name == selected.Name &&
			p.Server.Address == selected.Server.Address
	})
	if index < 0 {
		index = min(l.cursor, len(l.rows)-1)
		if l.rows[index].Server.Address != selected.Server.Address {
			l.playerTop = 0
		}
	}
	l.cursor = index
}

func (l *playerList) selectPlayer(cursor int) {
	server := l.rows[cursor].Server
	if server != l.rows[l.cursor].Server {
		l.playerTop = 0
		l.ranked = server.RankedPlayers()
	}
	l.cursor = cursor
}
