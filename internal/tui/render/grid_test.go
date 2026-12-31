package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestServerName(t *testing.T) {
	for name, want := range map[string]string{
		"Arena (red vs. blue)":    "Arena",
		"Arena (EU) (rs vs mix)":  "Arena (EU)",
		"Arena (EU)":              "Arena (EU)",
		"Arena (red vs. blue) #1": "Arena (red vs. blue) #1",
	} {
		if got := serverName(name); got != want {
			t.Errorf("%q became %q, want %q", name, got, want)
		}
	}
}

func TestSharedMatchCardsOnShortTerminal(t *testing.T) {
	live, demos := List{Tab: Servers}, List{Tab: Demos, Mode: "2on2"}
	colors := quake.Colors{Top: 12, Bottom: 4, Set: true}
	for _, m := range []quake.Match{
		{Mode: "4on4", Map: "aerowalk", Players: []quake.Player{
			{Name: "13", Colors: colors, Ping: 41},
		}},
		{Mode: "2on2", Map: "ztndm3", Players: []quake.Player{
			{Name: "mazer", Team: "gg", Ping: 12},
			{Name: "niw", Team: "gg", Ping: 12},
			{Name: "stepcop", Team: "red", Ping: 50},
		}},
	} {
		live.Servers = append(live.Servers, quake.Server{Match: m})
		demos.Games = append(demos.Games, quake.Game{Match: m})
	}

	rows := func(v List) []string {
		view := Screen{List: v}.Draw(80, 18)
		lines := strings.Split(view, "\n")
		if len(lines) != 18 || lines[7] != "" || lines[16] != "" ||
			strings.Contains(lines[0], "1/2") ||
			strings.Count(view, "Player ") != 2 ||
			!strings.Contains(view, playerMark(colors)) ||
			!strings.Contains(lines[13], "stepcop") {
			t.Fatalf("unexpected match spacing:\n%s", view)
		}
		v.Cursor = 1
		next := Screen{List: v}.Draw(80, 18)
		moved := strings.Split(next, "\n")
		active, idle := highlight.Render("╔═ "), muted.Render("┌─ ")
		if !strings.HasPrefix(lines[1], active) ||
			!strings.HasPrefix(lines[8], idle) ||
			!strings.HasPrefix(moved[1], idle) ||
			!strings.HasPrefix(moved[8], active) ||
			!strings.HasPrefix(moved[15], highlight.Render("╚═ ")) {
			t.Fatalf("unexpected selection change:\n%s", next)
		}
		// On a shorter screen, keep the selected card at full spacing.
		short := ansi.Strip(Screen{List: v}.Draw(80, 12))
		card := ansi.Strip(strings.Join(moved[8:16], "\n"))
		if !strings.Contains(short, card) ||
			strings.Contains(short, "aerowalk") {
			t.Fatalf("squeezed the selected card:\n%s", short)
		}
		return lines
	}
	a, b := rows(live), rows(demos)
	// Only the controls and bottom borders differ between these tabs.
	for i := 1; i < len(a)-1; i++ {
		if i != 6 && i != 15 && a[i] != b[i] {
			t.Errorf("row %d differs:\n%s\n%s", i, a[i], b[i])
		}
	}
}

func TestGridBounds(t *testing.T) {
	long := strings.Repeat("地", 40)
	v, g := demoPreviewList()
	g.Map, g.Server, g.Tag = long, long, "4on4 official "+long
	g.Teams = []quake.Team{{Name: long}, {Name: "blue"}}
	for i := range g.Players {
		g.Players[i] = quake.Player{
			Name: long, Team: g.Teams[i%2].Name, Frags: -i,
		}
	}
	for range 15 {
		v.Games = append(v.Games, *g)
	}

	if v.Layout(103, 50).columns != 1 || v.Layout(104, 26).columns != 2 {
		t.Fatal("expected a single column below 104 cells")
	}
	for _, size := range [][2]int{
		{44, 12}, {44, 24}, {80, 24}, {100, 25}, {104, 26},
		{118, 27}, {119, 30}, {159, 38}, {160, 25}, {188, 42},
	} {
		w, h := size[0], size[1]
		l := v.Layout(w, h)
		view := Screen{List: v}.Draw(w, h)
		lines := strings.Split(view, "\n")
		cards := strings.Count(view, "Frags")
		if !l.IsGrid() || len(lines) != h || lines[h-2] != "" ||
			cards < l.Rows || cards > l.Rows+l.columns ||
			strings.Count(view, highlight.Render("╔═ ")) != 1 {
			t.Fatalf("unexpected grid at %v:\n%s", size, view)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > w {
				t.Fatalf("overflow at %v: %q", size, line)
			}
		}
	}
}

func TestLiveCardHeights(t *testing.T) {
	v := List{Servers: make([]quake.Server, 4)}
	for i, n := range []int{8, 4, 2, 1} {
		s := &v.Servers[i]
		s.Players = make([]quake.Player, n)
		s.Mode = []string{"4on4", "2on2", "ffa", "ffa"}[i]
		s.Name = []string{"North", "South", "East", "West"}[i]
	}
	view := ansi.Strip(Screen{List: v}.Draw(105, 24))
	lines := strings.Split(view, "\n")
	for _, tc := range []struct {
		col, top, bottom int
		name             string
	}{
		{0, 1, 13, "North"}, {1, 1, 9, "South"},
		{0, 15, 21, "East"}, {1, 11, 16, "West"},
	} {
		line := func(y int) string {
			x := tc.col * 53
			return ansi.Cut(lines[y], x, x+52)
		}
		side := "│"
		if tc.name == "North" {
			side = "║"
		}
		blank := side + strings.Repeat(" ", 50) + side
		if !strings.Contains(line(tc.bottom), tc.name) ||
			line(tc.bottom-1) != blank || line(tc.top+1) != blank ||
			!strings.Contains(line(tc.top+2), "Frags") ||
			!strings.Contains(line(tc.top+2), "Ping") ||
			!strings.Contains(line(tc.top+2), "Player") {
			t.Errorf("unexpected card for %s:\n%s", tc.name, view)
		}
		if tc.top > 1 && strings.TrimSpace(line(tc.top-1)) != "" {
			t.Errorf("missing gap above %s:\n%s", tc.name, view)
		}
	}
	if strings.Contains(view, " player") ||
		strings.ContainsAny(view, "├┤╠╣") {
		t.Error("unexpected count or separator on live cards")
	}

	v.Servers[1].Players = v.Servers[0].Players
	v.Servers[0].Players[7].Name = "Last"
	view = ansi.Strip(Screen{List: v}.Draw(80, 24))
	if strings.Count(view, "Last") != 1 ||
		!strings.Contains(view, "South") ||
		!strings.Contains(view, "│    ... ") {
		t.Errorf("expected a preview of the second 4on4:\n%s", view)
	}
}

func TestLiveScoreHidden(t *testing.T) {
	s := quake.Server{Match: quake.Match{
		Mode: "1on1", Map: "bravado",
		Players: []quake.Player{{Name: "Ada"}, {Name: "Pat"}},
	}, Capacity: 2}
	v := List{Servers: []quake.Server{s}}
	for _, w := range []int{44, 80, 107} {
		view := ansi.Strip(Screen{List: v}.Draw(w, 24))
		lines := strings.Split(view, "\n")
		header := strings.Join(strings.Fields(lines[3]), " ")
		if header != "║ Player Frags Ping ║" ||
			strings.Count(view, "Ada") != 1 ||
			strings.Count(view, "Pat") != 1 ||
			!strings.Contains(view, "2/2") {
			t.Errorf("unexpected live card at %d:\n%s", w, view)
		}
	}
}

func TestShortServerBesideLongRoster(t *testing.T) {
	v := List{Servers: make([]quake.Server, 7), Cursor: 2}
	for i, n := range []int{1, 4, 2, 2, 2, 1, 1} {
		v.Servers[i].Players = make([]quake.Player, n)
	}
	v.Servers[0].Name = "Berlin"
	v.Servers[1].Name = "ToT"
	v.Servers[6].Name = "Coop"

	screen := Screen{List: v}
	view := ansi.Strip(screen.Draw(106, 37))
	lines := strings.Split(view, "\n")
	// The second left card starts while the first right card is still
	// visible. The right border stays in place across the gap.
	if !strings.Contains(lines[6], "Berlin") ||
		!strings.HasPrefix(lines[7], strings.Repeat(" ", 53)+"│") ||
		!strings.HasPrefix(lines[8], "╔═") ||
		!strings.Contains(lines[9], "ToT") {
		t.Errorf("unexpected spacing between cards:\n%s", view)
	}

	// With gaps the two columns use 30 and 25 lines. Measuring each
	// pair by its taller card would push the last server offscreen.
	view = ansi.Strip(screen.Draw(106, 32))
	if !strings.Contains(view, "Coop") || strings.Count(view, "Ping") != 7 {
		t.Errorf("short columns wasted space:\n%s", view)
	}
}
