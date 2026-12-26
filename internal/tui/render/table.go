package render

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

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
	case Players:
		return playerRow(v.Players[i], width, false)
	case Demos:
		return gameRow(v.Games[i], width, false)
	default:
		return serverRow(v.Servers[i], width, false)
	}
}

func (v List) columnNames(width int) string {
	switch v.Tab {
	case Players:
		return playerRow(quake.ActivePlayer{}, width, true)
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

func playerRow(p quake.ActivePlayer, width int, header bool) string {
	name, mapName, tag, status := "Player", "Map", "Tag", "Status"
	if !header {
		s := p.Server
		name, mapName, tag, status = p.Name, s.Map, s.Tag, s.Status
	}

	tail := statusColumn(status)
	// Reserve two gaps and at least five cells for Map and seven for Tag.
	space := width - ansi.StringWidth(tail) - 4
	nameWidth := min(16, space-12)
	space -= nameWidth
	mapWidth := min(space/2, space-7)

	return fit(name, nameWidth) + "  " + fit(mapName, mapWidth) +
		"  " + fit(tag, space-mapWidth) + tail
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
