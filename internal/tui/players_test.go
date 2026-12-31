package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestPlayersTab(t *testing.T) {
	m, _ := serverModesModel(t)
	m.search("north")
	press(m, tea.KeyTab)

	view := ansi.Strip(m.View().Content)
	tabs := strings.TrimSpace(viewLine(m, 0))
	if tabs != "Servers  [Players]  Hub Demos  Local Demos" ||
		m.count() != 3 ||
		!strings.Contains(viewLine(m, 4), "Duel") {
		t.Fatalf("expected players across all modes:\n%s", view)
	}

	header := strings.Join(strings.Fields(viewLine(m, 3)), " ")
	if header != "║ Frags Player Map Mode Team Ping Server ║" {
		t.Fatalf("player header: %s", header)
	}

	for _, want := range []tab{demosTab, localTab, serverTab, playersTab} {
		press(m, tea.KeyTab)
		if m.active != want {
			t.Fatalf("expected tab %v, got %v", want, m.active)
		}
	}
	for _, want := range []tab{serverTab, localTab, demosTab, playersTab} {
		shift(m, tea.KeyTab)
		if m.active != want {
			t.Fatalf("expected tab %v, got %v", want, m.active)
		}
	}
}

func TestPlayerSearch(t *testing.T) {
	m, src := serverModesModel(t)
	m.search("north")
	calls := src.serverCalls

	press(m, '2')
	press(m, '/')
	send(m, tea.PasteMsg{Content: "kim dm3"})
	press(m, tea.KeyEnter)
	if m.count() != 1 || m.selectedServer().Name != "South" ||
		!strings.Contains(viewLine(m, 4), selectedRow(0, "Kim")) {
		t.Errorf("player search:\n%s", m.View().Content)
	}

	shift(m, tea.KeyTab)
	if m.active != serverTab || m.list().Query != "north" {
		t.Error("player search changed server search")
	}

	press(m, '2')
	if m.list().Query != "kim dm3" || src.serverCalls != calls {
		t.Error("switching tabs lost the query or reloaded servers")
	}
	press(m, tea.KeyEsc)
	if m.count() != 3 {
		t.Error("clear did not restore all players")
	}
}

func TestPlayersDirectoryLayout(t *testing.T) {
	m, _ := serverModesModel(t)
	press(m, '2')
	for _, w := range []int{44, 79, 80, 120, 160} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		press(m, tea.KeyHome)
		if m.layout().Rows != 16 || m.layout().IsGrid() {
			t.Errorf("expected a padded table at %d", w)
		}
		for range m.count() {
			line := viewLine(m, 4+m.players.cursor)
			p := m.players.rows[m.players.cursor]
			selected := selectedRow(p.Frags, p.Name)
			if !strings.Contains(line, p.Server.Name) ||
				!strings.Contains(line, p.Server.Map) ||
				!strings.Contains(line, selected) {
				t.Fatalf("wrong player at %d: %s", w, line)
			}
			press(m, tea.KeyDown)
		}
	}
}

func TestPlayersShowSelectedServer(t *testing.T) {
	m, src := newTestModel(t)
	server := &src.servers[0]
	server.Match = scoreboardMatch()
	server.Map, server.Mode, server.Tag = "dm2", "4on4", "mix"
	server.Name = "Fartshaker SA Antilag #1 (red vs. blue)"
	server.Capacity = 8
	press(m, 'r')
	press(m, '2')
	m.search("last")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	row := viewLine(m, 4)
	for _, want := range []string{
		"4on4 mix", "dm2", "Fartshaker SA Antilag #1", "3/8",
		selectedRow(-2, "Last"),
	} {
		if !strings.Contains(row, want) {
			t.Fatalf("missing %q on row: %s", want, row)
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	if !strings.Contains(viewLine(m, 6), "Fartshaker SA Antilag #1") ||
		strings.Contains(m.View().Content, "red vs.") {
		t.Fatal("expected the shortened name on the bottom border")
	}

	m.search("missing")
	if strings.Contains(m.View().Content, "Fartshaker") {
		t.Fatal("empty search kept the previous server")
	}
	press(m, tea.KeyEsc)
	if !strings.Contains(viewLine(m, 4), "Fartshaker") {
		t.Fatal("clearing search should show the first server")
	}
}

func TestPlayersShareServerRefresh(t *testing.T) {
	m, src := serverModesModel(t)
	fetch := keyCommand(m, 'r')
	press(m, '2')
	press(m, tea.KeyDown)
	if m.selectedServer().Name != "North" {
		t.Fatal("expected Ada on North")
	}

	src.servers[0].Players = []quake.Player{
		{Name: "Ada", Frags: 15}, {Name: "Aaron"},
	}
	m.Update(fetch())
	preview := ansi.Strip(m.View().Content)
	if m.players.cursor != 2 || m.selectedServer().Name != "North" ||
		!strings.Contains(preview, "Ada") ||
		!strings.Contains(preview, "Aaron") ||
		!strings.Contains(preview, "15") {
		t.Error("lost selection after a refresh from the Servers tab")
	}

	src.servers[0].Players = []quake.Player{{Name: "Zed"}}
	send(m, tickMsg{})
	if m.count() != 3 || !strings.Contains(m.View().Content, "Zed") {
		t.Error("Players did not refresh on the server timer")
	}

	press(m, '1')
	if m.servers.ranked[0].Name != "Zed" {
		t.Error("Servers still shows the previous roster")
	}
}

func TestPlayerServerActions(t *testing.T) {
	m, src := serverModesModel(t)
	server := &src.servers[1]
	server.QTVURL = "qw://7@tv.example:28000/qtvplay"
	server.WebQTVURL = "https://hub.quakeworld.nu/qtv/?address=south"
	press(m, '2')
	press(m, 'r')
	press(m, tea.KeyEnd)

	var opened, copied string
	m.openURL = captureLink(&opened)
	m.copyClipboard = func(_ context.Context, text string) bool {
		copied = text
		return true
	}

	for key, target := range map[rune]string{
		'v': server.SpectateURL, 't': server.QTVURL,
		'w': server.WebQTVURL,
	} {
		press(m, key)
		if opened != target {
			t.Errorf("%c opened %q, want %q", key, opened, target)
		}
	}

	press(m, 'c')
	if copied != server.Address {
		t.Errorf("copied %q, want %q", copied, server.Address)
	}
}

func TestEmptyPlayersAndRetry(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '2')
	src.err = errors.New("offline")
	press(m, 'r')
	if m.count() != 2 || !strings.Contains(m.status().text, "offline") {
		t.Error("failed refresh should keep the last player list")
	}

	src.err, src.servers = nil, nil
	press(m, 'r')
	view := m.View().Content
	if m.count() != 0 || !strings.Contains(view, "No players.") ||
		!strings.Contains(view, "╔") || !strings.Contains(view, "╝") {
		t.Error("expected empty Players view after retry")
	}

	for _, key := range "vtwceo" {
		if keyCommand(m, key) != nil {
			t.Errorf("unexpected action for %c on empty list", key)
		}
	}
}

func TestPlayerScrolling(t *testing.T) {
	m, src := newTestModel(t)
	s := &src.servers[0]
	for i := range 40 {
		p := quake.Player{Name: fmt.Sprintf("Player%02d", i)}
		s.Players = append(s.Players, p)
	}

	press(m, '2')
	press(m, 'r')
	press(m, tea.KeyEnd)

	for _, w := range []int{44, 80, 120} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 12})
		lines := strings.Split(ansi.Strip(m.View().Content), "\n")
		blank := "║" + strings.Repeat(" ", w-2) + "║"
		if lines[2] != blank || lines[8] != blank || lines[10] != "" {
			t.Fatalf("missing spacing at width %d", w)
		}
		if !strings.Contains(lines[6], "Player39") ||
			!strings.Contains(lines[6], "North") ||
			!strings.Contains(lines[7], selectedRow(0, "Kim")) ||
			!strings.Contains(lines[7], "South") {
			t.Fatalf("unexpected player or server at width %d", w)
		}
	}

	want := m.players.cursor - m.layout().Rows
	press(m, tea.KeyPgUp)
	if m.players.cursor != want ||
		!strings.Contains(viewLine(m, 4), selectedRow(0, "Player36")) {
		t.Error("page up should use the directory height")
	}
	press(m, tea.KeyHome)
	if !strings.Contains(viewLine(m, 4), selectedRow(0, "Ada")) {
		t.Error("home should return to the first player")
	}
}
