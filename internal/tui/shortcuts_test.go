package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/config"
	"github.com/osm/qwc/internal/tui/keys"
)

func checkFooter(t *testing.T, m *Model, want string) {
	t.Helper()
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	footer := lines[len(lines)-1]
	if len(lines) != m.height ||
		!strings.HasSuffix(footer, want) ||
		ansi.StringWidth(footer) != m.width-2 {
		t.Fatalf(
			"got footer %q, want %q at width %d", footer, want,
			m.width,
		)
	}
}

const demoActions = "[o] play demo  [d] download  [c] copy  [enter] stats"

func TestServerFooter(t *testing.T) {
	m, src := newTestModel(t)
	src.servers[1].Mode, src.servers[1].Map = "ffa", "misdm11c"
	press(m, 'r')
	// Both cards just fit with a blank line above the actions.
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 16})
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	blank := "│" + strings.Repeat(" ", 78) + "│"
	if !strings.Contains(lines[8], "misdm11c") || lines[9] != blank ||
		!strings.Contains(lines[10], "Player") || lines[12] != blank ||
		!strings.HasPrefix(lines[13], "└─ South ") || lines[14] != "" ||
		!strings.Contains(lines[15], "[v] spectate") {
		t.Fatalf("unexpected server footer:\n%s", m.View().Content)
	}
}

func TestDemoFooter(t *testing.T) {
	m, _ := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 106, Height: 26})
	press(m, '3')
	m.moveTo(24)
	m.demos.archive.Games[25].Server = "South (red vs. blue)"
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	if strings.TrimSpace(lines[25]) != demoActions ||
		strings.TrimSpace(lines[24]) != "" ||
		!strings.Contains(lines[23], "╚═ Hub ═") ||
		!strings.Contains(lines[23], "└─ South ─") ||
		m.layout().Rows != 6 {
		t.Fatalf("unexpected demo footer:\n%s", m.View().Content)
	}
}

func TestTabShortcuts(t *testing.T) {
	m, _ := newTestModel(t)
	const serverActions = "[v] spectate  [t] qtv  [w] web qtv  [c] copy"

	checkFooter(t, m, serverActions)
	press(m, 'e')
	checkFooter(t, m, serverActions)

	press(m, tea.KeyTab)
	checkFooter(t, m, serverActions)
	press(m, tea.KeyTab)
	checkFooter(t, m, demoActions)
	press(m, '/')
	press(m, tea.KeyEsc)
	checkFooter(t, m, demoActions)

	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	checkFooter(t, m, "[o] play demo  [d] download  [c] copy")
	press(m, tea.KeyTab)
	checkFooter(t, m, "[o] play")
	press(m, tea.KeyTab)
	checkFooter(t, m, "[v] spectate  [t] qtv  [w] web qtv")
}

func TestCustomTabShortcuts(t *testing.T) {
	m, _ := newTestModel(t)
	bindings, err := keys.New([]config.Binding{
		{Key: "a", Action: "spectate"},
		{Key: "b", Action: "qtv"},
		{Key: "W", Action: "webqtv"},
		{Key: "y", Action: "copy"},
		{Key: "i", Action: "show_empty"},
		{Key: "u", Action: "stats"},
		{Key: "z", Action: "sort"},
		{Key: "l", Action: "play"}, {Key: "D", Action: "download"},
		{Key: "h", Action: "player_up"},
		{Key: "m", Action: "player_down"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.bindings = bindings

	checkFooter(t, m, "[a] spectate  [b] qtv  [W] web qtv  [y] copy")
	press(m, 'i')
	if !m.feed.data.IncludeEmpty {
		t.Fatal("the hidden shortcut should still toggle empty servers")
	}

	press(m, '4')
	checkFooter(t, m, "[l] play  [y] copy path  [/] search  [r] rescan")
	press(m, 'z')
	if !strings.Contains(viewLine(m, 23), "Oldest first  [z] sort") {
		t.Fatal("expected remapped sort key and current order")
	}
	press(m, '3')
	checkFooter(t, m, "[l] play demo  [D] download  [y] copy  [u] stats")
	press(m, 'm')
	press(m, 'u')
	if !m.inStats() || m.demos.roster.cursor != 1 {
		t.Fatal("hidden player and stats shortcuts should still work")
	}
}
