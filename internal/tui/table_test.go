package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestServerModesUseConsecutiveCards(t *testing.T) {
	m, _ := serverModesModel(t)
	press(m, tea.KeyHome)
	for i, name := range []string{"North", "South", "Duel"} {
		if m.servers.cursor != i ||
			!strings.Contains(previewText(m), name) {
			t.Fatalf("expected %s on card %d", name, i)
		}
		press(m, tea.KeyDown)
	}
}

func TestServerPagingOnSmallScreens(t *testing.T) {
	m, _ := serverModesModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	press(m, tea.KeyHome)
	if m.layout().Rows != 1 {
		t.Fatal("expected one padded card on a short terminal")
	}
	for _, name := range []string{"South", "Duel"} {
		press(m, tea.KeyPgDown)
		if m.selectedServer().Name != name ||
			!strings.Contains(previewText(m), name) {
			t.Fatalf("page down missed %s", name)
		}
	}
	press(m, tea.KeyPgUp)
	if m.selectedServer().Name != "South" {
		t.Fatal("page up missed the previous card")
	}
}

func TestEmptyServerList(t *testing.T) {
	m, _ := newTestModel(t)
	m.search("missing")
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

	check := func(want, edge string, row int) {
		t.Helper()
		view := ansi.Strip(m.View().Content)
		lines := strings.Split(view, "\n")
		gap := strings.Repeat(" ", m.width-len(want)-3)
		expected := edge + gap + want + " " + edge
		if lines[row] != expected ||
			strings.Count(view, "No ") != 1 {
			t.Fatalf(
				"expected %q in bottom right corner:\n%s",
				want, view,
			)
		}
	}

	press(m, '2')
	m.search("unknown")
	check("No players.  [esc] clear search", "║", m.height-5)
	if viewLine(m, m.height-2) != "" {
		t.Fatal("expected a gap above the player actions")
	}

	press(m, '3')
	m.demos.archive.Games = nil
	check("No demos.", "│", m.height-3)
	m.demos.archive.Query = "unknown"
	check("No demos.  [esc] clear search", "│", m.height-3)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	check("No demos.", "│", m.height-3)
}

func TestCardControls(t *testing.T) {
	for _, width := range []int{44, 45, 54, 64, 75, 80, 144} {
		m, _ := newTestModel(t)
		m.Update(tea.WindowSizeMsg{Width: width, Height: 12})
		for _, key := range []rune{'1', '3'} {
			press(m, key)
			press(m, '>')
			checkCardControls(t, m, key)

			if key == '1' {
				continue
			}
			initial := "[4on4]"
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

func checkCardControls(t *testing.T, m *Model, key rune) {
	t.Helper()
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	w := m.layout().Width
	tabs := "[Servers]  Players  Hub Demos  Local Demos"
	if w < len(tabs) {
		tabs = "[Servers] Players Hub Demos Local Demos"
	}
	modes := ""
	action := "[v] spectate"
	if key == '3' {
		tabs = "Servers  Players  [Hub Demos]  Local Demos"
		if w < len(tabs)+12 {
			tabs = "Servers Players [Hub] Local"
			if w >= 42 {
				tabs = "Servers  Players  [Hub]  Local"
			}
		}
		modes = "  < [1on1]  2on2  4on4 >"
		action = "[o] play demo"
	}
	if w < len(tabs)+len(modes) {
		modes = "  < [1on1] >"
	}
	header, controls := lines[0], lines[len(lines)-1]
	if len(lines) != m.height ||
		!strings.HasPrefix(strings.TrimSpace(header), tabs) ||
		!strings.HasSuffix(header, modes) ||
		!strings.Contains(controls, action) ||
		ansi.StringWidth(controls) != ansi.StringWidth(header) {
		t.Fatalf("controls at %d:\n%s", m.width, m.View().Content)
	}
}

func TestLiveListPositions(t *testing.T) {
	m, src := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	press(m, 'e')
	press(m, tea.KeyEnd)
	if strings.Contains(viewLine(m, 11), "3/3") {
		t.Fatal("unexpected server position in footer")
	}

	src.servers[0].Players = scoreboardMatch().Players
	press(m, 'r')
	press(m, '2')
	for _, pos := range []string{"1/4", "2/4", "3/4", "4/4"} {
		if !strings.Contains(viewLine(m, 1), pos) {
			t.Fatalf("missing player position %s", pos)
		}
		press(m, tea.KeyDown)
	}
	m.search("kim")
	if !strings.Contains(viewLine(m, 1), "1/1") {
		t.Fatal("player position did not follow search")
	}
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

			got := strings.TrimSpace(viewLine(m, 0))
			want := "[Servers]  Players  Hub Demos  Local Demos"
			if width == 40 {
				want = strings.ReplaceAll(want, "  ", " ")
			}
			if got != want {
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
	want := "[Servers]  Players  Hub Demos  Local Demos    / north"
	if strings.TrimSpace(header) != want {
		t.Errorf("unexpected live search heading: %s", header)
	}
}
