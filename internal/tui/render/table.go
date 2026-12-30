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
		stats: width >= 60, slots: width >= 102,
	}
	if width >= 44 {
		c.game = min(mode, 6)
	}
	if width >= 70 {
		c.team = min(team, 6)
	}
	if width >= 86 {
		c.name = max(c.name, 12)
		c.game, c.team = 13, 6
	}
	room := width - 4 // Two gaps between the three required columns.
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
	cols := measureColumns(width-6, v.Players)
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

func (v List) tableLine(i, width int) string {
	row := v.row(i, width)
	switch {
	case i == v.Cursor:
		return highlight.Render("> " + row)
	case v.Tab == Servers && len(v.Servers[i].Players) == 0:
		return muted.Render("  " + row)
	default:
		return "  " + row
	}
}

func (v List) row(i, width int) string {
	switch v.Tab {
	case Demos:
		return gameRow(v.Games[i], width, false)
	default:
		return serverRow(v.Servers[i], width, false)
	}
}

func (v List) columnNames(width int) string {
	switch v.Tab {
	case Demos:
		return gameRow(quake.Game{}, width, true)
	default:
		return serverRow(quake.Server{}, width, true)
	}
}

func shortStatus(status string) string {
	return strings.TrimSuffix(status, " left")
}

func statusColumn(status string) string {
	return "  " + fit(shortStatus(status), 12)
}

func serverRow(s quake.Server, width int, header bool) string {
	mapName, tag, slots, status := "Map", "Tag", "Players", "Status"
	if !header {
		mapName, tag, status = s.Map, s.Tag, s.Status
		slots = fmt.Sprintf("%d/%d", len(s.Players), s.Capacity)
	}

	tail := "  " + fit(slots, 7)
	if width >= 68 {
		tail += statusColumn(status)
	}
	if available := width - ansi.StringWidth(tail); available >= 35 {
		tail = mapAndTag(mapName, tag, available) + tail
	} else {
		tail = "  " + fit(tag, 8) + tail
	}

	space := width - ansi.StringWidth(tail)
	if header {
		return sideColumns("Team", "Team", space, "  ") + tail
	}
	return serverMatch(s, space) + tail
}

func serverMatch(s quake.Server, width int) string {
	first, second := s.SideNames()
	return sideColumns(first, second, width, "  ")
}

func sideColumns(first, second string, width int, gap string) string {
	if strings.TrimSpace(first) == "" {
		first, second = second, ""
	}
	space := width - len(gap)
	return fit(first, space/2) + gap + fit(second, space-space/2)
}

const gameTimeFormat = "2006-01-02 15:04"

func gameRow(g quake.Game, width int, header bool) string {
	first, second := "Team", "Team"
	when, mapName, tag := "Played", "Map", "Tag"
	if !header {
		first, second = gameSides(g.Match)
		when = g.Time.Local().Format(gameTimeFormat)
		mapName, tag = g.Map, g.Tag
	}

	// Reserve the timestamp and both sides even in a narrow terminal.
	gap := "  "
	if width < 48 {
		gap = " "
	}
	date := gap + fit(when, len(gameTimeFormat))
	space := width - len(gap) - ansi.StringWidth(date)

	var info string
	switch {
	case space >= 35:
		info = mapAndTag(mapName, tag, space)
	case space >= 27:
		info = "  " + fit(mapName, 8)
	}

	space -= ansi.StringWidth(info)
	return sideColumns(first, second, space+len(gap), gap) + info + date
}

// Keep the archive order in the list. The scoreboard ranks players by frags.
func gameSides(m quake.Match) (first, second string) {
	sides := m.Sides()
	switch len(sides) {
	case 0:
		return fmt.Sprintf("%d players", len(m.Players)), ""
	case 1:
		return sides[0].Name, ""
	case 2:
		return sides[0].Name, sides[1].Name
	default:
		return fmt.Sprintf("%d teams", len(sides)), ""
	}
}

// Leave space for the two teams on the left.
func mapAndTag(mapName, tag string, space int) string {
	mapWidth := 8
	if space >= 50 {
		mapWidth = 10
	}
	tagWidth := min(16, 8+(space-35)/5)
	return "  " + fit(mapName, mapWidth) + "  " + fit(tag, tagWidth)
}
