package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func playerDialogModel(t *testing.T) (*Model, *testSource) {
	t.Helper()
	m, src := newTestModel(t)
	press(m, '3')
	g := &m.demos.archive.Games[1]
	g.DemoHash, g.Map = "demo", "dm3"

	a, b, c := quake.Player{
		Name:  "Ada",
		Frags: 5,
		Team:  "red",
	}, quake.Player{
		Name:  "Kim",
		Frags: 21,
		Team:  "blue",
	}, quake.Player{
		Name:  "Jo",
		Frags: 5,
		Team:  "blue",
	}
	g.Players = []quake.Player{a, b, c}
	g.Teams = []quake.Team{{Name: "red"}, {Name: "blue"}}

	src.report = quake.DemoStats{Mode: "team", Players: []quake.PlayerStats{
		{Player: c, Kills: 5, Deaths: 15, DamageGiven: 5123},
		{Player: b, Kills: 22, Deaths: 11},
		{
			Player:      a,
			Kills:       6,
			Deaths:      4,
			DamageGiven: 4321,
			LG:          quake.WeaponStats{Hits: 17, Attacks: 40},
		},
	}}

	press(m, tea.KeyDown)
	return m, src
}

func TestRosterEfficiency(t *testing.T) {
	m, src := playerDialogModel(t)
	if src.statsCalls != 1 ||
		!strings.Contains(ansi.Strip(m.View().Content), "> Kim") {
		t.Fatal("expected top player and one report")
	}

	for w := 44; w <= 80; w++ {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		rows := rosterRows(t, m)
		for i, want := range []string{
			"Kim blue 21 67%", "Ada red 5 60%", "Jo blue 5 25%",
		} {
			if row := rows[i]; strings.Join(
				strings.Fields(row), " ",
			) != want ||
				ansi.StringWidth(row) != m.layout().Width-2 {
				t.Fatalf(
					"width %d: got %q, want %q",
					w, row, want,
				)
			}
		}
	}
}

func TestPlayerDialog(t *testing.T) {
	m, src := playerDialogModel(t)
	shift(m, tea.KeyDown)
	press(m, tea.KeyEnter)

	for _, s := range []string{
		"┌─ Ada ─", " dm3 ─┐", "60%", "4321", "43%", "[esc] close",
	} {
		if !strings.Contains(ansi.Strip(m.View().Content), s) {
			t.Errorf("missing %q in stats", s)
		}
	}
	checkStatsSummary(t, m, "Team red Frags 5")
	if !m.inStats() || src.statsCalls != 1 || m.demos.cursor != 1 {
		t.Fatal("wrong dialog or selection")
	}
	if d := m.dialogLayout(); d.VisibleRows < d.RowCount ||
		!strings.Contains(m.View().Content, "Dropped") {
		t.Error("team stats should fit on one screen at 80x24")
	}

	m.showBanner(statusBanner{text: "Saved demo"})
	checkCenteredBanner(t, m, "Saved demo")
	if !strings.Contains(m.View().Content, "Dropped") {
		t.Error("a banner should not hide the last row of stats")
	}

	press(m, tea.KeyEsc)
	if m.inStats() ||
		!strings.Contains(ansi.Strip(m.View().Content), "> Ada") {
		t.Fatal("lost player on return")
	}
}

func TestCompactStatsScrolling(t *testing.T) {
	m, src := playerDialogModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	shift(m, tea.KeyDown)
	shift(m, tea.KeyDown)
	if m.demos.roster.top != 2 ||
		!strings.Contains(ansi.Strip(m.View().Content), "> Jo") {
		t.Fatal("last player not visible")
	}

	press(m, tea.KeyEnter)
	if src.statsCalls != 1 ||
		!strings.Contains(m.View().Content, "25%") ||
		!strings.Contains(m.View().Content, "5123") {
		t.Fatal("expected cached stats for the selected player")
	}

	press(m, tea.KeyEnd)
	if !strings.Contains(m.View().Content, "Dropped") {
		t.Fatal("last stats row not reachable")
	}
	checkStatsSummary(t, m, "Team blue Frags 5")

	press(m, tea.KeyEnter)
	r := m.demos.roster
	if m.inStats() || r.cursor != 2 || r.top != 2 {
		t.Fatal("lost roster scroll or selection")
	}
	press(m, tea.KeyEsc)
	if m.inStats() || m.demos.cursor != 1 || m.demos.stats.report == nil {
		t.Fatal("closing stats should return to the same demo")
	}
}

func statsNavigationModel(t *testing.T) (*Model, *testSource, tea.Cmd) {
	t.Helper()
	m, src := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	msg := keyCommand(m, '3')().(loadedMsg)
	g := &msg.archive.Games[0]
	g.DemoHash = "demo"

	first := quake.Player{Name: "Kim", Frags: 25}
	second := quake.Player{Name: "Ada", Frags: 18}
	last := quake.Player{Name: "Jo", Frags: 10}
	g.Players = []quake.Player{last, first, second}
	src.report = quake.DemoStats{Mode: "team", Players: []quake.PlayerStats{
		{Player: second, DamageGiven: 4321},
		{Player: first, DamageGiven: 6789},
	}}

	_, fetch := m.Update(msg)
	return m, src, fetch
}

func TestStatsArrowNavigation(t *testing.T) {
	m, src, fetch := statsNavigationModel(t)
	if fetch == nil ||
		m.status().text != "" ||
		!strings.HasSuffix(rosterRows(t, m)[0], "-") {
		t.Fatal("roster blocked while loading")
	}

	press(m, tea.KeyEnter)
	press(
		m, tea.KeyDown,
	) // The report for the entire roster is still loading.
	m.Update(fetch())

	check := func(name, value string) {
		t.Helper()
		view := ansi.Strip(m.View().Content)
		if !m.inStats() ||
			src.statsCalls != 1 ||
			!strings.Contains(view, name) ||
			!strings.Contains(view, value) {
			t.Fatalf(
				"%s stats: %d calls\n%s",
				name, src.statsCalls, view,
			)
		}
	}

	check("Ada", "4321")
	press(m, tea.KeyUp)
	press(m, tea.KeyUp)
	check("Kim", "6789")

	press(m, 'j')
	if m.demos.stats.scroll != 1 || m.demos.roster.cursor != 0 {
		t.Fatal("j should scroll the current player's stats")
	}

	press(m, tea.KeyDown)
	if m.demos.stats.scroll != 0 {
		t.Fatal("switching players should start at the top")
	}
	check("Ada", "4321")

	press(m, tea.KeyEnd)
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	check("Jo", "No stats for this player")

	press(m, tea.KeyEsc)
	if m.inStats() ||
		m.demos.roster.top != 2 ||
		!strings.Contains(ansi.Strip(m.View().Content), "> Jo") {
		t.Fatal("last viewed player hidden")
	}
}

func checkStatsSummary(t *testing.T, m *Model, want string) {
	t.Helper()
	view := ansi.Strip(m.View().Content)
	for line := range strings.SplitSeq(view, "\n") {
		if strings.Contains(
			strings.Join(strings.Fields(line), " "),
			"│ "+want+" │",
		) {
			return
		}
	}
	t.Fatalf("expected %q on one line:\n%s", want, view)
}

func TestStatsHeader(t *testing.T) {
	m, _ := newTestModel(t)
	msg := keyCommand(m, '3')().(loadedMsg)
	g := &msg.archive.Games[0]
	g.Map = "schloss"
	g.Teams = []quake.Team{{Name: "red"}, {Name: "blue"}}
	g.Players = []quake.Player{
		{Name: strings.Repeat("地", 20), Team: "red", Frags: -12},
	}

	m.Update(msg)
	press(m, tea.KeyEnter)
	for _, w := range []int{34, 47, 60} {
		m.Update(tea.WindowSizeMsg{Width: w + 10, Height: 24})
		top := statsTitle(t, m)
		if !strings.HasPrefix(top, "┌─ 地") ||
			!strings.HasSuffix(top, " schloss ─┐") ||
			ansi.StringWidth(top) != w+6 {
			t.Errorf(
				"misaligned stats border at %d cells: %q", w,
				top,
			)
		}
		checkStatsSummary(t, m, "Team red Frags -12")
	}

	g.Mode = "1on1"
	checkStatsSummary(t, m, "Frags -12")
	if !strings.Contains(statsTitle(t, m), g.Players[0].Name) {
		t.Error("duel should retain the player title")
	}
}

func TestLateStatsResponse(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	m.demos.archive.Games[0].DemoHash = "old"
	m.demos.archive.Games[1].DemoHash = "new"

	_, fetch := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if fetch == nil ||
		!strings.Contains(m.View().Content, "Loading player stats") {
		t.Fatal("expected loading state")
	}
	checkCenteredBanner(t, m, "Loading player stats")

	late := fetch()
	press(m, tea.KeyEsc)
	src.statsErr = errors.New("offline")
	press(m, tea.KeyDown)
	if m.status().text != "" ||
		!strings.HasSuffix(rosterRows(t, m)[0], "-") {
		t.Fatal("missing reports should leave the scoreboard usable")
	}

	press(m, tea.KeyEnter)
	m.Update(late)
	if !strings.Contains(m.View().Content, "offline") ||
		!strings.Contains(m.View().Content, "[r] retry") {
		t.Fatal("stale stats overwrote the new game")
	}
	checkCenteredBanner(t, m, "offline")
}

func TestStatsRetry(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	m.demos.archive.Games[0].DemoHash = "old"
	src.statsErr = errors.New("offline")

	m.Update(m.loadStats()())
	if m.status().text != "" ||
		!strings.HasSuffix(rosterRows(t, m)[0], "-") {
		t.Fatal("missing reports should leave the scoreboard usable")
	}

	press(m, tea.KeyEnter)
	src.statsErr = nil
	src.report = quake.DemoStats{
		Mode: "duel",
		Players: []quake.PlayerStats{
			{Player: m.gameAtCursor().Players[0], Kills: 112},
		},
	}

	press(m, 'r')
	if !strings.Contains(m.View().Content, "100%") ||
		!strings.Contains(m.View().Content, "Spawn") {
		t.Fatal("retry failed")
	}

	press(m, tea.KeyEsc)
	if !strings.HasSuffix(rosterRows(t, m)[0], "100%") ||
		!strings.HasSuffix(rosterRows(t, m)[1], "-") {
		t.Fatal("wrong roster after retry")
	}

	shift(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "No stats for this player") {
		t.Fatal("missing player should have an empty state")
	}
}

func TestOlderPageLeavesStatsRetryAlone(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	page := scrollToBatchEnd(t, m)
	m.demos.archive.Games[m.demos.cursor].DemoHash = "demo"
	src.statsErr = errors.New("offline")
	m.Update(m.loadStats()())

	if _, cmd := m.Update(page()); cmd != nil {
		t.Fatal("loading older demos retried the current report")
	}
	press(m, tea.KeyEnter)
	if !strings.Contains(m.status().text, "offline") {
		t.Fatal("lost the stats failure while paging")
	}
	src.statsErr = nil
	press(m, 'r')
	if src.statsCalls != 2 || m.status().failed {
		t.Fatal("could not retry the report from the dialog")
	}
}

func TestMissingDemoStats(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	press(m, tea.KeyEnter)
	if !strings.Contains(m.View().Content, "No demo") ||
		src.statsCalls != 0 {
		t.Error("expected no request for a missing demo")
	}
}

func TestRefreshOpenRoster(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	m.demos.archive.Games[0].DemoHash = "first"
	src.report.Players = []quake.PlayerStats{
		{Player: m.gameAtCursor().Players[0], Kills: 1},
	}

	m.Update(m.loadStats()())
	shift(m, tea.KeyDown)

	refresh := func(hash string) tea.Cmd {
		msg := m.reload()().(loadedMsg)
		msg.archive.Games[0].DemoHash = hash
		_, cmd := m.Update(msg)
		return cmd
	}

	if refresh("first") != nil ||
		m.demos.roster.cursor != 1 ||
		!strings.HasSuffix(rosterRows(t, m)[0], "100%") {
		t.Fatal("refresh lost report or selection")
	}

	fetch := refresh("second")
	if fetch == nil || !strings.HasSuffix(rosterRows(t, m)[0], "-") {
		t.Fatal("replacement demo kept stale stats")
	}

	src.report.Players[0].Deaths = 1
	m.Update(fetch())
	if src.statsCalls != 2 ||
		!strings.HasSuffix(rosterRows(t, m)[0], "50%") {
		t.Fatal("missing updated efficiency")
	}
}

func TestFailedRefreshKeepsStats(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	m.demos.archive.Games[0].DemoHash = "demo"
	player := m.gameAtCursor().Players[0]
	src.report.Players = []quake.PlayerStats{
		{Player: player, Kills: 20, Deaths: 5},
	}

	press(m, tea.KeyEnter)
	src.statsErr = errors.New("offline")
	press(m, 'r')
	if m.dialogLayout().RowCount == 0 ||
		!strings.Contains(m.View().Content, "80%") ||
		!strings.Contains(m.status().text, "offline") {
		t.Fatal("expected previous stats alongside the refresh error")
	}

	press(m, tea.KeyEsc)
	if !strings.HasSuffix(rosterRows(t, m)[0], "80%") {
		t.Fatal("lost cached efficiency")
	}
}

func statsTitle(t *testing.T, m *Model) string {
	t.Helper()
	view := ansi.Strip(m.View().Content)
	_, title, ok := strings.Cut(view, "┌─ ")
	if !ok {
		t.Fatalf("no stats dialog in %s", view)
	}
	title, _, _ = strings.Cut(title, "─┐")
	return "┌─ " + title + "─┐"
}

func rosterRows(t *testing.T, m *Model) []string {
	t.Helper()
	lines := strings.Split(previewText(m), "\n")
	for i, line := range lines {
		if !strings.Contains(line, "Frags") ||
			!strings.Contains(line, "Eff") {
			continue
		}

		var rows []string
		for _, row := range lines[i+1:] {
			if !strings.HasPrefix(row, "│ ") {
				break
			}
			rows = append(
				rows, ansi.Cut(row, 4, m.layout().Width+2),
			)
		}
		return rows
	}

	t.Fatalf("no demo roster in %v", lines)
	return nil
}

func TestAmbiguousReportDoesNotFillTwoPlayers(t *testing.T) {
	a := quake.Player{Name: "same", Team: "blue", Frags: 42, Ping: 10}
	b := quake.Player{Name: "same", Team: "red", Frags: 42, Ping: 20}
	report := &quake.DemoStats{Players: []quake.PlayerStats{
		{Player: quake.Player{Name: "same", Frags: 42}},
	}}
	players := []quake.Player{a, b}

	if len(prepareReport(players, report).sheets) != 0 {
		t.Error("one report entry matches two scoreboard players")
	}

	report.Players[0].Team = "red"
	view := prepareReport(players, report)
	if _, ok := view.sheets[b]; !ok || len(view.sheets) != 1 {
		t.Error("expected a unique match for the red player")
	}
}
