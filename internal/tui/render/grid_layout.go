package render

import "github.com/osm/qwc/internal/quake"

type matchGrid struct {
	servers         []quake.Server
	games           []quake.Game
	recordings      []quake.Recording
	columns, height int
}

func (g matchGrid) count() int {
	return len(g.servers) + len(g.games) + len(g.recordings)
}

func (g matchGrid) playerCount(i int) int {
	if len(g.recordings) > 0 {
		return len(g.recordings[i].Preview().Players)
	}
	if len(g.games) > 0 {
		return len(g.games[i].Players)
	}
	return len(g.servers[i].Players)
}

// A clipped roster reserves one row for the ellipsis. Scrolling and
// paging must count only the rows that actually show players.
func visiblePlayers(count, rows int) int {
	if count > rows {
		return max(0, rows-1)
	}
	return count
}

// Each column stacks independently. Page through complete groups of
// cards so moving the selection never changes a server's column.
func (g matchGrid) fit(start, step int) int {
	used := make([]int, g.columns)
	last := start
	for i := start; i >= 0 && i < g.count(); i += step * g.columns {
		for col := range min(g.columns, g.count()-i) {
			// Each card owns the blank line that follows it.
			rows := g.playerCount(i+col) + rosterFrameRows + 1
			used[col] += min(rows, g.height)
			if used[col] > g.height {
				return last
			}
		}
		last = i
	}
	return last
}

func (v List) measureGrid(width, height int) Layout {
	// Each additional column needs 39 cells and a gap.
	cols := 1
	if width >= 104 {
		cols = (width + 1) / 40
	}
	g := matchGrid{
		servers: v.Servers, games: v.Games, columns: cols,
		height: height, recordings: v.Recordings,
	}
	selected := v.Cursor / cols * cols
	first := g.fit(selected, -1)
	top := max(first, min(v.Top/cols*cols, selected))
	last := g.fit(top, 1)
	if last+cols >= g.count() {
		// Fill the last page after a resize or refresh.
		top = g.fit(last, -1)
	}
	w := (width+1)/cols - 1
	frameWidth := w*cols + cols - 1
	count := g.playerCount(v.Cursor)
	return Layout{
		Width: frameWidth - 4, Top: top, Rows: last - top + cols,
		cardWidth: w, matchGrid: g,
		playerRows: visiblePlayers(count, rosterCapacity(height)),
	}
}

// ArrowStep never wraps to a different row. The next row may still
// need to be fetched, so the caller checks the end of the list.
func (l Layout) ArrowStep(cursor, dx, dy int) int {
	cols := max(1, l.columns)
	if col := cursor%cols + dx; col < 0 || col >= cols {
		return 0
	}
	return dy*cols + dx
}

// A page of duels may be followed by a single large FFA. Limit the
// jump so the first unseen row remains on screen in either direction.
func (l Layout) PageStep(cursor, direction int) int {
	delta := direction * l.Rows
	g := l.matchGrid
	if !l.IsGrid() {
		return delta
	}
	if direction > 0 && l.Top+l.Rows < g.count() {
		last := g.fit(l.Top+l.Rows, 1)
		return min(delta, last-cursor/g.columns*g.columns)
	}
	if direction < 0 && l.Top > 0 {
		first := g.fit(l.Top-g.columns, -1)
		return max(delta, first-cursor/g.columns*g.columns)
	}
	return delta
}
