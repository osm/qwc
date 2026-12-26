package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	accent    = lipgloss.Color("#78BFB6")
	highlight = lipgloss.NewStyle().Bold(true).Foreground(accent)
	muted     = lipgloss.NewStyle().Foreground(lipgloss.Color("#8793A1"))
	warning   = lipgloss.Color("#E58A80")
	border    = lipgloss.NewStyle().Foreground(accent)
)

// Labels are already styled. Leave space around each one and at least one
// horizontal stroke between them, even when a long title needs truncating.
func frameEdge(width int, leftCorner, left, right, rightCorner string) string {
	start, end := border.Render(leftCorner), border.Render(rightCorner)
	if ansi.StringWidth(right) > 0 {
		end = " " + ansi.Truncate(right, width-6, "...") +
			border.Render(" ─"+rightCorner)
	}

	room := width - 5 - ansi.StringWidth(end)
	if room > 0 && ansi.StringWidth(left) > 0 {
		start = border.Render(leftCorner+"─ ") +
			ansi.Truncate(left, room, "...") +
			" "
	}

	fill := strings.Repeat(
		"─", width-ansi.StringWidth(start)-ansi.StringWidth(end),
	)
	return start + border.Render(fill) + end
}

// fit measures display cells, including wide glyphs and excluding ANSI styles.
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	s = ansi.Truncate(s, w, "...")
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

func alignEnds(left, right string, width int) string {
	n := width - ansi.StringWidth(right)
	if n <= 0 {
		return fit(left, width)
	}
	return fit(left, n) + right
}

func framed(content string) string {
	return framedRow(content, border.Render("│"))
}

func framedRow(content, right string) string {
	return border.Render("│") + " " + content + " " + right
}
