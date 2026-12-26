package render

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestServerColumns(t *testing.T) {
	s := quake.Server{Name: "North    Arena", Match: quake.Match{
		Mode:    "4on4",
		Tag:     "practice",
		Teams:   []quake.Team{{Name: "d2s"}, {Name: "mix"}},
		Players: []quake.Player{{Name: "Ada"}, {Name: "Kim"}},
	}}

	for _, w := range []int{38, 48, 54, 68, 74, 94} {
		teams := serverRow(s, w, false)
		header := serverRow(quake.Server{}, w, true)
		if !strings.Contains(teams, "practice") ||
			strings.Index(header, "Tag") != strings.Index(
				teams, "practice",
			) ||
			strings.Contains(header, "Mode") ||
			strings.Contains(teams, s.Mode) {
			t.Errorf(
				"wrong tag at %d:\n%s\n%s",
				w, header, teams,
			)
		}

		if !strings.HasPrefix(header, "Team ") ||
			strings.LastIndex(
				header, "Team",
			) != strings.Index(teams, "mix") {
			t.Errorf(
				"team headers misaligned at width %d: %s", w,
				header,
			)
		}

		duel := s
		duel.Mode, duel.PlayerMode, duel.Tag = "smash", "1on1", ""
		players := serverRow(duel, w, false)
		if strings.TrimSpace(
			players[strings.Index(header, "Tag"):strings.Index(
				header, "Players",
			)],
		) != "" {
			t.Errorf(
				"expected blank tag at width %d: %s", w,
				players,
			)
		}

		if !strings.HasPrefix(teams, "d2s ") ||
			!strings.HasPrefix(players, "Ada ") ||
			!strings.Contains(teams, "mix") ||
			strings.Index(teams, "mix") != strings.Index(
				players, "Kim",
			) ||
			ansi.StringWidth(teams) != w ||
			ansi.StringWidth(players) != w {
			t.Errorf(
				"misaligned server rows at %d:\n%s\n%s", w,
				teams, players,
			)
		}
	}
}

func TestLoneTeamUsesFirstColumn(t *testing.T) {
	match := quake.Match{
		Mode: "4on4", Map: "dm3", Players: make([]quake.Player, 2),
		Teams: []quake.Team{{}, {Name: "Book"}},
	}
	server := quake.Server{Match: match, Capacity: 8, Status: "Standby"}
	game := quake.Game{Match: match}

	for _, w := range []int{38, 74, 94} {
		for _, row := range []string{
			serverRow(server, w, false), gameRow(game, w, false),
		} {
			if !strings.HasPrefix(row, "Book ") ||
				strings.Count(row, "Book") != 1 ||
				ansi.StringWidth(row) != w {
				t.Errorf(
					"Book misplaced at %d: %q",
					w, row,
				)
			}
		}
	}

	if match.Teams[0].Name != "" || match.Teams[1].Name != "Book" {
		t.Fatal("drawing the list changed the feed order")
	}
}

func TestWaitingServerColumns(t *testing.T) {
	s := quake.Server{
		Match: quake.Match{Players: []quake.Player{{Name: "Ada"}}},
	}
	for _, mode := range []string{"duel", "ffa"} {
		s.Mode = mode
		got := strings.TrimRight(serverMatch(s, 30), " ")
		if got != "Ada" {
			t.Errorf("waiting %s = %q", mode, got)
		}
	}

	s.Mode = "4on4"
	s.Teams = []quake.Team{{}}
	if got := serverMatch(s, 30); got != strings.Repeat(" ", 30) {
		t.Errorf("unnamed team = %q", got)
	}
}

func TestGameColumns(t *testing.T) {
	match := quake.Match{
		Mode: "4on4", Tag: "practice",
		Teams: []quake.Team{
			{Name: "d2s", Frags: -2}, {Name: "mix", Frags: 21},
		},
		Players: []quake.Player{
			{Name: "a", Team: "d2s"}, {Name: "b", Team: "d2s"},
			{Name: "long player name", Team: "mix"},
			{Name: "d", Team: "mix"},
		},
	}

	stamp := time.Date(2026, 1, 2, 4, 5, 59, 0, time.Local)
	team := quake.Game{Time: stamp, Match: match}
	duel := quake.Game{
		Time: stamp,
		Match: quake.Match{
			Mode:  "1on1",
			Teams: match.Teams,
			Players: []quake.Player{
				{Name: "地LongName", Frags: 42},
				{Name: "Kim", Frags: 13},
			}}}

	for _, w := range []int{38, 48, 54, 74, 94} {
		checkGameColumns(t, team, duel, w)
	}

	if row := gameRow(team, 74, false); !strings.HasPrefix(row, "d2s ") ||
		strings.Contains(row, "-2") ||
		!strings.Contains(row, "practice") ||
		strings.Contains(row, "4on4") {
		t.Errorf("unexpected demo row: %s", row)
	}
}

func checkGameColumns(t *testing.T, team, duel quake.Game, w int) {
	t.Helper()
	header := gameRow(quake.Game{}, w, true)
	if strings.Contains(header, "Mode") ||
		strings.Contains(header, "Score") {
		t.Errorf("unexpected demo column: %q", header)
	}
	if !strings.HasPrefix(header, "Team ") ||
		strings.Count(header, "Team") != 2 {
		t.Fatalf("expected two Team columns in %q", header)
	}

	second := strings.LastIndex(header, "Team")
	for _, test := range []struct {
		game  quake.Game
		right string
	}{{team, "mix"}, {duel, "Kim"}} {
		line := gameRow(test.game, w, false)
		prefix, _, found := strings.Cut(line, test.right)
		if !found ||
			ansi.StringWidth(prefix) != second ||
			ansi.StringWidth(line) != w ||
			!strings.HasSuffix(line, "2026-01-02 04:05") ||
			strings.Contains(line, " vs ") {
			t.Errorf(
				"misaligned game row at %d:\n%s\n%s", w,
				header, line,
			)
		}
	}
}
func TestServerListStatus(t *testing.T) {
	for status, want := range map[string]string{
		"18 min left": "18 min",
		"Standby":     "Standby",
	} {
		row := serverRow(quake.Server{Status: status}, 74, false)
		if !strings.HasSuffix(strings.TrimSpace(row), want) {
			t.Errorf(
				"expected %q at end of server row %q", want,
				row,
			)
		}
	}
}
