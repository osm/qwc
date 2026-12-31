package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

func TestGridArrows(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = 5
	for i := 2; i < 5; i++ {
		s := src.servers[0]
		s.Name, s.Address = fmt.Sprint(i), fmt.Sprintf("host:%d", i)
		src.servers = append(src.servers, s)
	}
	press(m, 'r')
	for i := range 5 {
		d := recordings()[1]
		d.Path = fmt.Sprintf("/demos/%d.qwd", i)
		m.local.all = append(m.local.all, d)
	}
	m.local.refreshRows()
	m.Update(tea.WindowSizeMsg{Width: 105, Height: 14})
	for _, tab := range "134" {
		press(m, tab)
		m.moveTo(0)
		for _, step := range []struct {
			key  rune
			want int
		}{
			{tea.KeyLeft, 0}, {tea.KeyRight, 1},
			{tea.KeyUp, 1}, {tea.KeyRight, 1},
			{tea.KeyDown, 3}, {tea.KeyDown, 3},
			{tea.KeyLeft, 2}, {tea.KeyLeft, 2},
			{tea.KeyDown, 4}, {tea.KeyRight, 4},
			{tea.KeyUp, 2}, {tea.KeyRight, 3},
			{tea.KeyUp, 1}, {tea.KeyLeft, 0},
		} {
			press(m, step.key)
			if got := m.position(); got != step.want {
				t.Fatalf("tab %c, %s: got %d, want %d",
					tab, keyPress(step.key), got, step.want)
			}
		}
	}
	if src.gameCalls != 1 || m.local.search.Mode != "all" {
		t.Fatal("an arrow changed the demo mode")
	}
}

func TestGridArrowsDuringFetch(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = browser.PageSize + 10
	press(m, '3')
	start := browser.PageSize - 1
	m.moveTo(start)
	for _, k := range []rune{tea.KeyLeft, tea.KeyRight} {
		if keyCommand(m, k) != nil || m.position() != start {
			t.Fatal("expected no action in a single column")
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 105, Height: 24})
	fetch := keyCommand(m, tea.KeyDown)
	if fetch == nil || m.position() != start {
		t.Fatal("Down should wait for the next row")
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	press(m, tea.KeyRight)
	m.Update(fetch())
	if m.position() != start+3+1 {
		t.Fatal("queued Down and Right should use the resized grid")
	}
}

func TestDemoGrid(t *testing.T) {
	m, src := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 105, Height: 29})
	load := keyCommand(m, '3')().(loadedMsg)
	for i := range load.archive.Games {
		g := &load.archive.Games[i]
		g.Match = scoreboardMatch()
		g.Map, g.Mode = fmt.Sprintf("map%d", i), "4on4"
		g.Tag = "4on4 ladder"
		g.Players[1].Name = fmt.Sprintf("Winner%d", i)
		g.DemoHash = fmt.Sprint(g.ID)
		g.Time = g.Time.AddDate(0, 0, -i)
	}
	g := load.archive.Games[1]
	src.report.Players = []quake.PlayerStats{
		{Player: g.Players[1], Kills: 3, Deaths: 1},
	}
	_, first := m.Update(load)
	view := ansi.Strip(m.View().Content)
	if strings.Count(view, "4on4 ladder") != 6 ||
		strings.Contains(view, "red  4 : 20  blue") ||
		strings.Count(view, "Ping") != 6 ||
		!strings.Contains(view, "map5") ||
		!strings.Contains(view, "Winner5") ||
		strings.Contains(view, "Winner6") {
		t.Fatalf("expected three rows of two matches:\n%s", view)
	}
	if strings.Index(view, "Winner5") > strings.LastIndex(view, "Tied") ||
		g.Players[0].Name != "Last" {
		t.Fatal("cards should rank players without changing feed order")
	}

	press(m, tea.KeyRight)
	view = ansi.Strip(m.View().Content)
	if first() != nil || src.statsCalls != 1 ||
		strings.Contains(view, "Eff") ||
		strings.Contains(view, "75%") ||
		!strings.Contains(view, selectedRow(20, "Winner1")) {
		t.Fatalf("unexpected demo grid after loading stats:\n%s", view)
	}
	shift(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if !m.inStats() || m.demos.roster.selected().Name != "Tied" {
		t.Fatal("Enter should open the selected player's stats")
	}
	press(m, tea.KeyEsc)
	press(m, tea.KeyPgDown)
	if m.demos.cursor != 7 || m.demos.top != 2 {
		t.Fatalf("unexpected page across days: %+v", m.demos.pane)
	}
	press(m, tea.KeyPgUp)
	if m.demos.cursor != 1 || m.demos.top != 0 {
		t.Fatal("page up missed the original match")
	}
	press(m, '<')
	if m.demos.archive.Mode != "2on2" || m.layout().Rows != 6 {
		t.Fatal("< should select the previous mode")
	}
}

func TestDemoGridPreviewsNextRow(t *testing.T) {
	m, _ := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 105, Height: 29})
	load := keyCommand(m, '3')().(loadedMsg)
	for i := range load.archive.Games {
		g := &load.archive.Games[i]
		g.Map = fmt.Sprintf("map%d", i)
		g.Players = make([]quake.Player, 8)
		g.Players[5].Name = "Sixth"
		g.Players[6].Name = "Seventh"
		g.Players[7].Name = fmt.Sprintf("Last%d", i)
	}
	m.Update(load)
	view := ansi.Strip(m.View().Content)
	lines := strings.Split(view, "\n")
	if m.layout().Rows != 2 || strings.Contains(view, "Player 7/8") ||
		strings.Count(view, "Sixth") != 4 ||
		strings.Count(view, "Seventh") != 2 ||
		strings.Count(lines[24], "│    ... ") != 2 ||
		!strings.Contains(view, "map3") ||
		strings.Contains(view, "Last2") ||
		strings.Count(lines[26], "Hub") != 2 || lines[27] != "" ||
		strings.TrimSpace(lines[28]) != demoActions {
		t.Fatalf("unexpected demo previews:\n%s", view)
	}
	press(m, tea.KeyPgDown)
	if m.demos.cursor != 2 || !strings.Contains(previewText(m), "Last2") {
		t.Fatal("page down should expand the first preview")
	}
	press(m, tea.KeyRight)
	if !strings.Contains(previewText(m), "Last3") {
		t.Fatal("the second preview should also have a full roster")
	}
}

func TestGridResizeAndPendingPage(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = 2 * browser.PageSize
	press(m, '3')
	m.moveTo(browser.PageSize - 2)
	shift(m, tea.KeyDown)
	for _, size := range [][2]int{
		{160, 40}, {120, 26}, {104, 26}, {80, 24}, {120, 30},
	} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := ansi.Strip(m.View().Content)
		if !strings.Contains(view, selectedRow(104, "Kim")) ||
			m.demos.cursor != browser.PageSize-2 {
			t.Fatalf("resize to %v lost selection:\n%s", size, view)
		}
	}

	fetch := keyCommand(m, tea.KeyPgDown)
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	rows := m.layout().Rows
	m.Update(fetch())
	if m.demos.cursor != browser.PageSize-2+rows ||
		m.demos.top%4 != 0 ||
		!strings.Contains(previewText(m), selectedRow(112, "Ada")) {
		t.Fatal("pending page did not fit the resized grid")
	}
}

func TestServerGrid(t *testing.T) {
	m, src := newTestModel(t)
	s := &src.servers[0]
	s.Name = "copenhagen.qwleague.com:28501"
	s.Capacity, s.Status = 16, "9 min left"
	const server = "Fartshaker SA Antilag #1"
	src.servers[1].Name = server + " (red vs. blue)"
	src.servers[1].Status = "Standby"
	for i := range 10 {
		name := fmt.Sprintf("Player%d", i)
		s.Players = append(s.Players, quake.Player{Name: name})
	}
	m.Update(tea.WindowSizeMsg{Width: 107, Height: 30})
	press(m, 'r')
	shift(m, tea.KeyPgDown)
	view := ansi.Strip(m.View().Content)
	if strings.Contains(view, "9 min") ||
		strings.Contains(view, "Standby") {
		t.Fatalf("status should stay off server cards:\n%s", view)
	}
	for _, text := range []string{
		s.Name, server, "11/16", "Ada", "Player9",
	} {
		if !strings.Contains(view, text) {
			t.Fatalf("server grid missing %q:\n%s", text, view)
		}
	}

	var opened string
	m.openURL = captureLink(&opened)
	press(m, tea.KeyRight)
	view = ansi.Strip(m.View().Content)
	if strings.Contains(view, "(red vs.") ||
		strings.Count(view, server) != 1 {
		t.Fatalf("expected the name only on its card:\n%s", view)
	}
	footer := strings.Fields(viewLine(m, m.height-1))
	const want = "[v] spectate [t] qtv [w] web qtv [c] copy"
	if strings.Join(footer, " ") != want {
		t.Fatalf("unexpected server footer: %v", footer)
	}
	press(m, 'v')
	if opened != src.servers[1].SpectateURL {
		t.Fatal("spectate used the wrong card")
	}
	press(m, '2')
	if m.layout().IsGrid() {
		t.Fatal("Players should keep its list")
	}
}
