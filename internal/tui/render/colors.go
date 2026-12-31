package render

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/osm/qwc/internal/quake"
)

// ezQuake's Sbar_ColorForMap selects palette.lmp index 16*i+8, or 0
// for color 16. CL_Color2ConColor uses min(channel/8, 15) per RGB digit.
// Keep those console colors for the shirt/pants marks. Lighten dark
// foregrounds separately so names (including black) stay legible.
var quakeColors = [...]struct{ mark, text string }{
	{"#FFFFFF", "#FFFFFF"},
	{"#AA7733", "#DFA560"},
	{"#9999EE", "#AAAAFF"},
	{"#666600", "#BABA55"},
	{"#880000", "#FF7777"},
	{"#BB8800", "#E5AC33"},
	{"#FF8866", "#FF8866"},
	{"#FFAA77", "#FFAA77"},
	{"#AA6688", "#D98CB0"},
	{"#BB6677", "#E78B9C"},
	{"#DDAA88", "#DDAA88"},
	{"#558866", "#80BB91"},
	{"#FFCC00", "#FFCC00"},
	{"#5555FF", "#8888FF"},
	{"#FF6611", "#FF883F"},
	{"#FF0000", "#FF5555"},
	{"#000000", "#909090"},
}

const colorCells = 2

var (
	colorBlock = strings.Repeat("▀", colorCells)
	blankMark  = strings.Repeat(" ", colorCells+1)
	cursorMark = strings.Repeat(" ", colorCells-1) + "> "
)

func playerMark(c quake.Colors) string {
	if !c.Set {
		return blankMark
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(quakeColors[c.Top].mark)).
		Background(lipgloss.Color(quakeColors[c.Bottom].mark)).
		Render(colorBlock) + " "
}

func teamName(name string, c quake.Colors) string {
	if name == "" {
		return ""
	}
	if c.Set {
		color := quakeColors[c.Top].text
		return bold.Foreground(lipgloss.Color(color)).Render(name)
	}
	// Older records and demos may only supply the team name.
	switch strings.ToLower(name) {
	case "red":
		return bold.Foreground(lipgloss.Color("#FA9086")).Render(name)
	case "blue":
		return bold.Foreground(lipgloss.Color("#88B8FF")).Render(name)
	}
	return name
}
