package render

import "github.com/charmbracelet/x/ansi"

// SearchInput holds the visible draft split at the insertion point.
type SearchInput struct {
	Left, Right, CancelHint string
}

func (s SearchInput) render(width int, hint string) string {
	prompt := highlight.Render("/ ")
	cursor := highlight.Render("█")
	room := width - ansi.StringWidth(prompt+cursor+hint)
	// Keep context on both sides. alignEnds clips the right edge.
	room -= min(room/2, ansi.StringWidth(s.Right))
	if excess := ansi.StringWidth(s.Left) - room; excess > 0 {
		// The cut can split a two-cell character.
		s.Left = ansi.TruncateLeft(s.Left, excess+len("...")+1, "...")
	}
	text := prompt + s.Left + cursor + s.Right
	return alignEnds(text, muted.Render(hint), width)
}
