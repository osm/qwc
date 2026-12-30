package tui

import (
	"slices"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type playerList struct {
	pane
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
		return
	}

	if len(old) > 0 {
		l.restoreSelection(old[l.cursor])
	}
}

// Names can repeat across servers, and a player's frags, ping and team
// can all change between refreshes.
func (l *playerList) restoreSelection(selected quake.ActivePlayer) {
	index := slices.IndexFunc(l.rows, func(p quake.ActivePlayer) bool {
		return p.Name == selected.Name &&
			p.Server.Address == selected.Server.Address
	})
	if index < 0 {
		index = min(l.cursor, len(l.rows)-1)
	}
	l.cursor = index
}
