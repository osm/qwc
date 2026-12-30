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

func TestModeKeysOnlyAffectDemos(t *testing.T) {
	m, src := serverModesModel(t)
	calls := src.serverCalls
	press(m, tea.KeyDown)
	for _, key := range []rune{tea.KeyLeft, tea.KeyRight, '<', '>'} {
		press(m, key)
		if m.count() != 3 || m.selectedServer().Name != "South" ||
			src.serverCalls != calls || src.gameCalls != 0 {
			t.Fatalf("mode key %d changed the live list", key)
		}
	}

	m.search("ada")
	if m.count() != 2 || src.serverCalls != calls {
		t.Fatal("live search should include all formats")
	}
	press(m, '3')
	press(m, '>')
	press(m, '1')
	if m.count() != 2 || m.demos.archive.Mode != "1on1" {
		t.Fatal("the demo filter affected live search results")
	}
}

func TestServerOrderWithinFormat(t *testing.T) {
	m, src := newTestModel(t)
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

	if got := previewText(m); !strings.Contains(got, "1on1") ||
		!strings.Contains(got, "North") ||
		!strings.Contains(got, "Pat") {
		t.Errorf("unexpected duel card: %s", got)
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
		!strings.Contains(previewText(m), "North") {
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
	if m.count() != 3 || m.feed.err != nil ||
		!m.feed.data.IncludeEmpty {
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
	if m.active != localTab {
		t.Fatal("expected Local Demos after reverse tab")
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
	if !strings.Contains(previewText(m), "112") ||
		!strings.Contains(previewText(m), "> Ada") {
		t.Error("missing player or frags on the selected card")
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
		press(m, '>')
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
		if m.list().Query != "" {
			t.Fatalf("tab %c: failed to clear query", tab)
		}
		if tab == '3' && m.demos.archive.Mode != "1on1" {
			t.Fatal("clearing search lost the demo mode")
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

			if k == '2' && !strings.Contains(lines[3], "Server") {
				t.Error("missing player server column")
			}
			if k == '1' && !strings.Contains(
				previewText(m), "Frags",
			) {
				t.Error("missing selected server roster")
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
