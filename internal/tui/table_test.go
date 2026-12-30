package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestServerModesUseConsecutiveRows(t *testing.T) {
	m, _ := serverModesModel(t)
	press(m, tea.KeyHome)

	for i, mapName := range []string{"dm4", "dm3", "dm4"} {
		line := viewLine(m, 3+i)
		if !strings.Contains(line, mapName) {
			t.Errorf("expected map %q, got %q", mapName, line)
		}
	}

	press(m, tea.KeyDown)
	if m.selectedServer().Name != "South" ||
		!strings.Contains(viewLine(m, 4), ">") {
		t.Fatal("expected the 2on2 server on the second row")
	}
}

func TestServerPagingOnSmallScreens(t *testing.T) {
	m, _ := serverModesModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	press(m, tea.KeyHome)
	checkScrollEdges(t, m, "│", "v")
	press(m, tea.KeyPgDown)
	checkScrollEdges(t, m, "^", "│")
	if m.selectedServer().Name != "North" ||
		!strings.Contains(viewLine(m, 4), ">") {
		t.Fatal("page down should move two servers")
	}

	press(m, tea.KeyPgUp)
	if m.selectedServer().Name != "Duel" {
		t.Fatal("page up should return to the first server")
	}
}

func TestEmptyServerList(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, tea.KeyRight)
	checkNoServers(t, m)
	press(m, 'e')
	checkNoServers(t, m)

	press(m, '/')
	press(m, 'z')
	press(m, tea.KeyEnter)
	checkNoServers(t, m)
	if !strings.HasSuffix(viewLine(m, m.height-3), "[esc] clear search │") {
		t.Error("missing clear search shortcut")
	}

	for _, size := range [][2]int{{44, 12}, {81, 25}, {144, 40}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		checkNoServers(t, m)
	}
}

func checkNoServers(t *testing.T, m *Model) {
	t.Helper()
	const message = "No active servers"
	view := ansi.Strip(m.View().Content)
	center := strings.Split(view, "\n")[m.height/2]
	left, _, found := strings.Cut(center, message)
	padding := m.width - len(message)
	start := ansi.StringWidth(left)
	if !found || strings.Count(view, message) != 1 ||
		start < padding/2 || start > (padding+1)/2 {
		t.Fatalf("expected centered %q:\n%s", message, view)
	}
}

func TestEmptyListMessages(t *testing.T) {
	m, _ := newTestModel(t)

	check := func(want string) {
		t.Helper()
		view := ansi.Strip(m.View().Content)
		lines := strings.Split(view, "\n")
		expected := "│" + strings.Repeat(" ", m.width-len(want)-3) +
			want +
			" │"
		if lines[m.height-3] != expected ||
			strings.Count(view, "No ") != 1 {
			t.Fatalf(
				"expected %q in bottom right corner:\n%s",
				want, view,
			)
		}
	}

	press(m, '2')
	m.search("unknown")
	check("No players.  [esc] clear search")

	press(m, '3')
	m.demos.archive.Games = nil
	check("No demos.")
	m.demos.archive.Query = "unknown"
	check("No demos.  [esc] clear search")
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	check("No demos.")
}

func TestListBorders(t *testing.T) {
	for _, width := range []int{44, 45, 54, 64, 75, 80, 144} {
		m, _ := newTestModel(t)
		m.Update(tea.WindowSizeMsg{Width: width, Height: 12})
		for _, key := range []rune{'1', '3'} {
			press(m, key)
			press(m, tea.KeyRight)
			checkTableFrame(t, m, key)

			initial := "[All]"
			if key == '3' {
				initial = "[4on4]"
			}
			press(m, '<')
			if !strings.Contains(viewLine(m, 0), initial) {
				t.Errorf("expected < to return to %s", initial)
			}
			press(m, '>')
			if !strings.Contains(m.View().Content, "[1on1]") {
				t.Error("expected > to wrap to 1on1")
			}
		}
	}
}

func checkTableFrame(t *testing.T, m *Model, key rune) {
	t.Helper()
	width := m.width
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	tableWidth := m.layout().Width
	tabs := "[Servers]  Players  Demos"
	modes := "  < All  [1on1]  2on2  4on4 >"
	if key == '3' {
		tabs = "Servers  Players  [Demos]"
		modes = "  < [1on1]  2on2  4on4 >"
	}
	if tableWidth < len(tabs)+len(modes) {
		modes = "  < [1on1] >"
	}
	indent := strings.Repeat(" ", (width-tableWidth-4)/2)
	rule := strings.Repeat("─", tableWidth+2)

	if len(lines) != m.height ||
		!strings.HasPrefix(lines[0], indent+"  "+tabs+"  ") ||
		!strings.HasSuffix(lines[0], modes) ||
		lines[1] != indent+"┌"+rule+"┐" ||
		lines[m.height-2] != indent+"└"+rule+"┘" ||
		!strings.Contains(lines[2], "Team") {
		t.Fatalf(
			"unexpected table frame at width %d:\n%s", width,
			m.View().Content,
		)
	}

	for i, line := range lines[2 : m.height-2] {
		content := strings.TrimSpace(line)
		divider := strings.HasPrefix(content, "├─") &&
			strings.HasSuffix(content, "─┤")
		right := " │"
		if i == m.layout().Rows && m.count() > i {
			right = " v"
		}
		row := strings.HasPrefix(content, "│ ") &&
			strings.HasSuffix(content, right)
		if !(divider ||
			row) ||
			ansi.StringWidth(content) != tableWidth+4 {
			t.Errorf(
				"misaligned table frame at width %d: %q",
				width, line,
			)
		}
	}

	footer := lines[len(lines)-1]
	rightEdge := len(indent) + 2 + tableWidth
	if ansi.StringWidth(lines[0]) != rightEdge ||
		ansi.StringWidth(footer) != rightEdge {
		t.Errorf(
			"misaligned controls at width %d: %q and %q", width,
			lines[0], footer,
		)
	}

	first := "[v] spectate"
	if key == '3' {
		first = "[o] play demo"
	}
	if !strings.HasPrefix(strings.TrimSpace(footer), first) {
		t.Errorf("unexpected footer on tab %c: %q", key, footer)
	}
}

func checkScrollEdges(t *testing.T, m *Model, first, last string) {
	t.Helper()
	top, bottom := viewLine(m, 3), viewLine(m, 2+m.layout().Rows)
	if !strings.HasSuffix(top, " "+first) ||
		!strings.HasSuffix(bottom, " "+last) {
		t.Fatalf("expected edges %s and %s:\n%s\n%s",
			first, last, top, bottom)
	}
}

func TestListScrollEdges(t *testing.T) {
	m, src := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	checkScrollEdges(t, m, "│", "│")
	press(m, 'e')
	checkScrollEdges(t, m, "│", "v")
	press(m, tea.KeyEnd)
	checkScrollEdges(t, m, "^", "│")

	src.servers[0].Players = scoreboardMatch().Players
	press(m, 'r')
	press(m, '2')
	checkScrollEdges(t, m, "│", "v")
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	checkScrollEdges(t, m, "^", "v")
	press(m, tea.KeyEnd)
	checkScrollEdges(t, m, "^", "│")

	m.search("kim")
	checkScrollEdges(t, m, "│", "│")
	press(m, tea.KeyEsc)
	checkScrollEdges(t, m, "│", "v")
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	checkScrollEdges(t, m, "│", "│")
}

func TestSearchBelowFrame(t *testing.T) {
	m, _ := newTestModel(t)
	for _, tab := range []rune{'1', '2', '3'} {
		press(m, tab)
		press(m, '/')
		if !strings.Contains(viewLine(m, m.height-1), "/ █") {
			t.Fatalf("tab %c: missing block cursor", tab)
		}
		send(
			m,
			tea.PasteMsg{
				Content: strings.Repeat("abc", 36) + "dm3",
			},
		)

		for _, width := range []int{44, 74, 80, 144} {
			m.Update(tea.WindowSizeMsg{Width: width, Height: 12})
			lines := strings.Split(
				ansi.Strip(m.View().Content), "\n",
			)
			last := strings.TrimSpace(lines[len(lines)-1])
			prefix := "/ "
			if width <= 80 {
				prefix += "..."
			}
			if !strings.HasPrefix(last, prefix) ||
				!strings.Contains(last, "dm3█") ||
				!strings.HasSuffix(last, "[esc] cancel") ||
				ansi.StringWidth(last) != m.layout().Width {
				t.Errorf(
					"search clipped at width %d: %q",
					width, last,
				)
			}
		}

		press(m, tea.KeyEsc)
	}
}

func TestServerHeading(t *testing.T) {
	m, _ := newTestModel(t)
	for _, key := range []rune{'1', 'e'} {
		press(m, key)
		for _, width := range []int{40, 76} {
			m.Update(
				tea.WindowSizeMsg{Width: width + 4, Height: 24},
			)

			tabs, _, _ := strings.Cut(viewLine(m, 0), "<")
			got := strings.TrimSpace(tabs)
			if got != "[Servers]  Players  Demos" {
				t.Errorf("expected only the tabs, got %q", got)
			}
		}
	}
}

func TestSearchFitsBesideTabs(t *testing.T) {
	m, _ := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 24})
	m.search("north")
	header := viewLine(m, 0)
	if !strings.Contains(header, "/ north") ||
		!strings.HasSuffix(header, "< [All] >") {
		t.Errorf("missing search or active mode: %s", header)
	}
}
