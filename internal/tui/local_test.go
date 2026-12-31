package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/app"
	"github.com/osm/qwc/internal/quake"
)

func recordings() []quake.Recording {
	first := quake.Round{Match: quake.Match{
		Map: "dm3", Mode: "4on4", Tag: "Result",
		Players: []quake.Player{
			{Name: "Kim", Frags: 25}, {Name: "Ada", Frags: 54},
		},
	}}
	second := quake.Round{Match: quake.Match{
		Map: "dm4", Mode: "1on1", Tag: "Last scores",
		Players: []quake.Player{{Name: "Dag", Team: "FF"}},
	}, Server: "Stockholm"}
	return []quake.Recording{
		{Path: "/demos/old.qwd", Date: "1998", Estimated: true},
		{
			Path: "/demos/show match.QWZ", Date: "2001-04-14",
			Rounds: []quake.Round{first, second},
		},
	}
}

func finishScan(m *Model, cmd tea.Cmd) {
	for cmd != nil {
		_, cmd = m.Update(cmd())
	}
}

func TestLocalDemos(t *testing.T) {
	src := &testSource{}
	scans := 0
	scan := func(
		_ context.Context, send func([]quake.Recording, int),
	) error {
		scans++
		rows := recordings()
		rows[0].Rounds = []quake.Round{
			{Match: quake.Match{Mode: "ctf", Map: "e2m2"}},
		}
		send(rows, 0)
		return nil
	}
	m := New(t.Context(), src, Options{StartLocal: true, ScanLocal: scan})
	t.Cleanup(m.Shutdown)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	finishScan(m, m.Init())
	if m.active != localTab || m.count() != 2 || m.local.pending != nil {
		t.Fatal("local startup did not complete")
	}
	view := ansi.Strip(m.View().Content)
	for _, text := range []string{
		"Hub Demos  [Local Demos]", "╔═ 4on4 ═", "dm3",
		selectedRow(54, "Ada"),
		"< [all]  1on1  2on2  4on4  ctf >",
		"show match.QWZ", "2001-04-14", "1/2", "[r] rescan",
	} {
		if !strings.Contains(view, text) {
			t.Errorf("missing %q:\n%s", text, view)
		}
	}
	for _, text := range []string{"10:40", " QWZ", "QWD", "[enter]"} {
		if strings.Contains(view, text) {
			t.Errorf("unexpected %q:\n%s", text, view)
		}
	}
	shift(m, tea.KeyDown)
	if !strings.Contains(previewText(m), selectedRow(25, "Kim")) {
		t.Error("roster did not scroll")
	}
	press(m, '<')
	if m.local.search.Mode != "ctf" || m.count() != 1 {
		t.Fatal("expected all to wrap back to ctf")
	}
	press(m, '<')
	if m.local.search.Mode != "4on4" {
		t.Fatal("expected 4on4 before ctf")
	}
	press(m, '/')
	send(m, tea.PasteMsg{Content: "mode:CTF"})
	press(m, tea.KeyEnter)
	if m.count() != 1 || m.local.selected().Preview().Map != "e2m2" ||
		!strings.Contains(previewText(m), "╔═ ctf ═") {
		t.Fatal("mode:ctf should show only the CTF match")
	}
	press(m, '>')
	if m.local.search.Mode != "all" || m.count() != 2 {
		t.Fatal("expected ctf to wrap forward to all recordings")
	}
	press(m, '>')
	if m.count() != 1 || m.local.selected().Choice != 1 {
		t.Fatal("mode did not find the second round")
	}
	press(m, '<')
	press(m, '/')
	send(m, tea.PasteMsg{Content: "dag map:dm4 year:2001 format:qwz"})
	press(m, tea.KeyEnter)
	if m.count() != 1 || !strings.Contains(previewText(m), "Dag") ||
		!strings.Contains(previewText(m), "╔═ 1on1 ═") {
		t.Fatal("search did not preview the matching round")
	}
	before := m.View().Content
	press(m, tea.KeyEnter)
	if m.focus != listFocus || m.View().Content != before {
		t.Fatal("Enter should leave the local list unchanged")
	}
	press(m, tea.KeyEsc)
	press(m, tea.KeyEnd)
	if m.position() != 1 || m.count() != 2 {
		t.Fatal("expected to reach the last local recording")
	}
	press(m, 'd')
	if m.transfer != nil ||
		src.statsCalls+src.gameCalls+src.serverCalls > 0 {
		t.Fatal("local browsing should work offline")
	}
	press(m, '3')
	press(m, '4')
	if m.position() != 1 || m.demos.archive.Mode != "4on4" || scans != 1 {
		t.Fatal("local and hub state should be independent")
	}
}

func TestLocalSearchSort(t *testing.T) {
	m, _ := newTestModel(t)
	scans := 0
	m.local.scan = func(
		_ context.Context, publish func([]quake.Recording, int),
	) error {
		scans++
		rows := recordings()
		rows[1].Rounds[1].Players[0].Name = "slime"
		older := rows[1]
		older.Path, older.Date = "/demos/duel.qwd", "1999-02-01"
		publish(append(rows, older), 0)
		return nil
	}
	finishScan(m, keyCommand(m, '4'))
	press(m, '/')
	for _, k := range "slime" {
		press(m, k)
	}
	press(m, tea.KeyEnter)
	check := func(date, order string) {
		t.Helper()
		l := &m.local
		if m.count() != 2 || l.search.Query != "slime" ||
			m.position() != 0 || l.selected().Date != date ||
			!strings.Contains(previewText(m), "slime") {
			t.Fatalf("wrong first match for %s", order)
		}
		hint := order + " first  [s] sort"
		if !strings.Contains(viewLine(m, m.height-1), hint) {
			t.Fatalf("missing %s", hint)
		}
	}
	check("2001-04-14", "Newest")
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	press(m, 's')
	check("1999-02-01", "Oldest")
	press(m, '>')
	if m.active != localTab || m.local.search.Mode != "1on1" {
		t.Fatal("> should cycle modes within Local Demos")
	}
	check("1999-02-01", "Oldest")
	if scans != 1 {
		t.Fatal("sorting should reuse the loaded archive")
	}
	rescan := keyCommand(m, 'r')
	press(m, '1')
	finishScan(m, rescan)
	press(m, '4')
	check("1999-02-01", "Oldest")
	press(m, 's')
	check("2001-04-14", "Newest")
}

func TestLocalActions(t *testing.T) {
	m, _ := newTestModel(t)
	m.local.scan = func(
		_ context.Context, publish func([]quake.Recording, int),
	) error {
		publish(recordings(), 0)
		return nil
	}
	finishScan(m, keyCommand(m, '4'))

	var played, copied string
	m.demoService = app.NewDemos(nil, func(path string) error {
		played = path
		return nil
	})
	m.copyClipboard = func(_ context.Context, text string) bool {
		copied = text
		return true
	}
	play := keyCommand(m, 'o')
	press(m, 'c')
	press(m, tea.KeyDown)
	m.Update(play())
	if played != "/demos/show match.QWZ" || played != copied {
		t.Fatalf("play %q copy %q", played, copied)
	}
}

func TestLocalScanDuringSearch(t *testing.T) {
	m, _ := newTestModel(t)
	m.local.scan = func(
		_ context.Context, publish func([]quake.Recording, int),
	) error {
		rows := recordings()
		publish(rows[:1], 1)
		publish(rows, 0)
		return nil
	}
	first := keyCommand(m, '4')
	_, more := m.Update(first())
	if !strings.Contains(viewLine(m, 23), "Indexing") {
		t.Fatal("missing scan progress")
	}
	m.search("map:dm4")
	if m.count() != 0 {
		t.Fatal("unexpected result during scan")
	}
	press(m, '1')
	finishScan(m, more)
	press(m, '4')
	if m.count() != 1 || m.local.selected().Choice != 1 {
		t.Fatal("background scan lost the active search")
	}
	m.local.scan = func(
		context.Context, func([]quake.Recording, int),
	) error {
		return errors.New("unavailable")
	}
	finishScan(m, keyCommand(m, 'r'))
	if m.count() != 1 || !strings.Contains(m.status().text, "unavailable") {
		t.Fatal("rescan error should keep previous results")
	}
}

func TestLocalQueuedRescan(t *testing.T) {
	m, _ := newTestModel(t)
	scans := 0
	m.local.scan = func(
		_ context.Context, publish func([]quake.Recording, int),
	) error {
		scans++
		rows := recordings()
		if scans > 1 {
			rows[0].Date = "2026-11-25"
		}
		publish(rows, 0)
		return nil
	}
	_, done := m.Update(keyCommand(m, '4')())
	shift(m, tea.KeyDown)
	press(m, 'r')
	press(m, 'r')
	press(m, '1')
	finishScan(m, done)
	press(m, '4')
	if scans != 2 || m.position() != 1 ||
		!strings.Contains(previewText(m), selectedRow(25, "Kim")) {
		t.Fatal("expected one queued rescan and the same player")
	}
}

func TestLocalScanShutdown(t *testing.T) {
	m, _ := newTestModel(t)
	started := make(chan struct{})
	stopped := false
	m.local.scan = func(
		ctx context.Context, publish func([]quake.Recording, int),
	) error {
		publish(recordings(), 1)
		close(started)
		publish(recordings(), 0)
		stopped = true
		return ctx.Err()
	}
	keyCommand(m, '4') // Leave the updates unread.
	<-started
	m.Shutdown()
	if !stopped {
		t.Fatal("shutdown returned before the local scan finished")
	}
}

func TestLocalGridBounds(t *testing.T) {
	m, _ := newTestModel(t)
	m.active = localTab
	rows := recordings()
	rows[1].Path = strings.Repeat("地", 54) + ".qwd"
	rows[1].Rounds[0].Players = make([]quake.Player, 24)
	m.local.all = rows
	m.local.refreshRows()
	for _, w := range []int{44, 54, 80, 104, 119, 160} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 12})
		for _, k := range []rune{
			tea.KeyHome, tea.KeyEnter, tea.KeyEnd, tea.KeyEsc,
			tea.KeyPgDown,
		} {
			press(m, k)
			lines := strings.Split(m.View().Content, "\n")
			if len(lines) != 12 {
				t.Fatalf("height %d at width %d", len(lines), w)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) > w {
					t.Fatalf("width %d: %s", w, line)
				}
			}
		}
	}
}

func TestLocalRescanConfirmation(t *testing.T) {
	m, _ := newTestModel(t)
	m.local.scan = func(
		_ context.Context, publish func([]quake.Recording, int),
	) error {
		publish(recordings(), 0)
		return nil
	}
	finishScan(m, keyCommand(m, '4'))
	press(m, tea.KeyEnd)
	_, done := m.Update(keyCommand(m, 'r')())
	m.Update(done())
	if m.position() != 1 ||
		!strings.Contains(m.status().text, "Rescanned") {
		t.Fatal("rescan lost the selection or confirmation")
	}
}
