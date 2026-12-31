package render

import (
	"cmp"
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

const gameTimeFormat = "2006-01-02 15:04"

type matchCard struct {
	quake.Match
	server, info string
	active       bool
	roster       Roster
	local        bool
	rosterOnly   bool
	solo         *quake.SoloStats
}

func (v List) card(i int) matchCard {
	c := matchCard{active: i == v.Cursor}
	switch v.Tab {
	case LocalDemos:
		d := v.Recordings[i]
		r := d.Preview()
		c.local, c.Match, c.solo = true, r.Match, r.Solo
		c.server, c.info = d.Filename(), localDate(d)
		c.rosterOnly = r.Tag == "Roster"
		c.Tag = ""
		if len(d.Rounds) == 0 {
			c.Tag = d.Status
		}
	case Demos:
		g := v.Games[i]
		c.Match, c.server = g.Match, serverName(g.Server)
		c.Mode = quake.NormalizeMode(g.Mode)
		c.info = g.Time.Local().Format(gameTimeFormat)
	default:
		s := &v.Servers[i]
		c.Match, c.server = s.Match, serverName(s.Name)
		c.Mode = s.PlayerFormat()
		c.info = serverSlots(s)
	}
	// Only the selected card owns a scroll position.
	if c.active && v.Roster.Players != nil {
		c.roster = v.Roster
	} else {
		c.roster = Roster{Players: c.RankedPlayers(), Cursor: -1}
	}
	return c
}

func localDate(d quake.Recording) string {
	if d.Date == "" {
		return "Undated"
	}
	if d.Estimated {
		return "≈" + d.Date
	}
	return d.Date
}

func (c matchCard) lines(w, rows int) []string {
	f := idleCard
	if c.active {
		f = activeFrame
	}
	width := rosterTextWidth(w)
	lines := f.rosterLines(w, rows, c.heading(width))
	mapName := ansi.Truncate(cmp.Or(c.Map, "-"), w/2-2, "...")
	title := gameLabel(c.Mode, c.Tag)
	lines[0] = f.top(w, title, bold.Render(mapName))
	lines[len(lines)-1] = f.bottom(
		w, muted.Render(c.server), muted.Render(c.info),
	)

	if rows == 0 {
		message := muted.Render("No players connected")
		if c.local {
			message = muted.Render("No recorded scoreboard")
		}
		lines[2] = f.row(lipgloss.PlaceHorizontal(
			w-4, lipgloss.Center, message,
		))
		return lines
	}
	start := 3
	players := visiblePlayers(len(c.Players), rows)
	if players < rows {
		marker := start + players
		if c.roster.Top+players >= len(c.Players) {
			marker = start
			start++
		}
		dots := muted.Render(fit("...", width))
		lines[marker] = f.row(blankMark + dots)
	}
	for row := range players {
		i := c.roster.Top + row
		text := strings.Repeat(" ", w-4)
		if i < len(c.roster.Players) {
			text = c.player(i, width)
		}
		lines[start+row] = f.row(text)
	}
	return lines
}

func gameLabel(mode, tag string) string {
	kind := strings.ToLower(tag)
	style := bold
	switch {
	case strings.Contains(kind, "official"):
		style = badge.Background(lipgloss.Color("#F2BE54"))
	case strings.Contains(kind, "ladder"):
		style = badge.Background(lipgloss.Color("#FA817B"))
	}
	return style.Render(gameTitle(mode, tag))
}

func (c matchCard) player(i, width int) string {
	p := c.roster.Players[i]
	if s := c.solo; s != nil {
		kills := tally(s.Monsters, s.TotalMonsters)
		secrets := tally(s.Secrets, s.TotalSecrets)
		row := soloRow(p.Name, kills, secrets, width)
		return playerRow(p.Colors, row, i == c.roster.Cursor)
	}
	team := teamName(p.Team, c.TeamColors(p))
	frags, ping := fmt.Sprint(p.Frags), fmt.Sprint(p.Ping)
	if c.rosterOnly {
		frags = "-"
	}
	if c.local && p.Ping <= 0 {
		ping = "-"
	}
	line := c.columns(frags, p.Name, team, ping, width)
	return playerRow(p.Colors, line, i == c.roster.Cursor)
}

func (c matchCard) heading(width int) string {
	if c.solo != nil {
		return soloRow("Player", "Monsters", "Secrets", width)
	}
	return c.columns("Frags", "Player", "Team", "Ping", width)
}

func tally(count, total int) string {
	return fmt.Sprintf("%d/%d", count, total)
}

func soloRow(name, kills, secrets string, width int) string {
	tail := fmt.Sprintf("  %8s  %7s", kills, secrets)
	return alignEnds(name, tail, width)
}

func (c matchCard) columns(
	frags, name, team, ping string, width int,
) string {
	nameWidth := width - fragWidth - pingWidth
	var teamColumn string
	if showsTeam(c.Mode) {
		nameWidth = width/2 - 2
		room := width - fragWidth - nameWidth - pingWidth
		gap := "  "
		if room < len("  Team") {
			gap = " "
		}
		teamColumn = gap + fit(team, room-len(gap))
	}
	return fragColumn(frags) + fit(name, nameWidth) +
		teamColumn + pingColumn(ping)
}
