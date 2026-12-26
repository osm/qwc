package render

import (
	"cmp"
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func playerSummary(player quake.Player, hasTeams bool, width int) string {
	frags := metric("Frags", player.Frags)
	if !hasTeams {
		return statRow{left: frags}.render(width)
	}

	team := ansi.Truncate(
		cmp.Or(player.Team, "-"), statColumnWidth(width)-len("Team "),
		"...",
	)
	return pair(metric("Team", team), frags).render(width)
}

// Stat sections share two equal columns with any spare cell in the gutter.
func statColumnWidth(width int) int {
	gap := 4
	if width < 46 {
		gap = 2
	}
	return max(1, (width-gap)/2)
}

func (s Sheet) render(width int) []string {
	rows := make([]string, len(s.rows))
	for i, row := range s.rows {
		rows[i] = row.render(width)
	}
	return rows
}

func (row statRow) render(width int) string {
	if row == (statRow{}) {
		return ""
	}

	col := statColumnWidth(width)
	gutter := strings.Repeat(" ", max(0, width-2*col))
	left := row.left.render(col, row.heading)
	right := row.right.render(col, row.heading)
	return fit(left, col) + gutter + fit(right, col)
}

func (c statCell) render(width int, heading bool) string {
	if c.label == "" {
		return ""
	}

	label := c.label
	if c.short != "" && width < 20 {
		label = c.short
	}
	if !heading {
		label = muted.Render(label)
	}

	if c.lg != "" {
		w := width / 4
		label = fit(label, width-2*w) +
			fmt.Sprintf("%*s%*s", w, c.lg, w, c.rl)
	}

	if heading {
		return lipgloss.NewStyle().Bold(true).Render(label)
	}
	if c.value != "" {
		return alignEnds(label, " "+c.value, width)
	}
	return label
}
