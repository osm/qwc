package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/quake"
)

// Navigation never formats rows. Keep its measurements in sync with what
// the view displays at every breakpoint, including empty and missing data.
func TestDialogMeasurements(t *testing.T) {
	m, src := newTestModel(t)

	check := func(name string) {
		t.Helper()
		for _, height := range []int{
			12, 13, 15, 16, 17, 18, 20, 24, 32,
		} {
			m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
			d := m.dialogLayout()
			press(m, tea.KeyEnd)
			if m.position() != max(0, d.RowCount-d.VisibleRows) {
				t.Fatalf(
					"%s at height %d: unexpected scroll %d",
					name, height, m.position(),
				)
			}
		}
	}

	press(m, '3')
	g := &m.demos.archive.Games[0]
	g.DemoHash = "demo"
	press(m, tea.KeyEnter)
	check("no stats")

	for _, mode := range []string{"duel", "ctf", "team"} {
		src.report = quake.DemoStats{
			Mode: mode,
			Players: []quake.PlayerStats{
				{Player: m.demos.roster.selected()},
			},
		}
		press(m, 'r')
		check(mode)
	}
}
