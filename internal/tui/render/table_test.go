package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestPlayerTableColumns(t *testing.T) {
	player := quake.ActivePlayer{
		Player: quake.Player{
			Name: "Ada", Team: "blue", Frags: 23, Ping: 19,
		},
		Server: &quake.Server{
			Name: "North", Capacity: 8,
			Match: quake.Match{
				Mode: "4on4", Map: "dm2", Tag: "4on4 ladder",
			},
		},
	}
	for _, tc := range []struct {
		width          int
		labels, values string
	}{
		{38, "Player Map Server", "Ada dm2 North"},
		{44, "Player Map Mode Server", "Ada dm2 4on4 North"},
		{
			60, "Player Map Mode Frags Ping Server",
			"Ada dm2 4on4 23 19 North",
		},
		{
			74, "Player Map Mode Team Frags Ping Server",
			"Ada dm2 4on4 blue 23 19 North",
		},
		{
			102, "Player Map Game Team Frags Ping Server Slots",
			"Ada dm2 4on4 ladder blue 23 19 North 0/8",
		},
	} {
		c := measureColumns(tc.width, []quake.ActivePlayer{player})
		head := c.row(quake.ActivePlayer{}, true)
		row := ansi.Strip(c.row(player, false))
		if strings.Join(strings.Fields(head), " ") != tc.labels ||
			strings.Join(strings.Fields(row), " ") != tc.values {
			t.Errorf("width %d:\n%s\n%s", tc.width, head, row)
		}
	}
}

func TestPlayerTableSelection(t *testing.T) {
	s := &quake.Server{Match: quake.Match{
		Mode: "4on4", Map: "dm2", Tag: "4on4 ladder",
	}}
	v := List{Tab: Players, Cursor: 1, Players: []quake.ActivePlayer{
		{Player: quake.Player{Name: "Ada", Team: "blue"}, Server: s},
		{Player: quake.Player{Name: "Kim", Team: "red"}, Server: s},
	}}
	lines := v.playerTable(72, 10)
	for _, line := range lines {
		if ansi.StringWidth(line) != 72 {
			t.Fatalf("misaligned directory: %s", line)
		}
	}
	blank := "║" + strings.Repeat(" ", 70) + "║"
	if ansi.Strip(lines[1]) != blank ||
		ansi.Strip(lines[len(lines)-2]) != blank {
		t.Fatal("missing padding inside the player table")
	}
	view := ansi.Strip(strings.Join(lines, "\n"))
	if !strings.HasPrefix(view, "╔═") || strings.Contains(view, "Online") ||
		!strings.Contains(view, " 2/2 ═╗") ||
		!strings.HasSuffix(view, "═╝") {
		t.Fatalf("unexpected player frame:\n%s", view)
	}
	if strings.Count(view, "> ") != 1 || !strings.Contains(view, "> Kim") {
		t.Fatalf("unexpected selection:\n%s", view)
	}

	p := &v.Players[v.Cursor]
	p.Colors = quake.Colors{Top: 12, Bottom: 4, Set: true}
	row := measureColumns(74, v.Players).row(*p, false)
	want := playerMark(p.Colors) + selectedPlayer.Render(ansi.Strip(row))
	edge := highlight.Render("║")
	if got := v.playerTable(80, 10)[4]; got != edge+" "+want+" "+edge {
		t.Errorf("selected player lost colors or highlight: %q", got)
	}
}
