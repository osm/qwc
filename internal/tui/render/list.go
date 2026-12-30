package render

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

type Tab int

type List struct {
	Tab              Tab
	ShowEmptyHint    bool
	Mode, Query      string
	Search           *SearchInput
	Modes            []string
	Shortcuts        []string
	ClearHint        string
	SortHint         string
	RosterHint       string
	Cursor, Top      int
	Servers          []quake.Server
	Games            []quake.Game
	Recordings       []quake.Recording
	Remaining, Total int
	Players          []quake.ActivePlayer
	Roster           Roster
}

// A negative roster cursor hides the player highlight.
type Roster struct {
	Players     []quake.Player
	Top, Cursor int
}

const (
	Servers Tab = iota
	Players
	Demos
	LocalDemos
)

func (v List) render(width, height int, l Layout, hidden bool) string {
	v.Top = l.Top
	if v.RosterHint != "" && len(v.Roster.Players) > l.PlayerRows() {
		v.Shortcuts = append(slices.Clip(v.Shortcuts), v.RosterHint)
	}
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

	body := lines[1 : height-1]
	switch {
	case l.IsGrid():
		v.drawGrid(body, indent, l)
	case len(v.Players) > 0:
		for i, line := range v.playerTable(frameWidth, l.Rows) {
			body[i] = indent + line
		}
	default:
		v.drawEmpty(body, indent, l.Width)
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

func selectorLabel(label string, selected bool) string {
	if selected {
		return highlight.Render("[" + label + "]")
	}
	return muted.Render(label)
}

func (v List) heading(w int) string {
	// Reserve the selected mode and a few characters of the search
	// before choosing how much to abbreviate the tabs.
	reserved := 0
	if v.Tab == Demos || v.Tab == LocalDemos {
		reserved = max(4, min(12, ansi.StringWidth(v.Mode))) + 8
	}
	query := ""
	if v.Search == nil && v.Query != "" && w >= 56 {
		query = "    / " + v.Query
	}
	room := w - reserved - min(12, ansi.StringWidth(query))
	heading := v.tabs(room) + muted.Render(query)
	if reserved == 0 {
		return fit(heading, w)
	}
	modes := max(reserved, w-ansi.StringWidth(heading))
	return alignEnds(heading, "  "+v.modeSelector(modes-2), w)
}

func (v List) tabs(width int) string {
	names := [][]string{
		{"Servers", "Players", "Hub Demos", "Local Demos"},
		{"Servers", "Players", "Hub", "Local"},
	}
	for _, labels := range names {
		for i, label := range labels {
			labels[i] = selectorLabel(label, v.Tab == Tab(i))
		}
		for _, gap := range []string{"  ", " "} {
			line := strings.Join(labels, gap)
			if ansi.StringWidth(line) <= width {
				return line
			}
		}
	}
	return names[0][v.Tab]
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
		} else if v.Tab == LocalDemos && w >= 68 {
			hint = "   map:dm4 year:2001 format:qwz" + hint
		}
		return v.Search.render(w, hint)
	case v.Query != "" && w < 56:
		hints := v.ClearHint
		if v.SortHint != "" {
			hints = shortcutLine(w-12, v.SortHint, v.ClearHint)
		}
		return alignEnds("/ "+v.Query, muted.Render("   "+hints), w)
	case v.Tab == LocalDemos:
		return v.localFooter(w)
	default:
		return muted.Render(shortcutLine(w, v.Shortcuts...))
	}
}

func (v List) localFooter(w int) string {
	n := len(v.Recordings)
	pos := fmt.Sprintf("%d/%d", min(v.Cursor+1, n), n)
	if v.Remaining > 0 {
		done := v.Total - v.Remaining
		pos += fmt.Sprintf("  Indexing %d/%d", done, v.Total)
	}
	left := highlight.Render(pos)
	if v.SortHint != "" && len(pos)+2+len(v.SortHint) <= w {
		left += muted.Render("  " + v.SortHint)
	}
	room := w - ansi.StringWidth(left) - 2
	actions := shortcutLine(room, v.Shortcuts...)
	return alignEnds(left, muted.Render(actions), w)
}
