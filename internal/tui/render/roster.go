package render

import (
	"cmp"
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

// Both rosters reserve the frame, the color block and a gap before names.
func rosterTextWidth(width int) int { return width - 4 - len(blankMark) }

func (f frame) rosterLines(width, players int, heading string) []string {
	lines := make([]string, players+rosterFrameRows)
	blank := f.row(strings.Repeat(" ", width-4))
	lines[1], lines[len(lines)-2] = blank, blank
	if players > 0 {
		lines[2] = f.row(blankMark + muted.Render(heading))
	}
	return lines
}

func playerRow(colors quake.Colors, line string, selected bool) string {
	if !selected {
		return playerMark(colors) + line
	}
	// Keep the shirt and pants outside the highlight. Strip team styling
	// so it cannot interrupt the background partway through the row.
	line = ansi.Strip(line)
	if colors.Set {
		return playerMark(colors) + selectedPlayer.Render(line)
	}
	return selectedPlayer.Render(cursorMark + line)
}

func statColumns(frags, last string, gap int) string {
	stats := fmt.Sprintf("  %5s%*s%4s", frags, gap, "", last)
	return ansi.Truncate(stats, 11+gap, "...")
}

func showsTeam(mode string) bool { return mode != "1on1" && mode != "ffa" }

func serverSlots(s *quake.Server) string {
	return fmt.Sprintf("%d/%d", len(s.Players), s.Capacity)
}

func gameTitle(mode, tag string) string {
	if !strings.Contains(strings.ToLower(tag), strings.ToLower(mode)) {
		tag = strings.TrimSpace(mode + " " + tag)
	}
	return cmp.Or(tag, "Match")
}

// Keep the hostname without the live matchup suffix.
var matchupSuffix = regexp.MustCompile(`(?i) \([^()]+ vs\.? [^()]+\)$`)

func serverName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	name = matchupSuffix.ReplaceAllString(name, "")
	return cmp.Or(name, "Unknown server")
}
