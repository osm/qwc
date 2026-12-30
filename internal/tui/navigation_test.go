package tui

import (
	"fmt"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

func TestPageKeysInLists(t *testing.T) {
	m, src := newTestModel(t)
	for i := range 12 {
		s := src.servers[0]
		s.Name = fmt.Sprintf("Test%02d", i)
		s.Address = s.Name + ":1"
		src.servers = append(src.servers, s)
	}
	press(m, 'r')

	for _, tab := range "123" {
		press(m, tab)
		press(m, tea.KeyPgUp)
		rows := m.layout().Rows
		press(m, tea.KeyPgDown)
		if m.position() != rows {
			t.Errorf("tab %c: expected a jump of %d", tab, rows)
		}
		press(m, tea.KeyPgUp)
		if m.position() != 0 {
			t.Errorf("tab %c: page up missed the first row", tab)
		}
	}
}

func TestDemoPagingAcrossDates(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	games := m.demos.archive.Games
	for i := range games {
		games[i].Time = games[i].Time.AddDate(0, 0, -i)
	}

	rows := (m.layout().Rows + 1) / 2
	press(m, tea.KeyPgDown)
	if m.demos.cursor != rows {
		t.Fatal("page down counted date separators as demos")
	}
	press(m, tea.KeyPgUp)
	if m.demos.cursor != 0 {
		t.Fatal("page up missed the first demo")
	}
}

func TestPagingIntoLargerRosters(t *testing.T) {
	m, src := newTestModel(t)
	src.servers = nil
	for i := range 3 {
		s := quake.Server{Address: fmt.Sprintf("host:%d", i)}
		s.Mode = "4on4"
		if i == 1 {
			s.Mode = "1on1"
		}
		for j := range 9 {
			p := quake.Player{Name: fmt.Sprintf("p%d%d", i, j)}
			s.Players = append(s.Players, p)
		}
		src.servers = append(src.servers, s)
	}
	press(m, 'r')
	press(m, '2')

	m.moveTo(17)
	press(m, tea.KeyPgDown)
	if m.players.top > 18 || m.players.cursor < 18 {
		t.Fatal("page down skipped the first 4on4 player")
	}

	m.moveTo(9)
	press(m, tea.KeyPgUp)
	if m.players.top+m.layout().Rows <= 8 || m.players.cursor > 8 {
		t.Fatal("page up skipped the last 4on4 player")
	}
}

func TestPagingAcrossServerFormats(t *testing.T) {
	m, src := newTestModel(t)
	src.servers = nil
	for i := range 20 {
		s := quake.Server{Address: fmt.Sprintf("host:%d", i)}
		s.Players = []quake.Player{{Name: "Ada"}}
		switch {
		case i < 9:
			s.Mode = "1on1"
		case i < 11:
			s.Mode = "2on2"
		default:
			s.Mode = "4on4"
		}
		src.servers = append(src.servers, s)
	}
	press(m, 'r')

	// Nine duels fit. The larger 4on4 preview leaves four rows for
	// two 2on2 servers and the first two 4on4 servers.
	m.moveTo(8)
	press(m, tea.KeyPgDown)
	if m.servers.top != 9 || m.position() != 12 {
		t.Fatalf("unexpected page after the duels: %+v", m.servers.pane)
	}
	press(m, tea.KeyPgUp)
	if m.position() != 8 {
		t.Fatal("page up missed the last duel")
	}
}

func TestPagingIntoDateSeparators(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	games := m.demos.archive.Games
	for i := range games {
		day := min(i, 4) + max(0, i-7)
		games[i].Time = games[i].Time.AddDate(0, 0, -day)
	}

	m.moveTo(7)
	press(m, tea.KeyPgDown)
	if m.demos.top > 8 || m.demos.cursor < 8 {
		t.Fatal("page down skipped the first older day")
	}

	m.moveTo(4)
	press(m, tea.KeyPgUp)
	if m.demos.cursor != 2 || m.demos.top != 2 {
		t.Fatal("page up skipped a day")
	}
}

func TestPageIntoUnloadedDates(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = 2 * browser.PageSize
	press(m, '3')
	// A gap before the last three demos leaves one screen row unused.
	// The first new demo fits there, but has never been displayed.
	for i := range browser.PageSize - 3 {
		g := &m.demos.archive.Games[i]
		g.Time = g.Time.AddDate(0, 0, 1)
	}
	fetch := scrollToBatchEnd(t, m)
	press(m, tea.KeyPgDown)

	result := fetch().(loadedMsg)
	for i := range result.archive.Games {
		g := &result.archive.Games[i]
		g.Time = g.Time.AddDate(0, 0, -i)
	}
	m.Update(result)
	if m.demos.top > browser.PageSize || m.demos.cursor < browser.PageSize {
		t.Fatal("page down skipped demos in the new batch")
	}
}

func TestDemoPagingAcrossBatches(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = 2 * browser.PageSize
	press(m, '3')
	m.moveTo(m.count() - 2)
	start, rows := m.demos.cursor, m.layout().Rows

	fetch := keyCommand(m, tea.KeyPgDown)
	if fetch == nil {
		t.Fatal("page down did not request older demos")
	}
	press(m, tea.KeyPgDown)
	m.Update(fetch())
	if m.demos.cursor != start+2*rows || src.gameCalls != 2 {
		t.Fatal("lost a page down while fetching older demos")
	}
	press(m, tea.KeyPgUp)
	press(m, tea.KeyPgUp)
	if m.demos.cursor != start || src.gameCalls != 2 {
		t.Fatal("page up should reuse previously loaded demos")
	}
}

func TestRosterPaging(t *testing.T) {
	m, src := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 16})
	players := make([]quake.Player, 12)
	for i := range players {
		players[i].Name = fmt.Sprintf("A%02d", i)
	}
	src.servers[0].Players = players
	press(m, 'r')

	for _, tab := range "123" {
		press(m, tab)
		if tab == '3' {
			m.demos.archive.Games[1].Players = players
			press(m, tea.KeyDown)
		}

		selected := m.position()
		rows := m.layout().PlayerRows()
		shift(m, tea.KeyPgDown)
		if m.position() != selected || rosterPosition(m) != rows {
			t.Errorf("tab %c: failed to page down the roster", tab)
		}
		shift(m, tea.KeyPgUp)
		if m.position() != selected || rosterPosition(m) != 0 {
			t.Errorf("tab %c: failed to page up the roster", tab)
		}
	}
}

func rosterPosition(m *Model) int {
	r := m.list().Roster
	if r.Cursor >= 0 {
		return r.Cursor
	}
	return r.Top
}

func TestStatsPaging(t *testing.T) {
	m, _ := playerDialogModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	press(m, tea.KeyEnter)
	d := m.dialogLayout()
	press(m, tea.KeyPgDown)
	want := min(d.VisibleRows, d.RowCount-d.VisibleRows)
	if m.demos.stats.scroll == 0 || m.demos.stats.scroll != want {
		t.Fatal("page down did not scroll the stats dialog")
	}
	press(m, tea.KeyPgUp)
	if m.demos.stats.scroll != 0 || m.demos.cursor != 1 {
		t.Fatal("paging in stats changed the selected demo")
	}
}
