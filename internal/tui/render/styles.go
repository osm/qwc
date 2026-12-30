package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type frame struct {
	lipgloss.Style
	lipgloss.Border
}

var (
	accent         = lipgloss.Color("#78BFB6")
	bold           = lipgloss.NewStyle().Bold(true)
	badge          = bold.Foreground(lipgloss.Color("#101C23"))
	selectedPlayer = badge.Background(accent)
	highlight      = bold.Foreground(accent)

	muted   = lipgloss.NewStyle().Foreground(lipgloss.Color("#8793A1"))
	warning = lipgloss.Color("#E58A80")
	border  = frame{
		lipgloss.NewStyle().Foreground(accent), lipgloss.NormalBorder(),
	}
	idleCard    = frame{muted, lipgloss.NormalBorder()}
	activeFrame = frame{highlight, lipgloss.DoubleBorder()}
)

func (f frame) top(width int, left, right string) string {
	return f.edge(width, f.TopLeft, f.Top, f.TopRight, left, right)
}

func (f frame) bottom(width int, left, right string) string {
	return f.edge(width, f.BottomLeft, f.Bottom, f.BottomRight, left, right)
}

// Measure the right label first so a long server name cannot crowd out
// the timestamp or tag.
func (f frame) edge(
	width int, leftCorner, stroke, rightCorner, left, right string,
) string {
	start, end := f.Render(leftCorner), f.Render(rightCorner)
	if ansi.StringWidth(right) > 0 {
		end = " " + ansi.Truncate(right, width-6, "...") +
			f.Render(" "+stroke+rightCorner)
	}

	room := width - 5 - ansi.StringWidth(end)
	if room > 0 && ansi.StringWidth(left) > 0 {
		start = f.Render(leftCorner+stroke+" ") +
			ansi.Truncate(left, room, "...") +
			" "
	}

	fill := strings.Repeat(
		stroke, width-ansi.StringWidth(start)-ansi.StringWidth(end),
	)
	return start + f.Render(fill) + end
}

// Counting bytes or runes would misalign columns for wide names or
// labels containing ANSI styles.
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

func (f frame) row(content string) string {
	edge := f.Render(f.Left)
	return edge + " " + content + " " + edge
}

func framed(content string) string {
	return framedRow(content, border.Render("│"))
}

func framedRow(content, right string) string {
	return border.Render("│") + " " + content + " " + right
}
