package render

import (
	"cmp"
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

type dialog struct {
	DialogLayout
	title, mapName, summary, actions string
	rows                             []string
}

// Stats can have an empty sheet and message while the banner reports
// progress. The dialog still needs to show the selected player's summary.
type Stats struct {
	Player           quake.Player
	Map              string
	TeamGame         bool
	Sheet            Sheet
	Message, Actions string
	Scroll           int
}

func (s Stats) dialog(width, height int) dialog {
	d := dialog{DialogLayout: s.Layout(width, height), actions: s.Actions}
	d.title = cmp.Or(s.Player.Name, "Unknown player")
	d.mapName = s.Map
	d.summary = playerSummary(s.Player, s.TeamGame, d.Width)

	d.rows = s.Sheet.render(d.Width)
	if s.Message != "" {
		d.rows = []string{s.Message}
	}
	return d
}

func (d dialog) topBorder() string {
	mapName := ansi.Truncate(d.mapName, d.Width/2, "...")
	return border.top(
		d.Width+6, muted.Render(d.title), muted.Render(mapName),
	)
}

func (d dialog) render(width, height, scroll int, banner string) string {
	scroll = d.ClampScroll(scroll)
	end := min(len(d.rows), scroll+d.VisibleRows)
	position, spacer := d.scrollPosition(scroll, end)

	lines := make([]string, 0, end-scroll+4)
	if d.padTop {
		lines = append(lines, d.line(""))
	}
	lines = append(lines, d.line(d.summary))
	if len(d.rows) > 0 {
		lines = append(lines, d.line(""))
	}

	for _, row := range d.rows[scroll:end] {
		lines = append(lines, d.line(row))
	}
	if d.marginY > 0 || banner == "" {
		lines = append(lines, d.line(spacer))
	}

	bottom := border.bottom(
		d.Width+6, muted.Render(position), muted.Render(d.actions),
	)
	body := d.topBorder() + "\n" + strings.Join(lines, "\n") + "\n" + bottom
	return d.place(body, banner, width, height-len(lines)-3)
}

func (d dialog) scrollPosition(scroll, end int) (position, spacer string) {
	if len(d.rows) <= d.VisibleRows {
		return "", ""
	}
	position = fmt.Sprintf("%d-%d/%d", scroll+1, end, len(d.rows))
	if ansi.StringWidth(position+d.actions)+3 > d.Width {
		return "", muted.Render(position)
	}
	return position, ""
}

func (d dialog) line(text string) string {
	return border.row(" " + fit(text, d.Width) + " ")
}

func (d dialog) place(body, banner string, width, room int) string {
	// A narrow strip of the list would show only fragments of names.
	gutter := 2
	if space := (width - d.Width - 6) / 2; space < 16 {
		gutter = space
	}
	frame := lipgloss.NewStyle().Margin(d.marginY, gutter)
	if banner == "" {
		return frame.Render(body)
	}

	// Balance the banner and its gap with space above the frame so
	// showing a message doesn't push the dialog off center.
	room = max(0, room)
	gap := min(1, room)
	frame = frame.MarginTop(min(1+gap, room-gap)).MarginBottom(gap)
	return lipgloss.JoinVertical(
		lipgloss.Center, frame.Render(body), banner,
	)
}
