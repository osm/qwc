// Package render draws read-only snapshots. It has no access to the event
// loop, key bindings, network clients, or application services.
package render

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type Screen struct {
	List     List
	Stats    *Stats
	Banner   Banner
	QuitHint string
}

func (s Screen) Draw(width, height int) string {
	if TooSmall(width, height) {
		return ansi.Truncate(
			"Resize to 44x12 or larger - "+s.QuitHint,
			max(0, width), "",
		)
	}

	l := s.List.Layout(width, height)
	list := s.List.render(width, height, l, s.Stats != nil)
	if s.Stats == nil && s.Banner.Text == "" {
		return list
	}

	var overlay string
	if s.Banner.Text != "" {
		overlay = s.Banner.Draw(width)
	}
	if s.Stats != nil {
		list = muted.Faint(true).Render(ansi.Strip(list))
		d := s.Stats.dialog(width, height)
		overlay = d.render(width, height, s.Stats.Scroll, overlay)
	}

	return centeredOverlay(list, overlay, width, height)
}

func centeredOverlay(list, overlay string, width, height int) string {
	layer := lipgloss.NewLayer(overlay)
	x, y := (width-layer.Width())/2, (height-layer.Height())/2
	layer.X(x).Y(y).Z(1)
	return lipgloss.NewCompositor(lipgloss.NewLayer(list), layer).Render()
}
