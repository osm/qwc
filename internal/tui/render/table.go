package render

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

type playerColumns struct {
	name, mapName, game, team, server int
	stats, slots                      bool
}

// Size the directory once for the whole list. Keep the player, map and
// server visible at every width, and give spare cells to server names.
func measureColumns(width int, players []quake.ActivePlayer) playerColumns {
	name, mapName, mode, team := 10, 6, 4, 4
	for _, p := range players {
		name = max(name, ansi.StringWidth(p.Name))
		mapName = max(mapName, ansi.StringWidth(p.Server.Map))
		mode = max(mode, ansi.StringWidth(p.Server.PlayerFormat()))
		team = max(team, ansi.StringWidth(p.Team))
	}
	c := playerColumns{
		name: min(name, 16), mapName: min(mapName, 12),
		stats: width >= 66, slots: width >= 108,
	}
	if width >= 50 {
		c.game = min(mode, 6)
	}
	if width >= 76 {
		c.team = min(team, 6)
	}
	if width >= 92 {
		c.name = max(c.name, 12)
		c.game, c.team = 13, 6
	}
	room := rosterTextWidth(width) - 4 // Gaps between name, map and server.
	if c.game > 0 {
		room -= c.game + 2
	}
	if c.team > 0 {
		room -= c.team + 2
	}
	if c.stats {
		room -= 12
	}
	if c.slots {
		room -= 9
	}
	c.mapName = min(c.mapName, max(6, room-c.name-15))
	c.server = room - c.name - c.mapName
	return c
}

func (v List) playerTable(width, rows int) []string {
	end := min(v.Top+rows, len(v.Players))
	cols := measureColumns(width, v.Players)
	header := cols.row(quake.ActivePlayer{}, true)
	lines := activeFrame.rosterLines(width, end-v.Top, header)
	position := fmt.Sprintf("%d/%d", v.Cursor+1, len(v.Players))
	lines[0] = activeFrame.top(width, "", highlight.Render(position))
	for i := v.Top; i < end; i++ {
		p := v.Players[i]
		row := cols.row(p, false)
		text := playerRow(p.Colors, row, i == v.Cursor)
		lines[3+i-v.Top] = activeFrame.row(text)
	}

	// Show a clipped name in full on the bottom border when possible.
	selected := serverName(v.Players[v.Cursor].Server.Name)
	if ansi.StringWidth(selected) <= cols.server {
		selected = ""
	}
	lines[len(lines)-1] = activeFrame.bottom(
		width, muted.Render(selected), "",
	)
	return lines
}

func (c playerColumns) row(p quake.ActivePlayer, header bool) string {
	name, mapName, game, team := "Player", "Map", "Mode", "Team"
	frags, ping, server, slots := "Frags", "Ping", "Server", "Slots"
	if c.game >= 13 {
		game = "Game"
	}
	if !header {
		s := p.Server
		name, mapName = p.Name, cmp.Or(s.Map, "-")
		game = s.PlayerFormat()
		team = ""
		if showsTeam(game) {
			team = teamName(p.Team, s.TeamColors(p.Player))
		}
		if c.game >= 13 {
			game = gameTitle(game, s.Tag)
		}
		frags, ping = fmt.Sprint(p.Frags), fmt.Sprint(p.Ping)
		server = serverName(s.Name)
		slots = serverSlots(s)
	}

	var row strings.Builder
	row.WriteString(fit(name, c.name) + "  " + fit(mapName, c.mapName))
	if c.game > 0 {
		row.WriteString("  " + fit(game, c.game))
	}
	if c.team > 0 {
		row.WriteString("  " + fit(team, c.team))
	}
	if c.stats {
		row.WriteString(statColumns(frags, ping, 1))
	}
	row.WriteString("  " + fit(server, c.server))
	if c.slots {
		fmt.Fprintf(&row, "  %7s", ansi.Truncate(slots, 7, ""))
	}
	return row.String()
}
