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
	gap                               string
	ping, slots                       bool
}

// Keep frags, player, map and server visible at every width. Give spare
// cells to server names.
func measureColumns(width int, players []quake.ActivePlayer) playerColumns {
	name, mapName, mode, team := 9, 6, 4, 4
	for _, p := range players {
		name = max(name, ansi.StringWidth(p.Name))
		mapName = max(mapName, ansi.StringWidth(p.Server.Map))
		mode = max(mode, ansi.StringWidth(p.Server.PlayerFormat()))
		team = max(team, ansi.StringWidth(p.Team))
	}
	c := playerColumns{
		name: min(name, 16), mapName: min(mapName, 12),
		gap: "  ", ping: width >= 66, slots: width >= 108,
	}
	if !c.ping {
		c.gap = " "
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
	room := rosterTextWidth(width) - fragWidth - 2*len(c.gap)
	if c.game > 0 {
		room -= c.game + len(c.gap)
	}
	if c.team > 0 {
		room -= c.team + len(c.gap)
	}
	if c.ping {
		room -= pingWidth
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
	row.WriteString(fragColumn(frags))
	row.WriteString(fit(name, c.name) + c.gap + fit(mapName, c.mapName))
	if c.game > 0 {
		row.WriteString(c.gap + fit(game, c.game))
	}
	if c.team > 0 {
		row.WriteString(c.gap + fit(team, c.team))
	}
	if c.ping {
		row.WriteString(pingColumn(ping))
	}
	row.WriteString(c.gap + fit(server, c.server))
	if c.slots {
		fmt.Fprintf(&row, "  %7s", ansi.Truncate(slots, 7, ""))
	}
	return row.String()
}
