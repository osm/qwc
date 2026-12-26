package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestPlayerColumns(t *testing.T) {
	row := quake.ActivePlayer{
		Player: quake.Player{Name: "Ada", Team: "blue"},
		Server: &quake.Server{
			Name: "Berlin", Status: "18 min left", Capacity: 8,
			Match: quake.Match{
				Map: "dm3", Mode: "4on4", Tag: "2on2 +1",
			},
		},
	}
	long := row
	long.Name = strings.Repeat("地", 21)
	long.Server = &quake.Server{
		Match:  quake.Match{Tag: strings.Repeat("mix", 20)},
		Status: strings.Repeat("Standby", 20),
	}

	for width := 38; width <= 94; width++ {
		header := playerRow(quake.ActivePlayer{}, width, true)
		line := playerRow(row, width, false)
		truncated := playerRow(long, width, false)
		if ansi.StringWidth(header) != width ||
			ansi.StringWidth(line) != width ||
			ansi.StringWidth(truncated) != width {
			t.Fatalf("wrong player row width at %d", width)
		}

		if strings.Join(strings.Fields(line), " ") !=
			"Ada dm3 2on2 +1 18 min" {
			t.Fatalf("unexpected row at %d: %s", width, line)
		}

		for label, value := range map[string]string{
			"Player": "Ada", "Map": "dm3",
			"Tag": "2on2 +1", "Status": "18 min",
		} {
			col := strings.Index(header, label)
			if col < 0 || col != strings.Index(line, value) {
				t.Fatalf("%s at %d: %s", label, width, line)
			}
		}
	}
}

func TestPlayerNameWidth(t *testing.T) {
	row := quake.ActivePlayer{
		Player: quake.Player{Name: "0123456789abcdef"},
		Server: &quake.Server{Match: quake.Match{Map: "dm2"}},
	}
	for _, width := range []int{46, 74, 94} {
		line := playerRow(row, width, false)
		if !strings.HasPrefix(line, row.Name+"  dm2") {
			t.Errorf("misaligned map at %d: %s", width, line)
		}
	}
}
