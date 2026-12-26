package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/browser"
)

func TestQuickModes(t *testing.T) {
	m := New(t.Context(), &testSource{}, Options{StartDemos: true})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.Update(m.Init()())
	if m.active != demosTab ||
		m.demos.archive.Games[0].Mode != "4on4" ||
		!strings.Contains(
			ansi.Strip(m.View().Content), "< 1on1  2on2  [4on4] >",
		) {
		t.Fatalf(
			"expected the 4on4 selector at startup:\n%s",
			m.View().Content,
		)
	}

	m.Update(m.search("map:dm4")())
	for _, mode := range []string{"1on1", "2on2", "4on4"} {
		press(m, tea.KeyDown)
		press(m, tea.KeyRight)
		g := m.demos.archive.Games[0]
		if g.Mode != mode || g.Map != "dm4" || m.demos.cursor != 0 {
			t.Errorf(
				"expected mode %q with dm4 at the top, got %+v",
				mode, g,
			)
		}
	}

	press(m, tea.KeyLeft)
	press(m, '1')
	press(m, '3')
	press(m, 'r')
	if m.demos.archive.Mode != "2on2" || m.list().Query != "map:dm4" {
		t.Fatal("switch or refresh lost mode or query")
	}

	m.Update(m.search("ada mode:1on1")())
	if m.list().Query != "ada" || m.demos.archive.Mode != "1on1" {
		t.Fatal("typed mode should update selector")
	}
	press(m, tea.KeyEsc)
	if m.list().Query != "" || m.demos.archive.Mode != "1on1" {
		t.Fatal("clearing search should keep mode")
	}

	m.Update(m.search("map:dm2 mode:all")())
	if m.demos.archive.Mode != "1on1" ||
		m.list().Query != "map:dm2" ||
		m.demos.archive.Games[0].Mode != "1on1" {
		t.Fatal("mode:all should not clear the selected mode")
	}
}

// Scroll to the last loaded demo while holding the next batch in flight.
func scrollToBatchEnd(t *testing.T, m *Model) tea.Cmd {
	t.Helper()
	var fetch tea.Cmd
	for i := m.demos.cursor + 1; i < m.count(); i++ {
		cmd := keyCommand(m, tea.KeyDown)
		if m.demos.cursor != i {
			t.Fatalf(
				"scroll stopped at %d, expected %d",
				m.demos.cursor, i,
			)
		}

		if cmd != nil {
			if fetch != nil || i == m.count()-1 {
				t.Fatal("missing or repeated demo prefetch")
			}
			fetch = cmd
		}
	}

	if fetch == nil {
		t.Fatal("scroll did not prefetch older demos")
	}
	return fetch
}

func TestContinuousScroll(t *testing.T) {
	m, s := newTestModel(t)
	press(m, '3')
	if m.demos.archive.Mode != "4on4" {
		t.Fatal("expected 4on4 when switching from Servers")
	}
	checkScrollEdges(t, m, "│", "v")

	p := &m.demos.pane
	fetch := scrollToBatchEnd(t, m)
	if got := m.status().text; got != "Loading older demos..." {
		t.Fatalf("unexpected loading banner %q", got)
	}
	checkScrollEdges(t, m, "^", "v")

	press(m, 'j')
	m.Update(fetch())
	if p.cursor != browser.PageSize ||
		m.count() != browser.PageSize+2 ||
		s.gameCalls != 2 {
		t.Fatalf(
			"cursor %d, rows %d, requests %d", p.cursor,
			m.count(), s.gameCalls,
		)
	}
	checkGameOrder(t, m)
	checkScrollEdges(t, m, "^", "v")

	send(m, tea.MouseWheelMsg{Button: tea.MouseWheelUp})
	if p.cursor != browser.PageSize-3 {
		t.Error("wheel didn't move back into earlier results")
	}
	for range 3 {
		send(m, tea.MouseWheelMsg{Button: tea.MouseWheelDown})
	}
	if p.cursor != m.count()-1 || s.gameCalls != 2 {
		t.Error("scrolling past the end should stop fetching")
	}
	checkScrollEdges(t, m, "^", "│")
}

func checkGameOrder(t *testing.T, m *Model) {
	t.Helper()
	for i, g := range m.demos.archive.Games {
		if g.ID != int64(m.count()-i) {
			t.Fatalf("skipped or duplicated a game at %d", i)
		}
	}
}

func TestScrollDuringLoad(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	fetch := scrollToBatchEnd(t, m)
	press(m, tea.KeyDown)
	press(m, tea.KeyUp)
	press(m, tea.KeyEnter)

	before := m.demos.pane
	m.Update(fetch())
	after := m.demos.pane
	if !m.inStats() ||
		before.cursor != after.cursor ||
		before.top != after.top ||
		m.count() != browser.PageSize+2 {
		t.Fatal("loading more games moved the open scoreboard")
	}
}

func TestStaleScrollAndModeResponses(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	fetch := scrollToBatchEnd(t, m)
	_, first := m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	press(m, tea.KeyLeft)

	m.Update(first())
	m.Update(fetch())
	if m.demos.archive.Mode != "1on1" ||
		m.count() != browser.PageSize ||
		m.demos.cursor != 0 {
		t.Fatal("superseded response leaked into a different mode")
	}
}

func TestScrollRetry(t *testing.T) {
	m, s := newTestModel(t)
	press(m, '3')
	s.err = errors.New("offline")
	fetch := scrollToBatchEnd(t, m)
	m.Update(fetch())
	if m.count() != browser.PageSize ||
		m.demos.archive.Next == nil ||
		m.demos.err == nil {
		t.Fatal("failed fetch should keep the loaded games and cursor")
	}

	s.err = nil
	press(m, tea.KeyDown)
	if m.demos.err != nil ||
		m.demos.cursor != browser.PageSize ||
		m.count() != browser.PageSize+2 {
		t.Fatal("scrolling should retry from the same boundary")
	}
}

func TestFailedScrollDoesNotAccumulate(t *testing.T) {
	for _, retry := range []rune{'r', tea.KeyDown} {
		m, src := newTestModel(t)
		src.totalGames = 2 * browser.PageSize
		press(m, '3')
		fetch := scrollToBatchEnd(t, m)
		src.err = errors.New("offline")
		m.Update(fetch())
		for range 3 {
			press(m, tea.KeyDown)
		}

		src.err = nil
		press(m, retry)
		if got := m.demos.cursor; got != browser.PageSize {
			t.Errorf("retry with %v jumped to %d", retry, got)
		}
	}
}

func TestRefreshDeepInArchive(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = 3 * browser.PageSize
	press(m, '3')
	for range browser.PageSize + 5 {
		press(m, tea.KeyDown)
	}
	press(m, tea.KeyUp)
	id := m.gameAtCursor().ID
	row := m.demos.cursor - m.demos.top

	for _, added := range []int{0, 3, browser.PageSize + 3} {
		calls := src.gameCalls
		src.totalGames += added
		press(m, 'r')
		if m.gameAtCursor().ID != id ||
			m.demos.cursor-m.demos.top != row {
			t.Fatal("refresh moved the selected demo")
		}
		if src.gameCalls-calls != 1+added/browser.PageSize {
			t.Error("refresh should stop at the first overlap")
		}
	}

	m.moveTo(m.count() - 1)
	press(m, tea.KeyDown)
	if m.count() != src.totalGames {
		t.Fatal("lost part of the archive after refresh")
	}
	checkGameOrder(t, m)
}

func TestInvalidDemoSearchStaysEditable(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	press(m, '/')
	send(m, tea.PasteMsg{Content: "mode:"})
	press(m, tea.KeyEnter)

	if got := m.status().text; got != "missing value for mode" {
		t.Fatalf("unexpected validation message %q", got)
	}
	if !m.editing() || m.demos.err != nil || src.gameCalls != 1 {
		t.Fatal("invalid input should stay in the editor")
	}

	send(m, tea.PasteMsg{Content: "2on2"})
	if m.status().failed {
		t.Error("editing should dismiss the validation error")
	}
	press(m, tea.KeyEnter)
	if m.editing() || m.gameAtCursor().Mode != "2on2" {
		t.Fatal("could not correct and submit the query")
	}
}

func TestLocalDateSeparators(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 28})

	midnight := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)
	for i := range m.demos.archive.Games {
		m.demos.archive.Games[i].Time = midnight.Add(
			time.Duration(1-i) * time.Minute,
		).UTC()
	}
	m.demos.archive.Games[0].Tag = "4on4 ladder"

	blank := "│" + strings.Repeat(" ", m.layout().Width+2) + "│"
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	if !strings.Contains(lines[2], "Tag") ||
		!strings.Contains(lines[3], "4on4 ladder") ||
		!strings.Contains(lines[3], "2026-01-01 00:01") ||
		!strings.Contains(lines[4], "2026-01-01 00:00") ||
		lines[5] != blank ||
		!strings.Contains(lines[6], "2025-12-31 23:59") {
		t.Fatalf(
			"expected one empty row across local midnight:\n%s",
			m.View().Content,
		)
	}

	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	if m.demos.cursor != 2 ||
		!strings.Contains(
			strings.Split(
				ansi.Strip(m.View().Content), "\n",
			)[6], ">",
		) {
		t.Fatal("a day break took a cursor position")
	}

	// The next batch from the test source starts in 1970.
	fetch := scrollToBatchEnd(t, m)
	m.Update(fetch())
	press(m, tea.KeyDown)
	lines = strings.Split(ansi.Strip(m.View().Content), "\n")
	if m.demos.cursor != browser.PageSize ||
		lines[8] != blank ||
		!strings.Contains(lines[9], ">") {
		t.Fatalf(
			"missing day break across a batch boundary:\n%s",
			m.View().Content,
		)
	}
}

func TestCursorVisibleAcrossManyDates(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	m.demos.archive.Next = nil
	for i := range m.demos.archive.Games {
		m.demos.archive.Games[i].Time = time.Date(
			2026, 1, 1-i, 12, 0, 0, 0, time.Local,
		)
	}

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	for _, key := range []rune{tea.KeyDown, tea.KeyUp} {
		for range m.count() {
			press(m, key)
			content := ansi.Strip(m.View().Content)
			date := m.gameAtCursor().Time.Local().Format(
				"2006-01-02 15:04",
			)
			list, _, _ := strings.Cut(content, "├─")
			if strings.Count(list, "\n│ > ") != 1 ||
				!strings.Contains(list, date) {
				t.Fatalf(
					"selection %s missing from view:\n%s",
					date, content,
				)
			}
		}
	}
}

func TestDemoScrollEdges(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})

	// Both loaded games fit, but the archive has another page.
	a := &m.demos.archive
	a.Games = a.Games[:2]
	checkScrollEdges(t, m, "│", "v")
	a.Next = nil
	checkScrollEdges(t, m, "│", "│")

	// A day break pushes the second game below the visible rows.
	a.Games[1].Time = a.Games[0].Time.AddDate(0, 0, -1)
	checkScrollEdges(t, m, "│", "v")
	press(m, tea.KeyDown)
	checkScrollEdges(t, m, "^", "│")
}
