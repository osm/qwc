package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/quake"
)

func TestScoreboardOrder(t *testing.T) {
	for _, view := range []tab{serverTab, demosTab} {
		m, _ := newTestModel(t)
		match := scoreboardMatch()
		if view == demosTab {
			press(m, '3')
			m.demos.archive.Games[1].Match = match
		} else {
			m.servers.rows[1].Match = match
		}

		press(m, tea.KeyDown)
		got := previewText(m)
		if strings.Contains(got, "blue 20 vs red 4") {
			t.Errorf("unexpected team totals:\n%s", got)
		}

		first, second, last := strings.Index(
			got, "Winner",
		), strings.Index(got, "Tied"), strings.Index(got, "Last")
		if first < 0 || first >= second || second >= last {
			t.Errorf(
				"players out of order in tab %d:\n%s", view,
				got,
			)
		}

		if match.Players[0].Name != "Last" ||
			match.Teams[0].Name != "red" {
			t.Error("preview mutated the match")
		}
	}
}

func TestEnterLeavesServerPreviewAlone(t *testing.T) {
	m, _ := newTestModel(t)
	before := previewText(m)
	press(m, tea.KeyEnter)
	if m.inStats() || previewText(m) != before {
		t.Fatal("Enter changed the server preview")
	}
}

func TestStatsFocus(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)

	for _, k := range []rune{tea.KeyTab, '/', tea.KeyUp, 'e', 'd'} {
		press(m, k)
	}
	if m.active != demosTab ||
		!m.inStats() ||
		m.editing() ||
		m.pane(demosTab).cursor != 1 {
		t.Error("input changed the list behind the dialog")
	}

	press(m, tea.KeyEsc)
	if m.inStats() || m.pane(demosTab).cursor != 1 {
		t.Error("Esc should return to the same selection")
	}
}

func scoreboardMatch() quake.Match {
	return quake.Match{
		Teams: []quake.Team{
			{Name: "red", Frags: 4}, {Name: "blue", Frags: 20},
		},
		Players: []quake.Player{
			{Name: "Last", Frags: -2, Team: "red"},
			{Name: "Winner", Frags: 20, Team: "blue"},
			{Name: "Tied", Frags: 6, Team: "red"},
		},
	}
}

func TestScoreboardScrollAndResize(t *testing.T) {
	m, src := newTestModel(t)
	for i := range 30 {
		src.servers[0].Players = append(
			src.servers[0].Players,
			quake.Player{Name: fmt.Sprintf("P%02d", i), Frags: 10},
		)
	}

	press(m, 'r')
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	for range 31 {
		shift(m, tea.KeyDown)
	}
	if m.servers.playerTop != 31-m.layout().PlayerRows() ||
		!strings.Contains(previewText(m), "Ada") {
		t.Fatal("last player on the server is unreachable")
	}

	m.Update(tea.WindowSizeMsg{Width: 92, Height: 48})
	if m.servers.playerTop != 31-m.layout().PlayerRows() ||
		!strings.Contains(previewText(m), "Ada") {
		t.Error("resize lost roster position")
	}

	press(m, tea.KeyDown)
	if m.servers.playerTop != 0 ||
		!strings.Contains(previewText(m), "Kim") {
		t.Fatal("new server retained scroll offset")
	}
}

func TestEmptyServerPreview(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, 'e')
	press(m, tea.KeyEnd)
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "No players connected") {
		t.Error("missing empty server state")
	}
}
