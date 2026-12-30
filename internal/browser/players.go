package browser

import (
	"cmp"
	"slices"
	"strings"

	"github.com/osm/qwc/internal/quake"
)

// Players searches all modes independently of the server list's filters.
func (snapshot ServerSnapshot) Players(query string) []quake.ActivePlayer {
	terms := strings.Fields(strings.ToLower(query))
	var rows []quake.ActivePlayer
	for i := range snapshot.servers {
		server := &snapshot.servers[i]
		for _, player := range server.Players {
			row := quake.ActivePlayer{
				Player: player, Server: server,
			}
			if len(terms) == 0 || matchesPlayer(row, terms) {
				rows = append(rows, row)
			}
		}
	}

	slices.SortFunc(rows, comparePlayers)
	return rows
}

func matchesPlayer(p quake.ActivePlayer, terms []string) bool {
	s := p.Server
	return matchesTerms([]string{
		p.Name, p.Team, s.Name, s.Address, s.Map, s.Mode, s.PlayerMode,
		s.Tag,
	}, terms)
}

func comparePlayers(a, b quake.ActivePlayer) int {
	// Servers can share a name across several ports.
	left := strings.ToLower(a.Server.Name)
	right := strings.ToLower(b.Server.Name)
	return cmp.Or(
		cmp.Compare(left, right),
		cmp.Compare(a.Server.Address, b.Server.Address),
		cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)),
		cmp.Compare(a.Name, b.Name),
	)
}
