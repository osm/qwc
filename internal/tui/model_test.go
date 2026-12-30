package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type testSource struct {
	servers     []quake.Server
	err         error
	serverCalls int
	gameCalls   int
	totalGames  int
	statsCalls  int
	report      quake.DemoStats
	statsErr    error
}

func (s *testSource) DemoStats(
	_ context.Context, hash string,
) (quake.DemoStats, error) {
	s.statsCalls++
	return s.report, s.statsErr
}

func (s *testSource) Servers(
	_ context.Context, all bool,
) ([]quake.Server, error) {
	s.serverCalls++
	rows := slices.Clone(s.servers)
	if all {
		rows = append(
			rows,
			quake.Server{
				Name:    "Empty",
				Address: "empty:1",
				Match:   quake.Match{Mode: "4on4"},
			},
		)
	}
	return rows, s.err
}

func (s *testSource) Games(
	_ context.Context, f quake.GameFilter, limit int,
) ([]quake.Game, error) {
	s.gameCalls++
	available := s.totalGames
	if available == 0 {
		available = browser.PageSize + 2
	}
	if f.Before != nil {
		available = int(f.Before.ID) - 1
	}

	rows := make([]quake.Game, min(limit, available))
	for i := range rows {
		rows[i] = quake.Game{
			ID:     int64(available - i),
			Server: "Hub",
			Time:   time.Unix(42, 0),
			Match: quake.Match{
				Mode: f.Mode,
				Map:  f.Map,
				Players: []quake.Player{
					{Name: "Ada", Frags: 112},
					{Name: "Kim", Frags: 104},
				}},
		}
	}

	return rows, s.err
}

func newTestModel(t *testing.T) (*Model, *testSource) {
	t.Helper()
	src := &testSource{servers: []quake.Server{
		{
			Name:        "North",
			Address:     "north:1",
			SpectateURL: "qw://north:1/spectate",
			Match: quake.Match{
				Mode:    "4on4",
				Map:     "dm4",
				Players: []quake.Player{{Name: "Ada"}},
			},
		},
		{
			Name:        "South",
			Address:     "south:2",
			SpectateURL: "qw://south:2/spectate",
			Match: quake.Match{
				Mode:    "4on4",
				Map:     "dm3",
				Players: []quake.Player{{Name: "Kim"}},
			},
		},
	}}

	reject := func(context.Context, string) error {
		t.Fatal("unexpected URL launch")
		return nil
	}

	m := New(t.Context(), src, Options{OpenURL: reject})
	t.Cleanup(m.Shutdown)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(m.Init()())
	return m, src
}

func send(m *Model, msg tea.Msg) {
	_, cmd := m.Update(msg)
	if cmd != nil {
		m.Update(cmd())
	}
}

func keyPress(key rune) tea.KeyPressMsg {
	msg := tea.KeyPressMsg{Code: key}
	if key >= ' ' && key <= '~' {
		msg.Text = string(key)
	}
	return msg
}

func press(m *Model, key rune) {
	send(m, keyPress(key))
}

func serverModesModel(t *testing.T) (*Model, *testSource) {
	t.Helper()
	m, src := newTestModel(t)
	src.servers[1].Mode = "2on2"
	src.servers = append(src.servers, quake.Server{
		Name:    "Duel",
		Address: "duel:1",
		Match: quake.Match{
			Mode:    "1on1",
			Map:     "dm4",
			Players: []quake.Player{{Name: "Ada"}},
		},
	})

	press(m, 'r')
	return m, src
}

func TestServerModes(t *testing.T) {
	m, src := serverModesModel(t)
	if m.count() != 3 ||
		!strings.Contains(
			viewLine(m, 0), "< [All]  1on1  2on2  4on4 >",
		) {
		t.Fatalf("expected All by default:\n%s", m.View().Content)
	}

	calls := src.serverCalls
	press(m, tea.KeyLeft)
	if m.count() != 1 || m.selectedServer().Name != "North" {
		t.Fatal("left from All should wrap to 4on4")
	}
	press(m, tea.KeyRight)
	if m.count() != 3 || m.selectedServer().Name != "North" {
		t.Fatal("returning to All should keep the selected server")
	}
	press(m, tea.KeyRight)
	if m.count() != 1 || !strings.Contains(m.View().Content, "[1on1]") {
		t.Fatal("right from All should select 1on1")
	}

	m.search("ada")
	if m.count() != 1 ||
		m.servers.rows[0].Name != "Duel" ||
		src.serverCalls != calls {
		t.Fatal("changing mode should filter locally")
	}

	press(m, tea.KeyRight)
	if m.count() != 0 || m.servers.query != "ada" || m.servers.cursor != 0 {
		t.Fatal("query should be combined with mode")
	}

	press(m, tea.KeyEsc)
	press(m, 'e')
	send(m, tickMsg{})
	if m.count() != 1 || m.servers.rows[0].Name != "South" {
		t.Fatal("lost 2on2 filter on refresh")
	}
}

func TestIndependentTabModes(t *testing.T) {
	m, _ := serverModesModel(t)
	press(m, tea.KeyLeft)
	press(m, tea.KeyLeft)
	press(m, '3')
	if m.demos.archive.Mode != "4on4" {
		t.Fatal("games should have an independent default")
	}

	press(m, tea.KeyRight)
	press(m, '1')
	if m.servers.mode != "2on2" || m.demos.archive.Mode != "1on1" {
		t.Fatal("switching tabs should preserve both modes")
	}

	press(m, tea.KeyLeft)
	if m.servers.mode != "1on1" || m.servers.rows[0].Name != "Duel" {
		t.Fatal("left did not move to the preceding server mode")
	}
}

func TestServerOrderWithinFormat(t *testing.T) {
	m, src := newTestModel(t)
	press(m, tea.KeyRight) // 1on1 includes different mods.
	src.servers[0].PlayerMode = "1on1"
	src.servers[0].Mode = "midair"
	src.servers[0].Players = append(
		src.servers[0].Players, quake.Player{Name: "Pat"},
	)
	src.servers[1].Mode = "1on1"

	press(m, 'r')
	if m.servers.rows[0].Name != "North" {
		t.Fatal("busiest server should come first")
	}

	header := strings.Trim(viewLine(m, 2), "│ ")
	if got := strings.Join(
		strings.Fields(ansi.Strip(header)), " ",
	); got != "Team Team Map Tag Players Status" {
		t.Errorf("unexpected server headers %q", got)
	}

	press(m, tea.KeyDown)
	calls := src.serverCalls
	press(m, 's')
	if src.serverCalls != calls ||
		m.servers.rows[0].Name != "North" ||
		m.servers.cursor != 1 {
		t.Fatal("s should leave the server list unchanged")
	}

	send(m, tickMsg{})
	m.search("dm")
	if m.servers.rows[0].Name != "North" ||
		strings.Trim(viewLine(m, 2), "│ ") != header {
		t.Fatal("player count order changed")
	}
}

func TestRefreshAndErrors(t *testing.T) {
	m, s := newTestModel(t)
	press(m, tea.KeyDown)
	s.servers[1].Players = append(
		s.servers[1].Players, quake.Player{Name: "New"},
	)

	send(m, tickMsg{})
	if m.servers.cursor != 0 || m.servers.rows[0].Name != "South" {
		t.Error("selected server lost on reorder")
	}

	s.err = errors.New("network failure")
	press(m, 'r')
	if m.count() != 2 ||
		!strings.Contains(m.View().Content, "network failure") {
		t.Error("expected an error alongside last good data")
	}

	s.err = nil
	press(m, 'e')
	if m.count() != 3 || m.servers.err != nil ||
		!m.servers.data.IncludeEmpty {
		t.Error("empty toggle or recovery failed")
	}

	s.servers = s.servers[:1]
	press(m, 'r')
	if m.servers.cursor != 0 || !strings.Contains(previewText(m), "North") {
		t.Error("preview lost the new selection")
	}
}

func TestBotJoiningOnRefresh(t *testing.T) {
	m, src := newTestModel(t)
	src.servers[0].Players = append(
		src.servers[0].Players, quake.Player{Bot: true},
	)

	send(m, tickMsg{})
	if m.count() != 1 ||
		m.servers.rows[0].Name != "South" ||
		!strings.Contains(previewText(m), "South") {
		t.Fatal("bot server or preview still visible")
	}

	press(m, 'e')
	if m.count() != 2 || m.servers.rows[1].Name != "Empty" {
		t.Fatal("bot server visible with empty servers")
	}
}

func TestSearchSurvivesTabs(t *testing.T) {
	m, s := newTestModel(t)
	press(m, '/')
	send(m, tea.PasteMsg{Content: "kim\n"})
	press(m, tea.KeyEnter)
	if m.count() != 1 || m.servers.rows[0].Name != "South" ||
		s.serverCalls != 1 {
		t.Fatal("server search should filter locally")
	}

	shift(m, tea.KeyTab)
	send(m, tickMsg{})
	if s.serverCalls != 1 || m.active != demosTab ||
		m.count() != browser.PageSize {
		t.Fatal("server refresh should pause on games")
	}

	press(m, '1')
	if m.list().Query != "kim" || m.count() != 1 {
		t.Error("lost server filter on tab switch")
	}

	press(m, tea.KeyEsc)
	if m.count() != 2 {
		t.Error("failed to clear search")
	}
}

func TestDemoScrollAcrossBatches(t *testing.T) {
	m, s := newTestModel(t)
	press(m, '3')

	for i := 1; i < browser.PageSize+2; i++ {
		press(m, tea.KeyDown)
		if m.demos.cursor != i {
			t.Fatalf("expected demo %d, got %d", i, m.demos.cursor)
		}
	}
	if m.demos.archive.Next != nil ||
		m.count() != browser.PageSize+2 ||
		m.demos.cursor != m.count()-1 {
		t.Error("expected to scroll into the last batch")
	}

	for range m.count() - 1 {
		press(m, tea.KeyUp)
	}
	if m.demos.cursor != 0 || s.gameCalls != 2 {
		t.Error("scrolling back should use already loaded games")
	}
}

func TestDemoSearchAndFrags(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	press(m, tea.KeyDown)

	press(m, '/')
	for _, r := range "map:dm4" {
		press(m, r)
	}
	press(m, tea.KeyEnter)
	if m.count() != browser.PageSize ||
		m.demos.cursor != 0 ||
		m.demos.archive.Games[0].Map != "dm4" {
		t.Error("archive query not applied")
	}

	press(m, tea.KeyEnter)
	if !m.inStats() || !strings.Contains(m.View().Content, "112") {
		t.Error("expected frags in the player stats")
	}
	press(m, tea.KeyEsc)
	if strings.Contains(viewLine(m, 3), "112") ||
		!strings.Contains(previewText(m), "112") {
		t.Error("player frags should appear only in the preview")
	}

	before := m.View().Content
	press(m, 's')
	if m.View().Content != before {
		t.Error("s should leave the demo list unchanged")
	}
}

func TestReopenSearchStartsEmpty(t *testing.T) {
	for _, tab := range []rune{'1', '3'} {
		m, _ := newTestModel(t)
		press(m, tab)
		press(m, tea.KeyRight)
		press(m, '/')
		send(m, tea.PasteMsg{Content: "ada"})
		press(m, tea.KeyEnter)

		press(m, '/')
		if !m.editing() ||
			m.editor.draft != "" ||
			m.list().Query != "ada" ||
			strings.Contains(viewLine(m, 0), "ada") {
			t.Fatalf(
				"tab %c: draft or query changed",
				tab,
			)
		}

		press(m, tea.KeyEsc)
		if m.list().Query != "ada" {
			t.Fatalf("tab %c: cancel lost the previous search", tab)
		}

		press(m, '/')
		send(m, tea.PasteMsg{Content: "kim"})
		press(m, tea.KeyEnter)
		if m.list().Query != "kim" {
			t.Fatalf(
				"tab %c: expected a replacement search, got %q",
				tab, m.list().Query,
			)
		}

		press(m, '/')
		press(m, tea.KeyEnter)
		if m.list().Query != "" ||
			!strings.Contains(viewLine(m, 0), "[1on1]") {
			t.Fatalf(
				"tab %c: clear lost mode",
				tab,
			)
		}
	}
}

func TestSupersededSearch(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	old := m.search("map:dm2")()
	latest := m.search("map:dm4")()

	m.Update(latest)
	m.Update(old)
	if m.demos.archive.Query != "map:dm4" {
		t.Error("late response replaced newer results")
	}
}

func TestResponsiveViews(t *testing.T) {
	m, s := newTestModel(t)
	s.servers[0].Name = strings.Repeat("地", 120)
	for i := range 40 {
		s.servers[0].Players = append(
			s.servers[0].Players,
			quake.Player{Name: fmt.Sprintf("player%d", i)},
		)
	}
	press(m, 'r')

	for _, size := range [][2]int{
		{44, 12}, {60, 16}, {80, 24}, {114, 18}, {164, 42},
	} {
		w, h := size[0], size[1]
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		for _, k := range []rune{
			'1', tea.KeyEnter, tea.KeyEnd, tea.KeyEsc, '2',
			tea.KeyDown, '3', tea.KeyDown, '/', tea.KeyEsc,
		} {
			press(m, k)
			v := m.View()
			lines := strings.Split(v.Content, "\n")
			if !v.AltScreen || len(lines) != h {
				t.Fatalf("height %d, want %d", len(lines), h)
			}
			for _, l := range lines {
				if ansi.StringWidth(l) > w {
					t.Errorf(
						"overflow at width %d: %s", w,
						l,
					)
				}
			}

			if (k == '1' || k == '2') &&
				(!strings.Contains(v.Content, "Frags") ||
					!strings.Contains(v.Content, "├─")) {
				t.Error("missing server roster pane")
			}
			if k == tea.KeyEnter && m.inStats() {
				t.Fatal("Enter changed server preview")
			}
		}
	}
}

func TestResizePromptBlocksHiddenActions(t *testing.T) {
	m, _ := newTestModel(t)
	m.servers.rows[0].QTVURL = "qw://1@tv.example:28000/qtvplay"
	m.Update(tea.WindowSizeMsg{Width: 42, Height: 10})

	press(m, tea.KeyEnter)
	press(m, 'q')
	send(m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	if m.inStats() || m.servers.cursor != 0 {
		t.Fatal("resize prompt should suspend browsing")
	}

	_, quit := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if quit == nil {
		t.Fatal("ctrl+c should work while the terminal is too small")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Fatal("expected quit command")
	}

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	press(m, tea.KeyDown)
	if m.servers.cursor != 1 {
		t.Fatal("expected browsing to resume")
	}
}

func viewLine(m *Model, index int) string {
	return strings.Split(ansi.Strip(m.View().Content), "\n")[index]
}
