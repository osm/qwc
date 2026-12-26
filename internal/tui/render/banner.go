package render

import (
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type Banner struct {
	Text   string
	Failed bool
}

func (b Banner) Draw(width int) string {
	fill := accent
	if b.Failed {
		fill = warning
	}

	// Paths and error messages must stay on one terminal line.
	text := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, ansi.Strip(b.Text))

	limit := min(62, width-8)
	if excess := ansi.StringWidth(text) - limit; excess > 0 && !b.Failed {
		// Shorten long paths in the middle to show the file name.
		text = ansi.Truncate(text, limit/2, "...") +
			ansi.TruncateLeft(text, limit/2+excess, "")
	}
	text = ansi.Truncate(text, limit, "...")

	strip := lipgloss.NewStyle().
		Background(fill).Foreground(lipgloss.Color("#101C23")).
		Bold(true).Padding(0, 1).Render(text)
	return lipgloss.PlaceHorizontal(
		min(64, width-6), lipgloss.Center, strip,
	)
}
