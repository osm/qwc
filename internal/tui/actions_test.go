package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/app"
	"github.com/osm/qwc/internal/quake"
)

func captureLink(dst *string) func(context.Context, string) error {
	return func(_ context.Context, link string) error {
		*dst = link
		return nil
	}
}

func watchModel(t *testing.T) (*Model, *quake.Server) {
	t.Helper()
	m, _ := newTestModel(t)
	s := &m.servers.rows[1]
	s.QTVURL = "qw://7@tv.example:28000/qtvplay"
	s.WebQTVURL = "https://hub.quakeworld.nu/qtv/?address=south%3A2"
	s.Players = make([]quake.Player, 40)
	press(m, tea.KeyDown)
	return m, s
}

func TestWatchActions(t *testing.T) {
	m, s := watchModel(t)
	var opened string
	m.openURL = captureLink(&opened)

	for _, action := range []struct {
		key    rune
		target string
	}{
		{'t', s.QTVURL},
		{'w', s.WebQTVURL},
		{'o', ""},
		{'Q', ""},
		{'S', ""},
	} {
		opened = ""
		press(m, action.key)
		if opened != action.target ||
			m.inStats() ||
			m.servers.cursor != 1 {
			t.Errorf(
				"%c opened %q, expected %q",
				action.key, opened, action.target,
			)
		}
	}

	press(m, 'v')
	if opened != "qw://south:2/spectate" ||
		m.inStats() ||
		m.servers.cursor != 1 {
		t.Fatalf("spectate opened %q or changed the selection", opened)
	}
	checkCenteredBanner(t, m, "Sent to ezQuake")
}

func TestFailedWatchActions(t *testing.T) {
	m, _ := watchModel(t)
	press(m, tea.KeyEnter)
	m.openURL = func(context.Context, string) error {
		return errors.New("no handler")
	}

	press(m, 'v')
	checkCenteredBanner(t, m, "Spectate failed")
	press(m, 't')
	checkCenteredBanner(t, m, "QTV launch failed")
	if !strings.Contains(m.View().Content, "QTV launch failed") {
		t.Error("missing launch failure")
	}
}

func TestSpectateSkipsSupersededRequest(t *testing.T) {
	m, _ := newTestModel(t)
	var opened []string
	m.openURL = func(_ context.Context, link string) error {
		opened = append(opened, link)
		return nil
	}

	first := keyCommand(m, 'v')
	press(m, tea.KeyDown)
	press(m, 'v')
	m.Update(first())

	if len(opened) != 1 || opened[0] != "qw://south:2/spectate" {
		t.Errorf("sent links %q", opened)
	}
}

func TestServerPlaybackSupersedesDemo(t *testing.T) {
	for _, key := range "vt" {
		m := newDownloadModel(t)
		m.servers.rows[0].QTVURL = "qw://7@tv.example:28000/qtvplay"
		var opened string
		m.openURL = captureLink(&opened)
		m.demoService = app.NewDemos(saveTestDemo, func(string) error {
			t.Error("old demo interrupted live playback")
			return nil
		})

		play := keyCommand(m, 'o')
		press(m, '1')
		press(m, key)
		msg := play().(demoFinishedMsg)
		m.Update(msg)

		if opened == "" || msg.result.Outcome != app.Saved {
			t.Errorf("%c: expected live stream and saved demo", key)
		}
	}
}

func TestWebAndCopyLeavePlaybackPending(t *testing.T) {
	m := newDownloadModel(t)
	server := &m.servers.rows[0]
	server.QTVURL = "qw://7@tv.example:28000/qtvplay"
	server.WebQTVURL = "https://example.com/qtv"
	var opened string
	m.openURL = captureLink(&opened)
	m.copyClipboard = func(context.Context, string) bool { return true }

	play := keyCommand(m, 'o')
	press(m, '1')
	press(m, 'w')
	press(m, 'c')
	msg := play().(demoFinishedMsg)
	m.Update(msg)

	if opened != server.WebQTVURL || msg.result.Outcome != app.Played {
		t.Fatal("web or clipboard command interrupted playback")
	}
}

func checkRightAlignedAction(t *testing.T, view, action string) {
	t.Helper()
	if !strings.Contains(view, action+" ─┘") {
		t.Errorf(
			"expected %q at the right edge of the dialog:\n%s",
			action, view,
		)
	}
}

func TestQTVAndQuit(t *testing.T) {
	m, _ := newTestModel(t)
	const stream = "qw://7@tv.example:28000/qtvplay"
	m.servers.rows[0].QTVURL = stream
	var opened string
	m.openURL = captureLink(&opened)

	q := tea.KeyPressMsg{Code: 'q', Text: "q"}
	expectQuit(t, m, q)
	for _, k := range []tea.KeyPressMsg{
		{Code: 'q', Mod: tea.ModShift, Text: "Q"},
		{Code: 'q', Mod: tea.ModShift, Text: "q"},
		{Code: 'q', Mod: tea.ModShift},
		{Code: 'Q', Mod: tea.ModShift},
	} {
		if m.key(k) != nil {
			t.Errorf("shifted quit key %#v should be unbound", k)
		}
	}

	press(m, 't')
	if opened != stream || m.inStats() {
		t.Errorf("t opened %q", opened)
	}
	expectQuit(t, m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})

	press(m, tea.KeyEsc)
	press(m, '/')
	for _, key := range "qtv" {
		press(m, key)
	}
	if m.editor.draft != "qtv" {
		t.Errorf("expected qtv in search, got %q", m.editor.draft)
	}
}

func expectQuit(t *testing.T, m *Model, k tea.KeyPressMsg) {
	t.Helper()
	cmd := m.key(k)
	if cmd == nil {
		t.Fatalf("no quit command for %q", k.String())
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Errorf("expected %q to quit", k.String())
	}
}

func TestUnavailableWatchActions(t *testing.T) {
	m, _ := newTestModel(t)
	var opened string
	m.openURL = captureLink(&opened)

	press(m, tea.KeyEnter)
	press(m, 'v')
	if opened != "qw://north:1/spectate" {
		t.Fatalf("spectate without QTV opened %q", opened)
	}

	opened = ""
	m.servers.rows[0].SpectateURL = ""
	press(m, 'v')
	if opened != "" ||
		!m.status().failed ||
		!strings.Contains(m.View().Content, "No valid server address") {
		t.Fatal("spectate accepted invalid address")
	}

	for _, key := range []rune{'t', 'w'} {
		press(m, key)
		if m.status().text == "" {
			t.Errorf(
				"missing feedback for unavailable action %c",
				key,
			)
		}
	}
}

func TestDemoActions(t *testing.T) {
	m := newDownloadModel(t)
	g := &m.demos.archive.Games[0]
	g.HubURL = "https://hub.quakeworld.nu/games/?gameId=1"
	var played string
	saves := 0

	save := func(_ context.Context, game quake.Game) (string, error) {
		if game.ID != g.ID || game.DemoHash == "" {
			t.Fatal("wrong game")
		}
		saves++
		return "/tmp/game.mvd.gz", nil
	}

	launch := func(path string) error { played = path; return nil }
	m.demoService = app.NewDemos(save, launch)

	press(m, 'd')
	if saves != 1 ||
		played != "" ||
		!strings.Contains(m.View().Content, "game.mvd.gz") {
		t.Fatal("save should only download")
	}

	press(m, 'o')
	if saves != 2 ||
		played != "/tmp/game.mvd.gz" ||
		m.transfer != nil ||
		m.inStats() {
		t.Fatal("local playback failed")
	}

	press(m, 'c')
	if !strings.Contains(m.status().text, g.HubURL) {
		t.Error("missing copy of Hub link")
	}
}

func TestUnavailableDemoActions(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	var opened string
	m.openURL = captureLink(&opened)

	saves := 0
	save := func(context.Context, quake.Game) (string, error) {
		saves++
		return "", nil
	}

	launch := func(string) error {
		t.Fatal("unexpected playback")
		return nil
	}
	m.demoService = app.NewDemos(save, launch)

	press(m, 'w')
	if opened != "" {
		t.Fatal("w should have no action in the demo list")
	}

	press(m, 'o')
	if !strings.Contains(m.View().Content, "No demo") || saves != 0 {
		t.Fatal("missing demo should not start a transfer")
	}

	m.demos.archive.Games[0].DemoHash = strings.Repeat("a", 64)
	press(m, tea.KeyEnter)
	press(m, 'w')
	if opened != "" || saves != 0 {
		t.Error("w should have no action in the stats dialog")
	}
}

func TestCancelDemo(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	m.demos.archive.Games[0].DemoHash = strings.Repeat("a", 64)

	save := func(ctx context.Context, _ quake.Game) (string, error) {
		if ctx.Err() == nil {
			t.Error("transfer was not cancelled")
		}
		return "/tmp/late.mvd.gz", nil
	}

	launch := func(string) error {
		t.Fatal("cancelled demo launched")
		return nil
	}
	m.demoService = app.NewDemos(save, launch)

	cmd := m.key(tea.KeyPressMsg{Code: 'o', Text: "o"})
	if cmd == nil ||
		m.key(tea.KeyPressMsg{Code: 'd', Text: "d"}) != nil ||
		m.transfer == nil {
		t.Fatal("should only allow one concurrent download")
	}

	m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	m.Update(cmd())
	if m.transfer != nil ||
		!strings.Contains(m.View().Content, "cancelled") {
		t.Error("missing cancellation feedback")
	}
}

func TestCopySelections(t *testing.T) {
	m, _ := newTestModel(t)
	var copied string
	m.copyClipboard = func(_ context.Context, text string) bool {
		copied = text
		return true
	}

	press(m, 'y')
	if copied != "" {
		t.Error("y should no longer copy")
	}

	press(m, '/')
	press(m, 'c')
	if m.editor.draft != "c" || copied != "" {
		t.Error("c should type into the search field")
	}

	press(m, tea.KeyEsc)
	press(m, 'c')
	checkCenteredBanner(t, m, "Copied - "+m.servers.rows[0].Address)
	press(m, tea.KeyEnter)
	press(m, 'c')
	checkCenteredBanner(t, m, "Copied - "+m.servers.rows[0].Address)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	checkCenteredBanner(t, m, "Copied - "+m.servers.rows[0].Address)
	if copied != m.servers.rows[0].Address ||
		!strings.Contains(m.status().text, "Copied") {
		t.Errorf("server copy = %q, notice %q", copied, m.status().text)
	}

	press(m, tea.KeyEsc)
	press(m, '3')
	const link = "https://hub.quakeworld.nu/games/?gameId=42"
	m.demos.archive.Games[0].HubURL = link
	press(m, 'c')
	if copied != link {
		t.Errorf("demo copy = %q", copied)
	}
}

func TestTerminalCopyFallback(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	const link = "https://hub.quakeworld.nu/games/?gameId=42"
	m.demos.archive.Games[0].HubURL = link
	m.copyClipboard = func(context.Context, string) bool { return false }

	_, fallback := m.Update(m.key(tea.KeyPressMsg{Code: 'c', Text: "c"})())
	checkCenteredBanner(t, m, "Terminal copy")
	if fallback == nil ||
		!strings.Contains(m.status().text, "Terminal copy") {
		t.Fatal("expected a terminal clipboard fallback")
	}

	batch, ok := fallback().(tea.BatchMsg)
	if !ok || len(batch) != 3 {
		t.Fatal("fallback should request both clipboard selections")
	}
}

func TestClientConfirmation(t *testing.T) {
	m, _ := watchModel(t)
	m.openURL = func(context.Context, string) error { return nil }

	for _, tc := range []struct {
		key  rune
		want string
	}{
		{'v', "Sent to ezQuake"},
		{'t', "Sent to ezQuake"},
		{'w', "Sent to browser"},
		{'o', "Sent to ezQuake"},
	} {
		if tc.key == 'o' {
			m = newDownloadModel(t)
		}
		press(m, tc.key)
		if got := m.status(); got.failed || got.text != tc.want {
			t.Errorf("%c: got %+v, want %q", tc.key, got, tc.want)
		}
	}
}
