package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func selectedRow(frags int, name string) string {
	return fmt.Sprintf("> %5d  %s", frags, name)
}

func previewText(m *Model) string {
	var rows []string
	var left, right int
	for line := range strings.SplitSeq(ansi.Strip(m.View().Content), "\n") {
		if before, rest, ok := strings.Cut(line, "╔"); ok {
			left = ansi.StringWidth(before)
			title, _, _ := strings.Cut(rest, "╗")
			right = left + ansi.StringWidth(title) + 2
		}
		if right == 0 {
			continue
		}
		row := ansi.Cut(line, left, right)
		rows = append(rows, row)
		if strings.HasSuffix(row, "╝") {
			break
		}
	}
	return strings.Join(rows, "\n")
}

func TestServerPreviewFollowsSelection(t *testing.T) {
	m, src := newTestModel(t)
	if got := previewText(m); !strings.Contains(got, "North") ||
		!strings.Contains(got, "Ada") {
		t.Fatalf("initial preview: %s", got)
	}

	press(m, tea.KeyDown)
	src.servers[1].Players = append(
		src.servers[1].Players, quake.Player{Name: "Top", Frags: 50},
	)
	send(m, tickMsg{})
	got := previewText(m)
	if !strings.Contains(got, "South") ||
		!strings.Contains(got, "Top") ||
		strings.LastIndex(got, "Kim") < strings.LastIndex(got, "Top") ||
		m.servers.cursor != 0 {
		t.Fatalf("refresh lost server selection or frag order: %s", got)
	}

	m.search("missing")
	if previewText(m) != "" {
		t.Fatal("empty list should have no preview")
	}

	press(m, '3')
	if !strings.Contains(previewText(m), "Hub") ||
		strings.Contains(viewLine(m, m.height-1), "Hub") {
		t.Fatal("expected the demo preview after switching tabs")
	}
}

func TestServerPreviewHeight(t *testing.T) {
	m, src := newTestModel(t)
	src.servers[0].Teams = []quake.Team{{Name: "red"}, {Name: "blue"}}
	src.servers[0].Status = "9 min left"
	for i := range 7 {
		src.servers[0].Players = append(
			src.servers[0].Players,
			quake.Player{Name: fmt.Sprintf("P%d", i), Frags: i + 1},
		)
	}

	press(m, 'r')
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if p := previewText(m); !strings.Contains(p, "P6") ||
		!strings.Contains(p, "Ada") {
		t.Fatalf("full roster expected: %s", p)
	}

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	if p := previewText(m); !strings.Contains(p, "║    ... ") ||
		!strings.Contains(p, "P6") ||
		strings.Contains(p, "P3") ||
		strings.Contains(p, "9 min left") {
		t.Fatalf("missing compact roster: %s", p)
	}

	for range 8 {
		shift(m, tea.KeyDown)
	}
	p := previewText(m)
	if !strings.Contains(p, "Ada") ||
		!strings.HasPrefix(strings.Split(p, "\n")[3], "║    ... ") {
		t.Fatal("last player missing from preview")
	}
}

func TestServerPreviewTeamColumn(t *testing.T) {
	m, src := newTestModel(t)
	s := &src.servers[0]
	s.Players[0].Team = "blue"
	s.Teams = []quake.Team{{Name: "blue"}}
	press(m, 'r')

	preview := previewText(m)
	header := strings.Join(strings.Fields(preview), " ")
	if !strings.Contains(header, "Frags Player Team Ping") ||
		!strings.Contains(header, "Ada blue") {
		t.Fatalf("missing team on server card:\n%s", preview)
	}
	press(m, tea.KeyDown)
	if !strings.Contains(previewText(m), "Team") {
		t.Error("unnamed team removed the Team column")
	}
	press(m, '2')
	if !strings.Contains(viewLine(m, 3), "Team") ||
		!strings.Contains(viewLine(m, 4), "blue") {
		t.Error("missing team in Players")
	}
}

func TestServerPreviewActions(t *testing.T) {
	m, _ := newTestModel(t)
	var opened string
	m.openURL = captureLink(&opened)

	press(m, 'v')
	if opened != m.servers.rows[0].SpectateURL || m.inStats() {
		t.Fatal("expected spectate directly from preview")
	}

	press(m, 'e')
	press(m, tea.KeyEnd)
	if !strings.Contains(previewText(m), "No players connected") {
		t.Fatal("missing empty roster")
	}
}

func TestDemoPreviewFollowsSelection(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	g := &m.demos.archive.Games[1]
	g.Server = "Berlin   Arena (red vs. blue)"
	g.Map, g.Tag = "dm3", "mix"
	g.Teams = []quake.Team{{Name: "red"}, {Name: "blue"}}
	g.Time = time.Date(2026, 1, 2, 14, 30, 0, 0, time.Local)

	g.Players = nil
	for i := range 8 {
		g.Players = append(
			g.Players,
			quake.Player{
				Name:  fmt.Sprintf("P%d", i),
				Team:  g.Teams[i%2].Name,
				Frags: i,
			},
		)
	}

	press(m, tea.KeyDown)
	preview := previewText(m)
	for _, field := range []string{
		"2026-01-02 14:30", "dm3", "4on4", "mix", "Player", "Frags",
		"Team", "Ping", "P7", "P0", "╚═ Berlin Arena ═",
	} {
		if !strings.Contains(preview, field) {
			t.Errorf("missing %q: %s", field, preview)
		}
	}

	if strings.Index(preview, "P7") > strings.Index(
		preview, "P0",
	) ||
		!strings.Contains(preview, selectedRow(7, "P7")) ||
		m.inStats() {
		t.Fatalf(
			"unexpected demo scoreboard: %s",
			preview,
		)
	}

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	if preview := previewText(m); !strings.Contains(preview, "║    ... ") ||
		!strings.Contains(preview, selectedRow(7, "P7")) {
		t.Fatalf("compact demo: %s", preview)
	}

	for i := 6; i >= 0; i-- {
		shift(m, tea.KeyDown)
		name := fmt.Sprintf("P%d", i)
		if !strings.Contains(previewText(m), selectedRow(i, name)) {
			t.Fatalf("selected player P%d is hidden", i)
		}
	}
}

func TestLoadingStatsKeepsDemoCardUnchanged(t *testing.T) {
	m, src := newTestModel(t)
	load := keyCommand(m, '3')().(loadedMsg)
	game := &load.archive.Games[0]
	game.DemoHash = "demo"
	src.report.Players = []quake.PlayerStats{
		{Player: game.Players[0], Kills: 3, Deaths: 1},
	}

	_, fetch := m.Update(load)
	before := previewText(m)
	if fetch == nil ||
		m.status().text != "" ||
		!strings.Contains(before, "Frags") {
		t.Fatal("missing preview or unexpected loading banner")
	}

	press(m, tea.KeyEnter)
	m.Update(fetch())
	if !strings.Contains(m.View().Content, "75%") {
		t.Fatal("missing stats after expanding")
	}

	press(m, tea.KeyEsc)
	if after := previewText(m); after != before {
		t.Fatalf("stats changed the card:\n%s\n%s", before, after)
	}

	press(m, tea.KeyEnter)
	if src.statsCalls != 1 || !strings.Contains(m.View().Content, "75%") {
		t.Fatal("expected the dialog to reuse the report")
	}
}

func TestDemoPreviewSkipsIntermediateRows(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	for i := range 3 {
		m.demos.archive.Games[i+1].DemoHash = fmt.Sprint(i)
	}
	src.report.Players = []quake.PlayerStats{
		{Player: m.gameAtCursor().Players[0], Kills: 3, Deaths: 1},
	}

	skipped := keyCommand(m, tea.KeyDown)
	next := keyCommand(m, tea.KeyDown)
	if msg := skipped(); msg != nil || src.statsCalls != 0 {
		t.Fatal("requested stats while scrolling")
	}

	late := next()
	selected := keyCommand(m, tea.KeyDown)
	m.Update(late)
	if m.demos.stats.report != nil {
		t.Fatal("accepted another game's report")
	}

	m.Update(selected())
	if m.demos.stats.report == nil || src.statsCalls != 2 {
		t.Fatal("expected a report for the current game")
	}

	press(m, tea.KeyUp)
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "75%") {
		t.Fatal("missing report on previous row")
	}
}

func shift(m *Model, key rune) {
	send(m, tea.KeyPressMsg{Code: key, Mod: tea.ModShift})
}

func TestPlayerSelectionIndependentOfDemo(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	press(m, tea.KeyDown)
	selected, top := m.demos.cursor, m.demos.top

	shift(m, tea.KeyDown)
	shift(m, tea.KeyDown)
	if !strings.Contains(previewText(m), selectedRow(104, "Kim")) ||
		m.demos.cursor != selected ||
		m.demos.top != top ||
		src.gameCalls != 1 {
		t.Fatal("shift+down moved beyond the roster")
	}

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	if !strings.Contains(previewText(m), selectedRow(104, "Kim")) ||
		!strings.Contains(previewText(m), "Ada") {
		t.Fatal("resize hid the selected player")
	}

	shift(m, tea.KeyUp)
	if !strings.Contains(previewText(m), selectedRow(112, "Ada")) {
		t.Fatal("shift+up did not reveal the first player")
	}

	shift(m, tea.KeyDown)
	press(m, tea.KeyDown)
	if m.demos.cursor != selected+1 ||
		m.demos.roster.cursor != 0 ||
		!strings.Contains(previewText(m), selectedRow(112, "Ada")) {
		t.Fatal("next demo should select the highest fragger")
	}
}

func TestShortcutsOnlyBelowFrame(t *testing.T) {
	m, _ := watchModel(t)
	for _, tab := range []rune{'1', '2', '3'} {
		press(m, tab)
		if tab == '3' {
			m.demos.archive.Games[0].DemoHash = "demo"
		}

		for _, height := range []int{24, 32} {
			m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
			view := ansi.Strip(m.View().Content)
			content := view[:strings.LastIndex(view, "\n")]
			for _, hint := range []string{
				"[v] spectate", "[t] qtv", "[w] web",
				"[c] copy", "[d] download", "[o] play",
				"[enter] details", "[<] [>] mode",
			} {
				if strings.Contains(content, hint) {
					t.Errorf(
						"unexpected %q in split view",
						hint,
					)
				}
			}
		}
	}
}

func TestSingleColumnMatchCards(t *testing.T) {
	m, _ := newTestModel(t)
	for _, tab := range []rune{'1', '3'} {
		press(m, tab)
		for _, size := range [][2]int{
			{44, 12}, {80, 24}, {80, 32}, {103, 26},
		} {
			w, h := size[0], size[1]
			m.Update(tea.WindowSizeMsg{Width: w, Height: h})
			view := m.View().Content
			if !m.layout().IsGrid() ||
				strings.Count(view, "╔") != 1 {
				t.Fatalf("bad layout at %v:\n%s", size, view)
			}
			card := previewText(m)
			for line := range strings.SplitSeq(card, "\n") {
				if ansi.StringWidth(line) != w {
					t.Fatalf("misaligned card: %q", line)
				}
			}
		}
	}
}
