package render

import "github.com/osm/qwc/internal/quake"

// Two borders, a heading and a blank line at each end of the roster.
const rosterFrameRows = 5

// Each roster leaves a blank line before the next card or the actions.
func rosterCapacity(height int) int { return height - rosterFrameRows - 1 }

type Layout struct {
	Top                  int
	Width, Rows, preview int
	dividerGap           int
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
	if v.Tab == Players && !TooSmall(width, height) {
		w, rows := min(width, 140), rosterCapacity(height-2)
		top := min(v.Top, v.Cursor, len(v.Players)-rows)
		return Layout{
			Width: w - 4, Rows: rows,
			Top: max(0, top, v.Cursor-rows+1),
		}
	}
	if s := v.SelectedServer; s != nil {
		return MeasureList(width, height, s.PlayerFormat(), true)
	}
	return MeasureList(width, height, v.Mode, len(v.Games) > 0)
}

func MeasureList(width, height int, mode string, hasRows bool) Layout {
	// Reserve the controls above and below the frame, both borders and the
	// column headings.
	l := Layout{Width: max(1, min(96, width-4)), Rows: max(1, height-5)}
	if hasRows && !TooSmall(width, height) {
		// Keep the divider stable as the player count changes.
		preferred := previewHeight(mode)
		l.preview = min(preferred+2, l.Rows-max(2, l.Rows/4))

		// Give up the blank lines before clipping a full roster.
		if l.preview >= preferred {
			l.dividerGap = 1
		}
		l.Rows -= l.preview
	}
	return l
}

// Divider, match labels, values and player column labels take four lines.
func (l Layout) PlayerRows() int { return max(1, l.preview-4-2*l.dividerGap) }

func (s Stats) Layout(width, height int) DialogLayout {
	d := DialogLayout{
		Width: max(1, min(60, width-10)), marginY: 1,
		RowCount: len(s.Sheet.rows),
	}
	if s.Message != "" {
		d.RowCount = 1
	}

	// Reserve two margins, both borders, the summary and a bottom spacer.
	available := height - 6
	if d.RowCount > 0 {
		available-- // Blank line before the stats.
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

func separatorBefore(games []quake.Game, i int) bool {
	if i <= 0 || i >= len(games) {
		return false
	}
	a, b := games[i-1].Time.Local(), games[i].Time.Local()
	return a.Year() != b.Year() || a.YearDay() != b.YearDay()
}

// A date separator uses a screen row without adding a selectable demo.
func (l Layout) DemoPageSize(games []quake.Game, top int) int {
	rows := l.Rows
	for i := top + 1; i < len(games) && i < top+rows; i++ {
		if separatorBefore(games, i) {
			rows--
		}
	}
	return rows
}

// Find the first row that fits above last, counting gaps between dates.
func (l Layout) FirstVisible(games []quake.Game, last int) int {
	first := last + 1 - l.Rows
	if len(games) > 0 {
		for i := last; i > first && i > 0; i-- {
			if separatorBefore(games, i) {
				first++
			}
		}
	}
	return max(0, first)
}
