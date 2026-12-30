package render

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

type Tab int

type List struct {
	Tab           Tab
	ShowEmptyHint bool
	Mode, Query   string
	Search        *SearchInput
	Modes         []string
	Shortcuts     []string
	ClearHint     string
	RosterHint    string
	Cursor, Top   int
	Servers       []quake.Server
	Games         []quake.Game
	Players       []quake.ActivePlayer
	Roster        Roster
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
