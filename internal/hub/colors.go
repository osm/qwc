package hub

import "github.com/osm/qwc/internal/quake"

type colorRecord struct {
	Top    *int `json:"top_color"`
	Bottom *int `json:"bottom_color"`
}

func (c colorRecord) colors() quake.Colors {
	return decodeColors(c.Top, c.Bottom)
}

// The archive stores shirt and pants together. Use the same validation
// as the live feed, including the distinction between absent and zero.
type gameColors [2]*int

func (c gameColors) colors() quake.Colors {
	return decodeColors(c[0], c[1])
}

func decodeColors(top, bottom *int) quake.Colors {
	valid := func(i *int) bool { return i != nil && *i >= 0 && *i <= 16 }
	switch {
	case !valid(top) && !valid(bottom):
		return quake.Colors{}
	case !valid(top):
		top = bottom
	case !valid(bottom):
		bottom = top
	}
	return quake.Colors{Top: *top, Bottom: *bottom, Set: true}
}
