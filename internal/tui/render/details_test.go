package render

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func demoPreviewList() (List, *quake.Game) {
	v := List{Tab: Demos, Mode: "4on4", Games: make([]quake.Game, 1)}
	g := &v.Games[0]
	g.Server = "Stockholm   QuakeWorld Arena"
	g.Time = time.Date(2026, 1, 2, 4, 5, 0, 0, time.Local)
	g.Map, g.Mode = "dm3", "4on4"
	g.Players = make([]quake.Player, 8)
	v.Roster.Players = g.Players
	return v, g
}

func TestTwoFullRosters(t *testing.T) {
	v, g := demoPreviewList()
	g.Teams = []quake.Team{
		{Name: "red", Frags: 149}, {Name: "blue", Frags: 137},
	}
	g.Tag = "4on4 ladder"
	for i := range g.Players {
		g.Players[i] = quake.Player{
			Name: fmt.Sprintf("P%d", i), Team: g.Teams[i%2].Name,
			Frags: 50 - i, Ping: 12,
		}
	}
	v.Games = append(v.Games, *g)
	v.Games[1].Map = "schloss"
	screen := Screen{List: v}
	if strings.Contains(screen.Draw(80, 23), "schloss") {
		t.Fatal("a preview must show at least one player")
	}
	view := ansi.Strip(screen.Draw(80, 24))
	if !strings.Contains(view, "schloss") ||
		!strings.Contains(view, "│    ... ") ||
		strings.Count(view, "P0") != 2 ||
		strings.Count(view, "P1") != 1 ||
		strings.Count(view, "P7") != 1 {
		t.Fatalf("expected a full roster and a preview:\n%s", view)
	}
	view = ansi.Strip(screen.Draw(80, 30))
	for _, text := range []string{
		"4on4 ladder", "Player ", "2026-01-02 04:05",
		"Team", "Frags", "Ping", "P0", "P7",
		"Stockholm QuakeWorld Arena",
	} {
		if strings.Count(view, text) != 2 {
			t.Errorf("expected %q on both cards:\n%s", text, view)
		}
	}
	lines := strings.Split(view, "\n")
	if len(lines) != 30 || lines[14] != "" || lines[28] != "" ||
		strings.Contains(view, "│    ... ") ||
		strings.Contains(lines[0], "1/2") ||
		!strings.HasPrefix(lines[1], "╔═") ||
		strings.Contains(view, "149:137") ||
		!strings.Contains(view, "dm3 ═╗") ||
		!strings.Contains(view, "schloss ─┐") {
		t.Errorf("wrong card order or map:\n%s", view)
	}
}

func TestCardRosterColumns(t *testing.T) {
	p := quake.Player{
		Name: "BLooD_DoG(D_P)", Team: "blue", Frags: -12, Ping: 36,
		Colors: quake.Colors{Top: 12, Bottom: 4, Set: true},
	}
	v, g := demoPreviewList()
	g.Players = []quake.Player{p}
	v.Roster.Players = g.Players
	g.Teams = []quake.Team{{Name: "red"}, {Name: "blue"}}
	for w := 39; w <= 103; w++ {
		lines := v.card(0).lines(w, 1)
		for _, line := range lines {
			if ansi.StringWidth(line) != w {
				t.Fatalf("overflow at %d: %s", w, line)
			}
		}
		head := ansi.Strip(lines[2])
		row := ansi.Strip(lines[3])
		pre, _, ok := strings.Cut(row, "blue")
		col, _, _ := strings.Cut(head, "Team")
		values := strings.Join(strings.Fields(row), " ")
		if !ok || !strings.Contains(head, "Frags  Player") ||
			!strings.Contains(row, "▀▀   -12  "+p.Name) ||
			values != "║ ▀▀ -12 "+p.Name+" blue 36 ║" ||
			ansi.StringWidth(pre) != ansi.StringWidth(col) {
			t.Fatalf("width %d:\n%s\n%s", w, head, row)
		}
	}
}

func TestLocalCardWithoutScores(t *testing.T) {
	r := quake.Round{Match: quake.Match{
		Mode: "ffa", Tag: "Roster",
		Players: []quake.Player{{Name: "Ada"}},
	}}
	v := List{Tab: LocalDemos, Recordings: []quake.Recording{
		{Rounds: []quake.Round{r}},
	}}
	check := func(header, row string) {
		t.Helper()
		lines := v.card(0).lines(39, 1)
		for i, want := range []string{header, row} {
			got := ansi.Strip(lines[2+i])
			if strings.Join(strings.Fields(got), " ") != want {
				t.Errorf("got %q, want %q", got, want)
			}
		}
	}
	check("║ Frags Player Ping ║", "║ - Ada - ║")

	v.Recordings[0].Rounds[0].Solo = &quake.SoloStats{
		Monsters: 11, TotalMonsters: 12, Secrets: 1, TotalSecrets: 2,
	}
	check("║ Player Monsters Secrets ║", "║ Ada 11/12 1/2 ║")
}

func TestServerCardLabels(t *testing.T) {
	s := quake.Server{
		Name: "  North   Arena (red vs. blue)", Status: "14 min left",
		Address: "192.0.2.1:27500", Capacity: 8,
		Match: quake.Match{
			Map: "dm4", Mode: "4on4", Tag: "4on4 ladder",
			Players: make([]quake.Player, 8),
		},
	}
	v := List{Servers: []quake.Server{s}, Roster: Roster{Cursor: -1}}
	for _, size := range [][2]int{{44, 12}, {60, 24}, {80, 30}, {120, 30}} {
		view := ansi.Strip(Screen{List: v}.Draw(size[0], size[1]))
		for _, want := range []string{
			"╔═ 4on4 ladder", "dm4 ═╗", "╚═ North Arena", "8/8 ═╝",
		} {
			if !strings.Contains(view, want) {
				t.Errorf("%q at %v:\n%s", want, size, view)
			}
		}
		for _, avoid := range []string{"14 min", s.Address, "red vs."} {
			if strings.Contains(view, avoid) {
				t.Errorf("unexpected %q at %v", avoid, size)
			}
		}
	}
}
