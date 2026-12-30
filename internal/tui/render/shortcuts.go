package render

import (
	"strings"

	"charm.land/lipgloss/v2"
)

func Shortcut(key, label string) string {
	return "[" + key + "] " + label
}

// Keep complete hints on one line, dropping the least important ones first.
func shortcutLine(width int, hints ...string) string {
	for len(hints) > 0 {
		for _, gap := range []string{"  ", " "} {
			line := strings.Join(hints, gap)
			if len(line) <= width {
				return line
			}
		}
		hints = hints[:len(hints)-1]
	}
	return ""
}

func (v List) drawEmptyHint(lines []string, width int) {
	var hint string
	switch v.Tab {
	case Servers:
		lines[len(lines)/2] = lipgloss.PlaceHorizontal(
			width, lipgloss.Center,
			muted.Render("No active servers"),
		)
	case Demos:
		hint = "No demos."
	case LocalDemos:
		hint = "No local demos."
	case Players:
		hint = "No players."
	}

	// Narrow screens already show the clear shortcut in the footer.
	if v.Search == nil && v.Query != "" && width >= 56 {
		hint = strings.TrimSpace(hint + "  " + v.ClearHint + " search")
	}
	if hint != "" {
		lines[len(lines)-1] = lipgloss.PlaceHorizontal(
			width, lipgloss.Right, muted.Render(hint),
		)
	}
}
