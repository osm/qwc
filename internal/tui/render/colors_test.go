package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestLiveShirtAndPants(t *testing.T) {
	for index := 0; index <= 16; index++ {
		c := quake.Colors{Top: index, Bottom: 16 - index, Set: true}
		mark := playerMark(c)
		if ansi.StringWidth(mark) != 3 || ansi.Strip(mark) != "▀▀ " {
			t.Errorf("wrong mark for color %d: %q", index, mark)
		}
	}
	if playerMark(quake.Colors{}) != "   " {
		t.Error("an absent color is not color zero")
	}

	p := quake.Player{
		Name: "Ada", Team: "red",
		Colors: quake.Colors{Top: 12, Bottom: 4, Set: true},
	}
	blue := quake.Colors{Top: 13, Bottom: 13, Set: true}
	s := quake.Server{Match: quake.Match{
		Mode: "2on2", Players: []quake.Player{p, {Name: "B"}},
		Teams: []quake.Team{{Name: "red", Colors: blue}, {Name: "gg"}},
	}}
	v := List{Servers: []quake.Server{s}}
	view := Screen{List: v}.Draw(80, 24)
	if !strings.Contains(view, "38;2;255;204;0;48;2;136;0;0m▀▀") ||
		strings.Count(view, "38;2;136;136;255mred") != 1 {
		t.Errorf("expected shirt, pants and blue labels: %q", view)
	}
	v.Servers[0].PlayerMode = "1v1"
	view = Screen{List: v}.Draw(80, 24)
	if !strings.Contains(view, playerMark(p.Colors)) ||
		strings.Contains(view, "red") {
		t.Errorf("duel should show only player colors: %q", view)
	}
}
