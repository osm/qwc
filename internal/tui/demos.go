package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type demoList struct {
	pane
	loadState
	archive      browser.Archive
	pendingMoves []demoMove
}

// Keep page jumps distinct until the dates in the next batch are known.
type demoMove struct {
	rows int
	page bool
}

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

func (m *Model) replaceDemos(next browser.Archive) {
	d := &m.demos
	cursor := d.findSelection(next)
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

	// A new movement replaces a failed attempt. Explicit retry keeps it.
	if d.pending == nil {
		d.pendingMoves = nil
	}
	if len(d.pendingMoves) > 0 || !m.advanceDemo(move) {
		d.pendingMoves = append(d.pendingMoves, move)
	}
	return m.prefetchDemos()
}

// Return false only when this move needs another batch of results.
func (m *Model) advanceDemo(move demoMove) bool {
	steps := move.rows
	if move.page {
		steps = m.demoPageStep(1)
	}

	d := &m.demos
	target := d.cursor + steps
	replacing := d.pending != nil && d.pending.before == nil
	if target >= m.count() && d.archive.Next != nil && !replacing {
		return false
	}

	m.fitSelection(target)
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
