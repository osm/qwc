// Package keys maps terminal input to actions for the focused screen.
package keys

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type Action struct {
	key     string
	aliases []string
}

// A Scope selects a set of bindings. All tabs share the same search editor.
type Scope int

type group []*Action

const (
	ServerList Scope = iota
	PlayerList
	DemoList
	Stats
	SearchEditor
)

var (
	ForceQuit      = bind("ctrl+c")
	Quit           = bind("q")
	CancelDownload = bind("x")
	Refresh        = bind("r")
	Copy           = bind("c")

	// Lists
	NextTab        = bind("tab")
	PreviousTab    = bind("shift+tab")
	ShowServers    = bind("1")
	ShowPlayers    = bind("2")
	ShowDemos      = bind("3")
	Search         = bind("/")
	ClearSearch    = bind("esc")
	PreviousMode   = bind("<", "left")
	NextMode       = bind(">", "right")
	RosterUp       = bind("shift+up")
	RosterDown     = bind("shift+down")
	RosterPageUp   = bind("shift+pgup")
	RosterPageDown = bind("shift+pgdown")

	// Servers
	ToggleEmpty = bind("e")
	Spectate    = bind("v")
	WatchQTV    = bind("t")
	WebQTV      = bind("w")

	// Demos
	Download  = bind("d")
	PlayDemo  = bind("o")
	ShowStats = bind("enter")

	// Player stats
	PreviousPlayer = bind("up", "shift+up")
	NextPlayer     = bind("down", "shift+down")
	Back           = bind("esc", "enter")

	// Search editor
	Apply  = bind("enter")
	Cancel = bind("esc")
	Erase  = bind("backspace")
	Clear  = bind("ctrl+u")

	// Navigation
	Up       = bind("up", "k")
	Down     = bind("down", "j")
	PageUp   = bind("pgup", "ctrl+u")
	PageDown = bind("pgdown", "ctrl+d")
	First    = bind("home", "g")
	Last     = bind("end")
)

var (
	list = group{
		NextTab, PreviousTab, ShowServers, ShowPlayers, ShowDemos,
		Search, ClearSearch, Copy,
		RosterUp, RosterDown, RosterPageUp, RosterPageDown,
	}
	modes  = group{PreviousMode, NextMode}
	watch  = group{Spectate, WatchQTV, WebQTV}
	scroll = group{Up, Down, PageUp, PageDown}
	jumps  = group{First, Last}
	editor = group{Apply, Cancel, Erase, Clear}
	common = group{Refresh, CancelDownload, Quit}
)

// Specific bindings win over shared ones. In stats, arrows select a player
// while j and k still scroll.
var scopes = [...][]group{
	ServerList: {
		{ToggleEmpty}, watch, list, modes, scroll, jumps, common,
	},
	PlayerList: {watch, list, scroll, jumps, common},
	DemoList: {
		{Download, PlayDemo, ShowStats}, list, modes, scroll, common,
	},
	Stats: {
		{PreviousPlayer, NextPlayer, Back}, scroll, jumps, common,
	},
	SearchEditor: {editor},
}

func bind(key string, aliases ...string) *Action {
	return &Action{key: key, aliases: aliases}
}

func (b Bindings) Lookup(scope Scope, msg tea.KeyPressMsg) *Action {
	key := keyName(msg)
	if key == ForceQuit.key {
		return ForceQuit
	}

	for _, g := range scopes[scope] {
		for _, a := range g {
			if b.matches(a, key) {
				return a
			}
		}
	}
	return nil
}

// Some terminals report the shift modifier separately from the text.
func keyName(msg tea.KeyPressMsg) string {
	key := msg.String()
	if msg.Mod.Contains(tea.ModShift) {
		letter := strings.ToUpper(strings.TrimPrefix(key, "shift+"))
		if len(letter) == 1 && letter[0] >= 'A' && letter[0] <= 'Z' {
			return letter
		}
	}
	return key
}

func (b Bindings) matches(a *Action, key string) bool {
	if override, ok := b.custom[a]; ok {
		return key == override
	}
	return key == a.key || slices.Contains(a.aliases, key)
}

// Key returns the effective binding without presentation markup.
func (b Bindings) Key(a *Action) string {
	if override, ok := b.custom[a]; ok {
		return override
	}
	return a.key
}
