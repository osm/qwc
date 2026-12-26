package render

import (
	"fmt"
	"slices"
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

func TestDemoPreviewHeader(t *testing.T) {
	v, _ := demoPreviewList()
	for _, size := range [][2]int{{44, 12}, {80, 20}, {80, 24}} {
		d := v.preview(MeasureList(size[0], size[1], v.Mode, true))
		header := slices.DeleteFunc(
			d.header,
			func(line string) bool { return line == "" },
		)
		if len(header) != 3 {
			t.Fatalf(
				"unexpected demo header at %v: %q", size,
				header,
			)
		}

		title := ansi.Strip(d.divider())
		if !strings.HasPrefix(title, "├─ Stockholm ") ||
			!strings.HasSuffix(title, " 2026-01-02 04:05 ─┤") ||
			ansi.StringWidth(title) != d.width+6 {
			t.Errorf(
				"unexpected server and date at %v: %q", size,
				title,
			)
		}

		labels, values := ansi.Strip(header[0]), ansi.Strip(header[1])
		if !strings.HasPrefix(labels, "Map") ||
			!strings.HasPrefix(values, "dm3") ||
			strings.Join(
				strings.Fields(labels), " ",
			) != "Map Mode" ||
			strings.Join(
				strings.Fields(values), " ",
			) != "dm3 4on4" ||
			strings.Index(labels, "Mode") != strings.Index(
				values, "4on4",
			) {
			t.Errorf(
				"misaligned demo details at %v:\n%s\n%s",
				size, labels, values,
			)
		}

		if d.visible < 1 || (size[1] >= 21 && d.visible < 8) {
			t.Errorf(
				"only %d players visible at %v", d.visible,
				size,
			)
		}
	}
}

func TestDemoPreviewTag(t *testing.T) {
	v, g := demoPreviewList()
	g.Tag = "4on4 ladder"
	g.Teams = []quake.Team{{Name: "red"}, {Name: "blue"}}

	for _, w := range []int{44, 80} {
		d := v.preview(MeasureList(w, 24, v.Mode, true))
		header := slices.DeleteFunc(
			d.header,
			func(line string) bool { return line == "" },
		)

		labels, values := ansi.Strip(header[0]), ansi.Strip(header[1])
		players := ansi.Strip(header[2])
		if !strings.HasSuffix(labels, "Tag") ||
			strings.Join(
				strings.Fields(players), " ",
			) != "Player Team Frags Eff" ||
			strings.Index(labels, "Map") != strings.Index(
				players, "Player",
			) ||
			strings.Index(labels, "Mode") != strings.Index(
				players, "Team",
			) ||
			ansi.StringWidth(values) != d.width ||
			!strings.Contains(values, "4on4 l") {
			t.Errorf("misaligned demo columns at %d: %q", w, header)
		}
	}
}

func TestDemoRosterColumns(t *testing.T) {
	player := quake.Player{Name: "BLooD_DoG(D_P)", Team: "blue", Frags: 91}
	board := Roster{
		Players: []quake.Player{player},
		Sheets:  map[quake.Player]Sheet{player: {efficiency: "100%"}},
	}

	for width := 38; width <= 94; width++ {
		d := preview{width: width}
		d.demoPlayers(board, true)

		labels, row := ansi.Strip(d.header[0]), d.rows[0]
		if !strings.HasPrefix(row, player.Name) ||
			strings.Index(row, "blue") != strings.Index(
				labels, "Team",
			) ||
			strings.Index(row, "91")+2 != strings.Index(
				labels, "Frags",
			)+5 ||
			!strings.HasSuffix(row, "100%") ||
			!strings.HasSuffix(labels, "Eff") ||
			ansi.StringWidth(row) != width ||
			ansi.StringWidth(labels) != width {
			t.Fatalf(
				"misaligned demo roster at %d cells:\n%s\n%s",
				width, labels, row,
			)
		}

		gap := strings.Index(row, "100%") - strings.Index(row, "91") - 2
		if gap < 4 || (width >= 74 && gap < 10) {
			t.Errorf(
				"frags gap %d at width %d",
				gap, width,
			)
		}
	}
}

func TestServerPreviewHeader(t *testing.T) {
	s := &quake.Server{}
	v := List{Mode: "4on4", SelectedServer: s}
	s.Map = "dm4"
	s.Name, s.Address = "  North   Arena (red vs. blue)", "192.0.2.1:27500"
	s.Mode, s.Tag, s.Status = "4on4", "4on4 ladder", "14 min left"
	s.Capacity = 8
	s.Teams = []quake.Team{
		{Name: "red", Frags: 175}, {Name: "blue", Frags: 203},
	}

	s.Players = make([]quake.Player, 8)
	for i := range s.Players {
		s.Players[i] = quake.Player{
			Name:  fmt.Sprintf("P%d", i),
			Team:  s.Teams[i%2].Name,
			Frags: 50 - i,
		}
	}
	v.Roster = Roster{Players: s.Players, Cursor: -1}

	for _, size := range [][2]int{{80, 24}, {60, 24}, {44, 12}} {
		d := v.preview(MeasureList(size[0], size[1], v.Mode, true))
		checkServerHeader(t, d, s, size)
		checkServerColumns(t, d, size)
		if size[1] >= 24 && d.visible < 8 {
			t.Errorf("expected full roster at %v", size)
		}
	}

	s.Tag = ""
	if top := ansi.Strip(
		v.preview(MeasureList(44, 12, v.Mode, true)).divider(),
	); !strings.HasPrefix(
		top, "├─ North Arena (red vs. blue) ─",
	) ||
		!strings.HasSuffix(top, "──┤") {
		t.Errorf("unexpected border without a tag: %q", top)
	}
}

func checkServerHeader(t *testing.T, d preview, s *quake.Server, size [2]int) {
	t.Helper()
	header := ansi.Strip(strings.Join(d.header, "\n"))
	for _, field := range []string{
		"Watching", "Score", " vs ", "Tag", s.Tag, "Players", "8/8",
	} {
		if strings.Contains(header, field) {
			t.Errorf(
				"unexpected %q in server summary at %v:\n%s",
				field, size, header,
			)
		}
	}

	top := ansi.Strip(d.divider())
	if !strings.HasPrefix(top, "├─ North Arena ") ||
		!strings.HasSuffix(top, " 4on4 ladder ─┤") ||
		ansi.StringWidth(top) != d.width+6 ||
		strings.Contains(top, s.Address) ||
		strings.Contains(header, "North Arena") {
		t.Errorf("unexpected server title: %s", top)
	}

	rows := slices.DeleteFunc(
		strings.Split(header, "\n"),
		func(line string) bool { return line == "" },
	)
	if len(rows) != 3 ||
		strings.Join(
			strings.Fields(rows[0]), " ",
		) != "Map Mode Status" ||
		strings.Join(
			strings.Fields(rows[1]), " ",
		) != "dm4 4on4 14 min" ||
		!strings.HasPrefix(rows[2], "Player") ||
		!strings.HasSuffix(
			strings.Join(strings.Fields(rows[2]), " "),
			"Team Ping Frags",
		) ||
		!strings.HasSuffix(rows[0], "Status") ||
		!strings.HasSuffix(rows[1], "14 min") ||
		ansi.StringWidth(rows[0]) != d.width ||
		ansi.StringWidth(rows[1]) != d.width {
		t.Errorf("misaligned server fields at %v:\n%s", size, header)
	}
}

func checkServerColumns(t *testing.T, d preview, size [2]int) {
	t.Helper()
	header := ansi.Strip(strings.Join(d.header, "\n"))
	column := -1
	for _, line := range strings.Split(header, "\n") {
		for _, label := range []string{"Map", "dm4", "Player "} {
			if strings.Contains(line, label) &&
				!strings.HasPrefix(line, label) {
				t.Errorf(
					"misaligned %s at %v: %q", label,
					size, line,
				)
			}
		}

		if strings.Contains(line, "Ping") &&
			!strings.HasSuffix(line, "Frags") {
			t.Errorf(
				"unexpected frags header at %v: %q", size,
				line,
			)
		}
		if ansi.StringWidth(line) > d.width {
			t.Errorf("overflow at %v: %s", size, line)
		}

		for _, label := range []string{"Mode", "4on4", "Team"} {
			if index := strings.Index(line, label); index >= 0 {
				if column >= 0 && column != index {
					t.Errorf(
						"misaligned %s at %v", label,
						size,
					)
				}
				column = index
			}
		}
	}

	if strings.Index(d.rows[0], "red") != column {
		t.Errorf("team name misaligned at %v", size)
	}
}
