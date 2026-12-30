package render

import "strings"

func (v List) drawGrid(lines []string, indent string, l Layout) {
	// Gaps and shorter stacks can leave an earlier column blank on
	// any line. Track the occupied cells independently of ANSI styles.
	used := make([]int, len(lines))
	// Preview the next group without counting it as a page of matches.
	// Selecting a preview scrolls its full card into view.
	fullEnd := l.Top + l.Rows
	end := min(fullEnd+l.columns, l.count())
	for col := range min(l.columns, end-l.Top) {
		y := 0
		x := len(indent) + col*(l.cardWidth+1)
		for i := l.Top + col; i < end; i += l.columns {
			count := l.playerCount(i)
			room := rosterCapacity(len(lines) - y)
			if i >= fullEnd && visiblePlayers(count, room) < 1 {
				break
			}
			card := v.card(i).lines(l.cardWidth, min(count, room))
			for _, text := range card {
				pad := strings.Repeat(" ", x-used[y])
				lines[y] += pad + text
				used[y] = x + l.cardWidth
				y++
			}
			y++
		}
	}
}
