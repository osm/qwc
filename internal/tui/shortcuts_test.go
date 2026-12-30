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
		strings.TrimSpace(footer) != want ||
		ansi.StringWidth(footer) != m.width-2 {
		t.Fatalf(
			"got footer %q, want %q at width %d", footer, want,
			m.width,
		)
	}
}

func TestTabShortcuts(t *testing.T) {
	m, _ := newTestModel(t)
	const serverActions = "[v] spectate  [t] qtv  [w] web qtv  [c] copy"
	const demoActions = "[o] play demo  [d] download  [c] copy"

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
	checkFooter(t, m, demoActions)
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

	shift(m, tea.KeyTab)
	checkFooter(t, m, "[l] play demo  [D] download  [y] copy")
	press(m, 'm')
	press(m, 'u')
	if !m.inStats() || m.demos.roster.cursor != 1 {
		t.Fatal("hidden player and stats shortcuts should still work")
	}
}
