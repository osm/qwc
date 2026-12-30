package render

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

type Tab int

// List contains only the visible tab's data and the labels for its controls.
type List struct {
	Tab            Tab
	ShowEmptyHint  bool
	HasMore        bool
	Mode, Query    string
	Search         *SearchInput
	Modes          []string
	Shortcuts      []string
	ClearHint      string
	Cursor, Top    int
	Servers        []quake.Server
	Games          []quake.Game
	Players        []quake.ActivePlayer
	SelectedServer *quake.Server
	Roster         Roster
}

// Roster is already ranked by frags. A negative cursor hides the selector.
type Roster struct {
	Players     []quake.Player
	Sheets      map[quake.Player]Sheet
	Top, Cursor int
}

const (
	Servers Tab = iota
	Players
	Demos
)

func (v List) render(width, height int, l Layout, hidden bool) string {
	frameWidth := l.Width + 4
	indent := strings.Repeat(" ", (width-frameWidth)/2)
	lines := make([]string, height)

	if !hidden {
		lines[0] = indent + "  " + v.heading(l.Width)
		lines[height-1] = indent + "  " +
			lipgloss.PlaceHorizontal(
				l.Width, lipgloss.Right, v.footer(l.Width),
			)
	}

	if v.Tab == Players {
		v.Top = l.Top
		body := lines[1 : height-1]
		if len(v.Players) == 0 {
			v.drawEmpty(body, indent, l.Width)
		} else {
			for i, line := range v.playerTable(frameWidth, l.Rows) {
				body[i] = indent + line
			}
		}
		return strings.Join(lines, "\n")
	}
	if !hidden {
		lines[1] = indent + border.top(frameWidth, "", "")
		lines[height-2] = indent + border.bottom(frameWidth, "", "")
	}
	split := height - 2 - l.preview
	v.drawRows(lines[2:split], indent, l.Width, hidden)
	if !hidden && l.preview > 0 {
		v.preview(l).draw(lines[split:height-2], indent)
	}

	return strings.Join(lines, "\n")
}

func (v List) drawEmpty(lines []string, indent string, width int) {
	f, padding := border, 0
	if v.Tab == Players {
		f, padding = activeFrame, 1
		lines = lines[:len(lines)-1] // Gap above the actions.
	}
	lines[0] = indent + f.top(width+4, "", "")
	lines[len(lines)-1] = indent + f.bottom(width+4, "", "")
	body := lines[1 : len(lines)-1]
	if v.ShowEmptyHint {
		v.drawEmptyHint(body[padding:len(body)-padding], width)
	}
	for i, line := range body {
		body[i] = indent + f.row(fit(line, width))
	}
}

func (v List) drawRows(lines []string, indent string, width int, hidden bool) {
	more := v.fillRows(lines, width-2)
	if v.ShowEmptyHint {
		v.drawEmptyHint(lines, width)
	}

	for i, row := range lines {
		field := fit(row, width)
		switch {
		case hidden:
			lines[i] = indent + "  " + field + "  "
		case i == 1 && v.Top > 0:
			up := highlight.Render("^")
			lines[i] = indent + framedRow(field, up)
		case i == len(lines)-1 && more:
			down := highlight.Render("v")
			lines[i] = indent + framedRow(field, down)
		default:
			lines[i] = indent + framed(field)
		}
	}
}

// Report whether any entries remain after accounting for gaps between dates.
func (v List) fillRows(lines []string, width int) bool {
	lines[0] = muted.Render("  " + v.columnNames(width))
	count := len(v.Servers) + len(v.Players) + len(v.Games)
	next := v.Top
	for row := 1; row < len(lines) && next < count; row++ {
		if next > v.Top && separatorBefore(v.Games, next) {
			row++
			if row == len(lines) {
				break
			}
		}
		lines[row] = v.tableLine(next, width)
		next++
	}
	return count > 0 && (next < count || v.HasMore)
}

func selectorLabel(label string, selected bool) string {
	if selected {
		return highlight.Render("[" + label + "]")
	}
	return muted.Render(label)
}

func (v List) heading(w int) string {
	heading := selectorLabel("Servers", v.Tab == Servers) + "  " +
		selectorLabel("Players", v.Tab == Players) + "  " +
		selectorLabel("Demos", v.Tab == Demos)
	if q := v.Query; v.Search == nil && q != "" && w >= 56 {
		heading += muted.Render("    / " + q)
	}
	if v.Tab != Demos {
		return fit(heading, w)
	}

	// The active mode must stay visible even when the search is clipped.
	room := max(len("< [4on4] >"), w-ansi.StringWidth(heading)-2)
	return alignEnds(heading, "  "+v.modeSelector(room), w)
}

func (v List) modeSelector(width int) string {
	selected := v.Mode
	modes := v.Modes
	// Reserve angle brackets, selection brackets and spaces around labels.
	fullWidth := 4
	for _, mode := range modes {
		fullWidth += 2 + ansi.StringWidth(mode)
	}
	if !slices.Contains(modes, selected) || fullWidth > width {
		modes = []string{selected}
	}

	var labels []string
	for _, mode := range modes {
		label := ansi.Truncate(mode, min(12, width-6), "...")
		labels = append(labels, selectorLabel(label, mode == selected))
	}
	return muted.Render("< ") + strings.Join(labels, "  ") +
		muted.Render(" >")
}

func (v List) footer(w int) string {
	switch {
	case v.Search != nil:
		hint := "   " + v.Search.CancelHint
		if v.Tab == Demos && w >= 68 {
			hint = "   player, map:dm4, mode:2on2" + hint
		}
		return v.Search.render(w, hint)
	case v.Query != "" && w < 56:
		return alignEnds(
			"/ "+v.Query, muted.Render("   "+v.ClearHint), w,
		)
	default:
		return muted.Render(shortcutLine(w, v.Shortcuts...))
	}
}
