package tui

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type demoList struct {
	pane
	loadState
	archive      browser.Archive
	pendingMoves []demoMove
	roster       demoRoster
	stats        statsState
}

type demoRoster struct {
	pane
	ranked []quake.Player
}

func (r *demoRoster) selected() quake.Player {
	return r.ranked[r.cursor]
}

func (d *demoList) movePlayer(delta, rows int) {
	if delta != 0 {
		d.pendingMoves = nil
	}
	if d.roster.move(delta, rows) {
		d.stats.scroll = 0
	}
}

func (r *demoRoster) move(delta, rows int) bool {
	cursor := max(0, min(r.cursor+delta, len(r.ranked)-1))
	changed := cursor != r.cursor
	r.cursor = cursor
	r.top = max(0, min(r.top, cursor, len(r.ranked)-rows), cursor-rows+1)
	return changed
}

// Measure queued moves when they run. A resize during a fetch can
// change both the number of columns and the page size.
type demoMove int

const (
	demoDown demoMove = iota
	demoRight
	demoPageDown
	demoWheelDown
)

func (m *Model) activeDemo() *quake.Game {
	if m.active != demosTab || len(m.demos.archive.Games) == 0 {
		return nil
	}
	return &m.demos.archive.Games[m.demos.cursor]
}

func (m *Model) gameAtCursor() quake.Game {
	return m.demos.archive.Games[m.demos.cursor]
}

func (d *demoList) search() browser.GameSearch {
	if pending := d.pending; pending != nil {
		return pending.search
	}
	return d.archive.GameSearch
}

func (d *demoList) replace(next browser.Archive) {
	cursor := d.findSelection(next)
	// New games shift indices. Preserve the selection's offset from
	// the top so it stays in place while the archive refreshes.
	row := d.cursor - d.top
	d.archive = next
	d.top = max(0, cursor-row)
	d.cursor = max(0, cursor)
}

func (d *demoList) findSelection(next browser.Archive) int {
	old := d.archive
	if old.GameSearch != next.GameSearch || len(old.Games) == 0 {
		return -1
	}

	selected := old.Games[d.cursor]
	return slices.IndexFunc(next.Games, func(g quake.Game) bool {
		return g.ID == selected.ID
	})
}

func sameRoster(a, b quake.Game) bool {
	return a.ID == b.ID &&
		a.DemoHash == b.DemoHash &&
		slices.Equal(a.Players, b.Players)
}

// Appending a page can relocate a game without changing its roster.
func (m *Model) demoChanged(previous, next *quake.Game) tea.Cmd {
	if previous != nil && next != nil && sameRoster(*previous, *next) {
		return nil
	}

	d := &m.demos
	if m.inStats() {
		m.closeStats()
	}
	d.stats.reset()
	d.roster = demoRoster{}
	if next == nil {
		d.pendingMoves = nil
		return nil
	}

	d.roster.ranked = next.RankedPlayers()
	// Avoid starting a request for each game passed while scrolling.
	return m.requestStats(250 * time.Millisecond)
}

func (m *Model) appendDemos(batch browser.Archive) tea.Cmd {
	d := &m.demos
	d.archive.Games = append(d.archive.Games, batch.Games...)
	d.archive.Next = batch.Next

	if len(d.pendingMoves) == 0 || m.active != demosTab {
		return nil
	}

	for len(d.pendingMoves) > 0 && m.advanceDemo(d.pendingMoves[0]) {
		d.pendingMoves = d.pendingMoves[1:]
	}
	return m.prefetchDemos()
}

func (m *Model) scrollDemos(move demoMove) tea.Cmd {
	d := &m.demos

	// Repeated Down presses while offline should retry one step.
	// Only movements made during the same request should accumulate.
	if d.pending == nil {
		d.pendingMoves = nil
	}
	before := d.cursor
	if len(d.pendingMoves) > 0 || !m.advanceDemo(move) {
		d.pendingMoves = append(d.pendingMoves, move)
	} else if d.cursor == before {
		return nil
	}
	return m.prefetchDemos()
}

// Leave an unfinished move queued so the next batch can complete it
// without making the user press the key again.
func (m *Model) advanceDemo(move demoMove) bool {
	d := &m.demos
	layout := m.layout()
	var step int
	switch move {
	case demoDown:
		step = layout.ArrowStep(d.cursor, 0, 1)
	case demoRight:
		step = layout.ArrowStep(d.cursor, 1, 0)
	case demoPageDown:
		step = layout.Rows
	case demoWheelDown:
		step = wheelStep
	}
	if step == 0 {
		return true
	}
	replacing := d.pending != nil && d.pending.before == nil
	if d.cursor+step >= m.count() && d.archive.Next != nil && !replacing {
		return false
	}
	if move == demoPageDown {
		// A partial batch can make the next page look shorter.
		step = layout.PageStep(d.cursor, 1)
	} else if move == demoDown && d.cursor+step >= m.count() {
		return true // No card below us in this column.
	}
	m.fitSelection(d.cursor + step)
	return true
}

func (m *Model) prefetchDemos() tea.Cmd {
	d := &m.demos
	if d.pending != nil || d.archive.Next == nil {
		return nil
	}

	remaining := len(d.archive.Games) - 1 - d.cursor
	if len(d.pendingMoves) == 0 && remaining > max(5, m.layout().Rows/2) {
		return nil
	}

	return m.load(request{
		tab:    demosTab,
		search: d.archive.GameSearch,
		before: d.archive.Next,
	})
}
