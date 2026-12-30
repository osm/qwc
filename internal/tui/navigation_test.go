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
	for i := range 24 {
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

	rows := m.layout().Rows
	press(m, tea.KeyPgDown)
	if m.demos.cursor != rows {
		t.Fatal("crossing midnight changed the page size")
	}
	press(m, tea.KeyPgUp)
	if m.demos.cursor != 0 {
		t.Fatal("page up missed the first demo")
	}
}

func TestPlayersPageByFixedHeightAcrossModes(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '2')
	rows := m.layout().Rows
	src.servers = nil
	for i := range 2 * rows {
		s := quake.Server{Address: fmt.Sprintf("host:%d", i)}
		s.Mode = "4on4"
		if i >= rows {
			s.Mode = "1on1"
		}
		s.Players = []quake.Player{{Name: fmt.Sprintf("p%02d", i)}}
		src.servers = append(src.servers, s)
	}
	press(m, 'r')
	press(m, '2')

	m.moveTo(rows - 1)
	press(m, tea.KeyPgDown)
	if m.layout().Rows != rows || m.position() != 2*rows-1 {
		t.Fatal("page down changed the page size on entering a duel")
	}

	press(m, tea.KeyPgUp)
	if m.position() != rows-1 {
		t.Fatal("page up did not return to the same player")
	}
}

func TestPagingAcrossServerFormats(t *testing.T) {
	m, src := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 26})
	src.servers = nil
	for i := range 20 {
		s := quake.Server{Address: fmt.Sprintf("host:%d", i)}
		if i < 9 {
			s.Mode = "1on1"
			s.Players = make([]quake.Player, 2)
		} else {
			s.Mode = "ffa"
			s.Players = make([]quake.Player, 15)
		}
		src.servers = append(src.servers, s)
	}
	press(m, 'r')

	// Three duels fit. One FFA will take up the entire next screen.
	m.moveTo(8)
	if m.layout().Rows != 3 {
		t.Fatal("expected three duels with gaps")
	}
	press(m, tea.KeyPgDown)
	if m.servers.top != 9 || m.position() != 9 || m.layout().Rows != 1 {
		t.Fatalf("unexpected page after the duels: %+v", m.servers.pane)
	}
	press(m, tea.KeyPgUp)
	if m.position() != 8 {
		t.Fatal("page up missed the last duel")
	}
}

func TestPagingAcrossMultipleDays(t *testing.T) {
	m, _ := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 26})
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
	if m.demos.cursor != 1 || m.demos.top != 1 {
		t.Fatal("page up skipped a day")
	}
}

func TestPageIntoUnloadedDates(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = 2 * browser.PageSize
	press(m, '3')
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
	players := make([]quake.Player, 24)
	for i := range players {
		players[i].Name = fmt.Sprintf("A%02d", i)
	}
	src.servers[0].Players = players
	press(m, 'r')

	for _, tab := range "13" {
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
	if m.active == demosTab {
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
