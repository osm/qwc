package render

// Two borders, a heading and a blank line at each end of the roster.
const rosterFrameRows = 5

// Each roster leaves a blank line before the next card or the actions.
func rosterCapacity(height int) int { return height - rosterFrameRows - 1 }

// Rows is the page capacity in entries. In a grid this counts cards
// across all columns, so paging and prefetching use the same size.
type Layout struct {
	Width, Top, Rows      int
	cardWidth, playerRows int
	matchGrid
}

type DialogLayout struct {
	Width, VisibleRows, RowCount int
	marginY                      int
	padTop                       bool
}

func (d DialogLayout) ClampScroll(position int) int {
	return max(0, min(position, d.RowCount-d.VisibleRows))
}

func TooSmall(width, height int) bool { return width < 44 || height < 12 }

func (v List) Layout(width, height int) Layout {
	entries := len(v.Games) + len(v.Servers) + len(v.Recordings)
	if TooSmall(width, height) || entries+len(v.Players) == 0 {
		return Layout{
			Width: max(1, min(96, width-4)), Top: v.Cursor, Rows: 1,
		}
	}
	height -= 2 // Tabs and actions.
	if v.Tab == Players {
		w, rows := min(width, 140), rosterCapacity(height)
		top := min(v.Top, v.Cursor, len(v.Players)-rows)
		return Layout{
			Width: w - 4, Rows: rows,
			Top: max(0, top, v.Cursor-rows+1),
		}
	}
	return v.measureGrid(width, height)
}

func (l Layout) IsGrid() bool { return l.columns > 0 }

func (l Layout) PlayerRows() int { return max(1, l.playerRows) }

func (s Stats) Layout(width, height int) DialogLayout {
	d := DialogLayout{
		Width: max(1, min(60, width-10)), marginY: 1,
		RowCount: len(s.Sheet.rows),
	}
	if s.Message != "" {
		d.RowCount = 1
	}

	// Two margins, both borders, the summary and a spacer need six lines.
	available := height - 6
	if d.RowCount > 0 {
		available-- // Only visible rows need a gap below the summary.
	}
	if d.RowCount > available {
		d.marginY = 0
		available += 2
	}

	d.padTop = height >= 16 && d.RowCount < available
	if d.padTop {
		available--
	}
	d.VisibleRows = max(1, available)
	return d
}
