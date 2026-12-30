package keys

import (
	"flag"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/config"
)

func TestStarterBindings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	starter, err := os.ReadFile("../../../qwc.conf")
	if err != nil {
		t.Fatal(err)
	}
	active := strings.ReplaceAll(string(starter), "# bind ", "bind ")

	cfg, err := config.Parse(
		flag.NewFlagSet("qwc", flag.ContinueOnError), nil, active,
	)
	if err != nil {
		t.Fatal(err)
	}

	bindings, err := New(cfg.Bindings)
	if err != nil {
		t.Fatal(err)
	}

	for name, action := range configurable {
		if got := bindings.custom[action]; got != action.key {
			t.Errorf(
				"starter key for %s is %q, want %q", name,
				got, action.key,
			)
		}
	}
}

func TestContextualKeys(t *testing.T) {
	for _, tc := range []struct {
		key                           rune
		servers, demos, stats, editor *Action
	}{
		{'q', Quit, Quit, Quit, nil},
		{'Q', nil, nil, nil, nil},
		{'S', nil, nil, nil, nil},
		{'t', WatchQTV, nil, nil, nil},
		{'v', Spectate, nil, nil, nil},
		{'s', nil, nil, nil, nil},
		{'p', nil, nil, nil, nil},
		{'n', nil, nil, nil, nil},
		{'o', nil, PlayDemo, nil, nil},
		{'x', CancelDownload, CancelDownload, CancelDownload, nil},

		{tea.KeyEnter, nil, ShowStats, Back, Apply},
		{tea.KeyEsc, ClearSearch, ClearSearch, Back, Cancel},

		{tea.KeyUp, Up, Up, PreviousPlayer, PreviousSearch},
		{tea.KeyDown, Down, Down, NextPlayer, NextSearch},
		{'k', Up, Up, Up, nil},
		{tea.KeyPgUp, PageUp, PageUp, PageUp, nil},
		{tea.KeyPgDown, PageDown, PageDown, PageDown, nil},
		{tea.KeyHome, First, nil, First, LineStart},
		{'g', First, nil, First, nil},
		{tea.KeyEnd, Last, nil, Last, LineEnd},
	} {
		msg := tea.KeyPressMsg{Code: tc.key}
		if tc.key >= ' ' && tc.key <= '~' {
			msg.Text = string(tc.key)
		}
		checkScreens(t, msg, tc.servers, tc.demos, tc.stats, tc.editor)
	}
}

func TestPlayerListKeys(t *testing.T) {
	b := Bindings{}
	lists := []Scope{ServerList, PlayerList, DemoList, LocalList}
	for _, scope := range lists {
		for key, want := range map[rune]*Action{
			'1': ShowServers, '2': ShowPlayers, '3': ShowDemos,
			'4': ShowLocal,
		} {
			if b.Lookup(scope, tea.KeyPressMsg{Code: key}) != want {
				t.Errorf("wrong tab for %c in %d", key, scope)
			}
		}
	}

	for _, key := range []rune{'e', 'o', 'd', '<', '>', tea.KeyEnter} {
		if b.Lookup(PlayerList, tea.KeyPressMsg{Code: key}) != nil {
			t.Errorf("unexpected player list binding for %q", key)
		}
	}
}

func TestDistinctDefaultLetters(t *testing.T) {
	var defaults Bindings
	for letter := 'a'; letter <= 'z'; letter++ {
		var used *Action
		for screen := range scopes {
			for _, key := range []rune{letter, letter - 'a' + 'A'} {
				action := defaults.Lookup(
					Scope(screen),
					tea.KeyPressMsg{
						Code: key,
						Text: string(key),
					},
				)
				if action == nil {
					continue
				}

				if used != nil && used != action {
					t.Errorf(
						"default %q overlaps %s and %s",
						letter, actionName(action),
						actionName(used),
					)
				}
				used = action
			}
		}
	}
}

func checkScreens(
	t *testing.T, msg tea.KeyPressMsg,
	servers, demos, stats, editor *Action,
) {
	t.Helper()
	for screen, want := range map[Scope]*Action{
		ServerList:   servers,
		DemoList:     demos,
		Stats:        stats,
		SearchEditor: editor,
	} {
		if got := (Bindings{}).Lookup(screen, msg); got != want {
			t.Errorf(
				"screen %d key %q: got %v, want %v", screen,
				msg.String(), got, want,
			)
		}
	}
}

func TestModifiedKeys(t *testing.T) {
	checkScreens(
		t, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModCtrl},
		nil, nil, nil, nil,
	)
	checkScreens(
		t, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift},
		PreviousTab, PreviousTab, nil, nil,
	)
	checkScreens(
		t, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}, ForceQuit,
		ForceQuit, ForceQuit, ForceQuit,
	)
	checkScreens(
		t, tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl}, PageUp,
		PageUp, PageUp, CutStart,
	)
	checkScreens(
		t, tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl}, PageDown,
		PageDown, PageDown, Delete,
	)

	checkScreens(
		t, tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModShift},
		RosterUp, RosterUp, PreviousPlayer, nil,
	)
	checkScreens(
		t, tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModShift},
		RosterDown, RosterDown, NextPlayer, nil,
	)
}

func TestSearchShortcutsOnlyWhileEditing(t *testing.T) {
	var b Bindings
	for _, scope := range []Scope{ServerList, PlayerList, DemoList, Stats} {
		for key, want := range map[rune]*Action{
			'w': nil, 'y': nil, 'a': nil, 'e': nil, 'k': nil,
			'u': PageUp, 'd': PageDown,
		} {
			msg := tea.KeyPressMsg{Code: key, Mod: tea.ModCtrl}
			if b.Lookup(scope, msg) != want {
				t.Errorf("unexpected %s in %d", msg, scope)
			}
		}
	}
}

func TestCustomShortcuts(t *testing.T) {
	b, err := New([]config.Binding{
		{Key: "s", Action: "spectate"},
		{Key: "S", Action: "show_empty"},
		{Key: "z", Action: "qtv"}, {Key: "z", Action: "play"},
		{Key: "B", Action: "webqtv"}, {Key: "y", Action: "copy"},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		screen Scope
		key    rune
		want   *Action
	}{
		{ServerList, 'S', ToggleEmpty},
		{ServerList, 's', Spectate},
		{ServerList, 'z', WatchQTV},
		{DemoList, 'z', PlayDemo},
		{DemoList, 'y', Copy},
		{ServerList, 'y', Copy},

		{DemoList, 'c', nil},
		{ServerList, 't', nil},
		{ServerList, 'v', nil},
		{SearchEditor, 'y', nil},
		{SearchEditor, 'z', nil},
		{Stats, 's', nil},
	} {
		if got := b.Lookup(
			tc.screen,
			tea.KeyPressMsg{Code: tc.key, Text: string(tc.key)},
		); got != tc.want {
			t.Errorf(
				"%d %c: got %v, want %v", tc.screen, tc.key,
				got, tc.want,
			)
		}
	}

	if b.Lookup(
		ServerList, tea.KeyPressMsg{Code: 'b', Mod: tea.ModShift},
	) != WebQTV {
		t.Fatal("shifted letter not recognized")
	}
	if b.Key(Copy) != "y" || (Bindings{}).Key(Copy) != "c" {
		t.Fatal("hints should be per browser")
	}
}

func TestInvalidKey(t *testing.T) {
	for _, key := range []string{"", "hello", "ø", " ", "ctrl+c"} {
		_, err := New([]config.Binding{
			{Key: key, Action: "copy", Line: 3},
		})
		if err == nil || !strings.Contains(err.Error(), "line 3:") {
			t.Errorf("key %q: %v", key, err)
		}
	}
}

func TestShortcutConflicts(t *testing.T) {
	for _, tc := range []struct{ key, action, want string }{
		{"q", "qtv", "quit"},
		{"j", "download", "navigation"},
		{"i", "play", "copy"},
		{"y", "copy", "duplicate"},
		{"z", "oops", "unknown"},
	} {
		_, err := New([]config.Binding{
			{Key: "i", Action: "copy", Line: 2},
			{Key: tc.key, Action: tc.action, Line: 3},
		})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf(
				"expected %q for %s, got %v", tc.want,
				tc.action, err,
			)
		}
	}
}
