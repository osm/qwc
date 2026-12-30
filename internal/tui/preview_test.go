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

func previewText(m *Model) string {
	_, preview, _ := strings.Cut(ansi.Strip(m.View().Content), "├─")
	return preview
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
		strings.Index(got, "Kim") < strings.Index(got, "Top") ||
		m.servers.cursor != 0 {
		t.Fatalf("refresh lost server selection or frag order: %s", got)
	}

	press(m, tea.KeyRight)
	if previewText(m) != "" {
		t.Fatal("empty list should have no preview")
	}

	press(m, '3')
	if !strings.Contains(previewText(m), "Hub") ||
		strings.Contains(previewText(m), "South") {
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
	if p := previewText(m); !strings.Contains(p, "Player 1/8") ||
		!strings.Contains(p, "P6") ||
		strings.Contains(p, "9 min left") {
		t.Fatalf("missing compact roster: %s", p)
	}

	for range 8 {
		shift(m, tea.KeyDown)
	}
	if !strings.Contains(m.View().Content, "Ada") {
		t.Fatal("last player missing from preview")
	}
}

func TestServerPreviewTeamColumn(t *testing.T) {
	m, src := newTestModel(t)
	s := &src.servers[0]
	s.Players[0].Team = "blue"
	s.Teams = []quake.Team{{Name: "blue"}}
	press(m, 'r')

	for _, tab := range []rune{'1', '2'} {
		press(m, tab)
		preview := previewText(m)
		header := strings.Join(strings.Fields(preview), " ")
		if !strings.Contains(header, "Player Team Ping Frags") ||
			!strings.Contains(header, "Ada blue") {
			t.Fatalf("missing team on tab %c:\n%s", tab, preview)
		}

		press(m, tea.KeyDown)
		if !strings.Contains(previewText(m), "Team") {
			t.Error("unnamed team removed the Team column")
		}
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
	g.Server = "Berlin"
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
		"Berlin", "2026-01-02 14:30", "dm3", "4on4", "mix", "Player",
		"Team", "Eff", "P7", "P0",
	} {
		if !strings.Contains(preview, field) {
			t.Errorf("missing %q: %s", field, preview)
		}
	}

	if strings.Index(preview, "P7") > strings.Index(
		preview, "P0",
	) ||
		!strings.Contains(preview, "> P7") ||
		m.inStats() {
		t.Fatalf(
			"unexpected demo scoreboard: %s",
			preview,
		)
	}

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	if preview := previewText(m); !strings.Contains(
		preview, "Player 1/8",
	) ||
		!strings.Contains(preview, "P7") {
		t.Fatalf("compact demo: %s", preview)
	}

	for range 8 {
		shift(m, tea.KeyDown)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "> P0") {
		t.Fatal("last player missing from preview")
	}
}

func TestDemoPreviewSharesStats(t *testing.T) {
	m, src := newTestModel(t)
	load := keyCommand(m, '3')().(loadedMsg)
	game := &load.archive.Games[0]
	game.DemoHash = "demo"
	src.report.Players = []quake.PlayerStats{
		{Player: game.Players[0], Kills: 3, Deaths: 1},
	}

	_, fetch := m.Update(load)
	if fetch == nil ||
		m.status().text != "" ||
		!strings.Contains(previewText(m), "Frags") {
		t.Fatal("missing preview or unexpected loading banner")
	}

	press(m, tea.KeyEnter)
	m.Update(fetch())
	if !strings.Contains(m.View().Content, "75%") {
		t.Fatal("missing stats after expanding")
	}

	press(m, tea.KeyEsc)
	if !strings.Contains(previewText(m), "75%") || src.statsCalls != 1 {
		t.Fatal("expected the preview to reuse the report")
	}

	press(m, tea.KeyEnter)
	if src.statsCalls != 1 {
		t.Fatal("opening the same scoreboard fetched another report")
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
	if strings.Contains(previewText(m), "75%") {
		t.Fatal("displayed another game's report")
	}

	m.Update(selected())
	if !strings.Contains(previewText(m), "75%") || src.statsCalls != 2 {
		t.Fatal("expected efficiency for the current game")
	}

	press(m, tea.KeyUp)
	if !strings.Contains(previewText(m), "75%") {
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
	if !strings.Contains(previewText(m), "> Kim") ||
		m.demos.cursor != selected ||
		m.demos.top != top ||
		src.gameCalls != 1 {
		t.Fatal("shift+down moved beyond the roster")
	}

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	if !strings.Contains(previewText(m), "Player 2/2") ||
		!strings.Contains(previewText(m), "> Kim") {
		t.Fatal("resize hid the selected player")
	}

	shift(m, tea.KeyUp)
	if !strings.Contains(previewText(m), "> Ada") {
		t.Fatal("shift+up did not reveal the first player")
	}

	shift(m, tea.KeyDown)
	press(m, tea.KeyDown)
	if m.demos.cursor != selected+1 ||
		m.demos.roster.cursor != 0 ||
		!strings.Contains(previewText(m), "> Ada") {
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
			content, _, _ := strings.Cut(
				ansi.Strip(m.View().Content), "└─",
			)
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

func TestDividerSpacing(t *testing.T) {
	m, _ := newTestModel(t)
	for _, tab := range []rune{'1', '2', '3'} {
		press(m, tab)
		for _, size := range [][2]int{{44, 12}, {80, 24}, {80, 32}} {
			m.Update(
				tea.WindowSizeMsg{
					Width:  size[0],
					Height: size[1],
				},
			)

			content := ansi.Strip(m.View().Content)
			before, after, found := strings.Cut(content, "├─")
			if !found || !strings.Contains(before, "│ > ") {
				t.Fatalf(
					"divider or selection missing:\n%s",
					content,
				)
			}

			_, below, _ := strings.Cut(after, "\n")
			if size[1] == 12 {
				if !strings.Contains(
					strings.SplitN(below, "\n", 2)[0],
					"Map",
				) {
					t.Fatalf(
						"missing compact header:\n%s",
						content,
					)
				}
				continue
			}

			blank := "│" + strings.Repeat(" ", size[0]-2) + "│\n"
			if !strings.HasSuffix(before, blank) ||
				!strings.HasPrefix(below, blank+"│   Map") {
				t.Fatalf(
					"missing space around divider:\n%s",
					content,
				)
			}
			if size[1] == 32 && m.layout().Rows != 11 {
				t.Error("extra rows should go to the list")
			}
		}
	}
}
