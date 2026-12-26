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
	m.servers.search("north")
	press(m, tea.KeyTab)

	view := ansi.Strip(m.View().Content)
	tabs := strings.TrimSpace(viewLine(m, 0))
	if tabs != "Servers  [Players]  Demos" || m.count() != 3 ||
		!strings.Contains(previewText(m), "Duel") {
		t.Fatalf("expected players across all modes:\n%s", view)
	}

	header := strings.Join(strings.Fields(viewLine(m, 2)), " ")
	if header != "│ Player Map Tag Status │" {
		t.Fatalf("player header: %s", header)
	}

	for _, want := range []tab{demosTab, serverTab, playersTab} {
		press(m, tea.KeyTab)
		if m.active != want {
			t.Fatalf("expected tab %v, got %v", want, m.active)
		}
	}
}

func TestPlayerSearch(t *testing.T) {
	m, src := serverModesModel(t)
	m.servers.search("north")
	calls := src.serverCalls

	press(m, '2')
	press(m, '/')
	send(m, tea.PasteMsg{Content: "kim dm3"})
	press(m, tea.KeyEnter)
	if m.count() != 1 || m.selectedServer().Name != "South" ||
		!strings.Contains(previewText(m), "Kim") {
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

func TestPlayerPreviewMatchesServerSize(t *testing.T) {
	m, _ := serverModesModel(t)
	for _, height := range []int{12, 24, 32} {
		m.Update(tea.WindowSizeMsg{Width: 80, Height: height})
		for _, mode := range gameModes {
			press(m, tea.KeyRight)
			want := previewText(m)
			press(m, '2')
			m.search(mode)
			if want == "" || previewText(m) != want {
				t.Fatalf("preview mismatch for %s at 80x%d",
					mode, height)
			}
			press(m, '1')
		}
		press(m, tea.KeyRight) // Return to All for the next height.
	}
}

func TestPlayersShowFullServerPreview(t *testing.T) {
	m, src := newTestModel(t)
	server := &src.servers[0]
	server.Match = scoreboardMatch()
	server.Map, server.Mode, server.Tag = "dm2", "4on4", "mix"
	server.Status = "9 min left"
	press(m, 'r')
	want := previewText(m)

	press(m, '2')
	m.search("last")
	got := previewText(m)
	if m.count() != 1 || got != want {
		t.Fatalf("server preview changed after player search:\n%s", got)
	}

	m.search("missing")
	if previewText(m) != "" {
		t.Fatal("empty search kept the previous server preview")
	}
	press(m, tea.KeyEsc)
	if !strings.Contains(previewText(m), "South") {
		t.Fatal("clearing search should preview Kim's server")
	}
}

func TestPlayerRosterScroll(t *testing.T) {
	m, src := newTestModel(t)
	src.servers[0].Players = scoreboardMatch().Players
	press(m, 'r')
	press(m, '2')
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	m.search("north")
	if !strings.Contains(previewText(m), "Winner") {
		t.Fatal("the roster should start with the highest fragger")
	}

	shift(m, tea.KeyDown)
	send(m, tickMsg{})
	got := previewText(m)
	if !strings.Contains(got, "Tied") ||
		!strings.Contains(got, "Player 2/3") ||
		!strings.Contains(viewLine(m, 3), "> Last") {
		t.Fatalf("lost roster scroll or selection:\n%s", got)
	}

	press(m, tea.KeyDown)
	if !strings.Contains(viewLine(m, 4), "> Tied") ||
		previewText(m) != got {
		t.Fatal("switching players on one server changed the preview")
	}

	press(m, '1')
	if !strings.Contains(previewText(m), "Winner") {
		t.Fatal("scrolling in Players changed the Servers roster")
	}
	press(m, '2')
	shift(m, tea.KeyDown)
	if !strings.Contains(previewText(m), "Last") {
		t.Fatal("could not scroll to the last player")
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
	preview := previewText(m)
	if m.players.cursor != 2 || m.selectedServer().Name != "North" ||
		!strings.Contains(preview, "Ada") ||
		!strings.Contains(preview, "Aaron") ||
		!strings.Contains(preview, "15") {
		t.Error("lost selection after a refresh from the Servers tab")
	}

	src.servers[0].Players = []quake.Player{{Name: "Zed"}}
	send(m, tickMsg{})
	if m.count() != 3 || !strings.Contains(previewText(m), "Zed") {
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
		previewText(m) != "" {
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
		last := viewLine(m, 2+m.layout().Rows)
		if !strings.Contains(last, "> Player39") ||
			!strings.Contains(previewText(m), "Ada") {
			t.Fatalf("unexpected player or roster at width %d", w)
		}
	}

	press(m, tea.KeyPgUp)
	if !strings.Contains(viewLine(m, 3), "> Player37") {
		t.Error("page up should use the upper pane height")
	}
	press(m, tea.KeyHome)
	if !strings.Contains(viewLine(m, 3), "> Ada") {
		t.Error("home should return to the first player")
	}
}
