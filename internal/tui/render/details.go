package render

import (
	"cmp"
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func (d *preview) serverDetails(s quake.Server, ranked []quake.Player) {
	if s.Name != s.Address {
		d.title = s.Name
	}
	d.subtitle = ansi.Truncate(s.Tag, d.width/3, "...")
	d.header = matchHeader(
		s.Match, "Status", cmp.Or(shortStatus(s.Status), "-"),
		d.width,
	)

	if d.rosterHeader(len(ranked)) {
		d.serverPlayers(ranked)
	}
}

func (d *preview) demoDetails(g quake.Game, board Roster) {
	d.title, d.subtitle = g.Server, g.Time.Local().Format(gameTimeFormat)
	label := ""
	if g.Tag != "" {
		label = "Tag"
	}
	d.header = matchHeader(g.Match, label, g.Tag, d.width)

	if d.rosterHeader(len(board.Players)) {
		d.demoPlayers(board, g.HasTeams())
	}
}

func (d preview) playerLabel(count int) string {
	if d.visible < count {
		position := d.top + d.visible
		if d.cursor >= d.top && d.cursor < d.top+d.visible {
			position = d.cursor + 1
		}
		return fmt.Sprintf("Player %d/%d", position, count)
	}
	return "Player"
}

func (d *preview) rosterHeader(players int) bool {
	d.title = cmp.Or(
		strings.Join(strings.Fields(d.title), " "), "Unknown server",
	)
	if d.headerGap {
		d.header = append(d.header, "")
	}

	if players == 0 {
		d.rows = []string{muted.Render("No players connected")}
	}
	return players > 0
}

func (d *preview) demoPlayers(board Roster, teamGame bool) {
	// Reserve a fifth of the row for efficiency and the gap after frags.
	effWidth := max(8, d.width/5)
	line := func(name, team, frags, eff string) string {
		tail := fmt.Sprintf("  %5s%*s", frags, effWidth, eff)
		return rosterColumns(name, team, tail, d.width)
	}

	team := ""
	if teamGame {
		team = "Team"
	}
	name := d.playerLabel(len(board.Players))
	heading := line(name, team, "Frags", "Eff")
	d.header = append(d.header, muted.Render(heading))

	for _, player := range board.Players {
		if teamGame {
			team = player.Team
		}
		eff := cmp.Or(board.Sheets[player].efficiency, "-")
		d.rows = append(
			d.rows,
			line(player.Name, team, fmt.Sprint(player.Frags), eff),
		)
	}
}

func (d *preview) serverPlayers(players []quake.Player) {
	line := func(name, team, ping, frags string) string {
		tail := fmt.Sprintf("  %4s  %7s", ping, frags)
		return rosterColumns(name, team, tail, d.width)
	}

	name := d.playerLabel(len(players))
	heading := line(name, "Team", "Ping", "Frags")
	d.header = append(d.header, muted.Render(heading))

	for _, p := range players {
		ping, frags := fmt.Sprint(p.Ping), fmt.Sprint(p.Frags)
		row := line(p.Name, p.Team, ping, frags)
		d.rows = append(d.rows, row)
	}
}

// Map and Player share a left edge. Mode and Team start at the same column.
func rosterColumns(left, middle, right string, width int) string {
	second := max(16, width/3+1)
	return fit(left, second-2) + "  " +
		alignEnds(middle, right, width-second)
}

func matchHeader(m quake.Match, label, value string, width int) []string {
	line := func(mapName, mode, last string) string {
		return rosterColumns(
			mapName, mode, "  "+ansi.Truncate(last, width/3, "..."),
			width,
		)
	}

	return []string{
		muted.Render(line("Map", "Mode", label)),
		line(cmp.Or(m.Map, "-"), cmp.Or(m.Mode, "-"), value),
	}
}
