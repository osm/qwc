package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestPlayerDirectoryWidths(t *testing.T) {
	long := strings.Repeat("地", 40)
	s := &quake.Server{Name: long, Match: quake.Match{
		Mode: "4on4", Map: long, Tag: "4on4 official " + long,
		Players: []quake.Player{{Name: long, Team: long}},
	}}
	v := List{Tab: Players, Players: []quake.ActivePlayer{
		{Player: s.Players[0], Server: s},
	}}
	for w := 44; w <= 162; w++ {
		for _, h := range []int{12, 14, 24, 40} {
			view := Screen{List: v}.Draw(w, h)
			plain := ansi.Strip(view)
			if strings.Count(plain, "\n") != h-1 ||
				strings.Count(plain, ">     0  地") != 1 {
				t.Fatalf("at %dx%d:\n%s", w, h, plain)
			}
			for line := range strings.SplitSeq(view, "\n") {
				if ansi.StringWidth(line) > w {
					t.Fatalf("at %dx%d: %s", w, h, line)
				}
			}
		}
	}
}

func TestPlayerNameWidth(t *testing.T) {
	row := quake.ActivePlayer{
		Player: quake.Player{Name: "0123456789abcdef"},
		Server: &quake.Server{Match: quake.Match{Map: "dm2"}},
	}
	for _, width := range []int{46, 62, 74, 94} {
		cols := measureColumns(width, []quake.ActivePlayer{row})
		line := cols.row(row, false)
		fields := strings.Join(strings.Fields(line), " ")
		if !strings.HasPrefix(fields, "0 "+row.Name+" dm2") {
			t.Errorf("misaligned map at %d: %s", width, line)
		}
	}
}
