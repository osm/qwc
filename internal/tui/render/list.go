package render

import (
	"cmp"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

type Tab int

// List contains only the visible tab's data and the labels for its controls.
type List struct {
	Tab                    Tab
	Editing, ShowEmptyHint bool
	HasMore                bool
	Mode, Query, Draft     string
	Modes                  []string
	Shortcuts              []string
	CancelHint, ClearHint  string
	Cursor, Top            int
	Servers                []quake.Server
	Games                  []quake.Game
	Players                []quake.ActivePlayer
	SelectedServer         *quake.Server
	Roster                 Roster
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
		rule := strings.Repeat("─", frameWidth-2)
		lines[0] = indent + "  " + v.heading(l.Width)
		lines[1] = indent + border.Render("┌"+rule+"┐")
		lines[height-2] = indent + border.Render("└"+rule+"┘")
		lines[height-1] = indent + "  " +
			lipgloss.PlaceHorizontal(
				l.Width, lipgloss.Right, v.footer(l.Width),
			)
	}

	split := height - 2 - l.preview
	v.drawRows(lines[2:split], indent, l.Width, hidden)
	if !hidden && l.preview > 0 {
		v.preview(l).draw(lines[split:height-2], indent)
	}

	return strings.Join(lines, "\n")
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
	if q := v.Query; !v.Editing && q != "" && w >= 56 {
		heading += muted.Render("    / " + q)
	}
	if v.Tab == Players {
		return fit(heading, w)
	}

	// Reserve the compact mode selector even for a long search.
	room := max(len("< [4on4] >"), w-ansi.StringWidth(heading)-2)
	return alignEnds(heading, "  "+v.modeSelector(room), w)
}

func (v List) modeSelector(width int) string {
	selected := v.Mode
	modes := v.Modes
	// Reserve angle brackets, selection brackets and spaces around labels.
	fullWidth := 4
	for _, mode := range modes {
		fullWidth += 2 + ansi.StringWidth(cmp.Or(mode, "All"))
	}
	if !slices.Contains(modes, selected) || fullWidth > width {
		modes = []string{selected}
	}

	var labels []string
	for _, mode := range modes {
		label := cmp.Or(mode, "All")
		label = ansi.Truncate(label, min(12, width-6), "...")
		labels = append(labels, selectorLabel(label, mode == selected))
	}
	return muted.Render("< ") + strings.Join(labels, "  ") +
		muted.Render(" >")
}

func (v List) footer(w int) string {
	switch {
	case v.Editing:
		hint := "   " + v.CancelHint
		if v.Tab == Demos && w >= 68 {
			hint = "   player, map:dm4, mode:2on2" + hint
		}

		text := v.Draft
		room := w - len("/ |") - len(hint)
		if excess := ansi.StringWidth(text) - room; excess > 0 {
			// Allow for a wide character at the cut.
			text = ansi.TruncateLeft(
				text, excess+len("...")+1, "...",
			)
		}

		return alignEnds(
			highlight.Render("/ ")+text+highlight.Render("|"),
			muted.Render(hint), w,
		)
	case v.Query != "" && w < 56:
		return alignEnds(
			"/ "+v.Query, muted.Render("   "+v.ClearHint), w,
		)
	default:
		return muted.Render(shortcutLine(w, v.Shortcuts...))
	}
}
