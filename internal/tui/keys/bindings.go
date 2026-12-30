// Package keys shares the same binding rules between input handling,
// shortcut hints and conflict checks so a remapped key works as shown.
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

// Scope lets a key have different meanings in separate views. In the
// search editor, for example, typing q must leave the app running.
type Scope int

type group []*Action

const (
	ServerList Scope = iota
	PlayerList
	DemoList
	LocalList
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
	ShowLocal      = bind("4")
	Search         = bind("/")
	ClearSearch    = bind("esc")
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
	PreviousMode = bind("<")
	NextMode     = bind(">")
	Download     = bind("d")
	PlayDemo     = bind("o")
	ShowStats    = bind("enter")
	SortLocal    = bind("s")

	// Player stats
	PreviousPlayer = bind("up", "shift+up")
	NextPlayer     = bind("down", "shift+down")
	Back           = bind("esc", "enter")

	// Search editor
	Apply          = bind("enter", "ctrl+j", "ctrl+m")
	Cancel         = bind("esc", "ctrl+g")
	LineStart      = bind("home", "ctrl+a")
	LineEnd        = bind("end", "ctrl+e")
	CharLeft       = bind("left", "ctrl+b")
	CharRight      = bind("right", "ctrl+f")
	WordLeft       = bind("alt+b", "ctrl+left")
	WordRight      = bind("alt+f", "ctrl+right")
	Erase          = bind("backspace", "ctrl+h")
	Delete         = bind("delete", "ctrl+d")
	CutStart       = bind("ctrl+u")
	CutEnd         = bind("ctrl+k")
	CutField       = bind("ctrl+w", "ctrl+backspace")
	CutWordLeft    = bind("alt+backspace")
	CutWordRight   = bind("alt+d", "ctrl+delete")
	Yank           = bind("ctrl+y")
	Transpose      = bind("ctrl+t")
	Undo           = bind("ctrl+_", "ctrl+/")
	PreviousSearch = bind("up", "ctrl+p")
	NextSearch     = bind("down", "ctrl+n")

	// Navigation
	Up       = bind("up", "k")
	Down     = bind("down", "j")
	Left     = bind("left")
	Right    = bind("right")
	PageUp   = bind("pgup", "ctrl+u")
	PageDown = bind("pgdown", "ctrl+d")
	First    = bind("home", "g")
	Last     = bind("end")
)

var (
	list = group{
		NextTab, PreviousTab, ShowServers, ShowPlayers, ShowDemos,
		ShowLocal, Search, ClearSearch, Copy,
	}
	roster = group{RosterUp, RosterDown, RosterPageUp, RosterPageDown}
	grid   = group{Left, Right}
	live   = group{Spectate, WatchQTV, WebQTV}
	scroll = group{Up, Down, PageUp, PageDown}
	jumps  = group{First, Last}
	editor = group{
		Apply, Cancel, LineStart, LineEnd, CharLeft, CharRight,
		WordLeft, WordRight, Erase, Delete, CutStart, CutEnd,
		CutField, CutWordLeft, CutWordRight, Yank, Transpose, Undo,
		PreviousSearch, NextSearch,
	}
	common = group{Refresh, CancelDownload, Quit}
)

// Lookup stops at the first match. In stats, player selection must come
// before scrolling so the arrows switch players while j and k scroll.
var scopes = [...][]group{
	ServerList: {
		{ToggleEmpty}, live, list, grid, roster, scroll, jumps, common,
	},
	PlayerList: {live, list, scroll, jumps, common},
	DemoList: {
		{Download, PlayDemo, ShowStats, PreviousMode, NextMode},
		list, grid, roster, scroll, common,
	},
	LocalList: {
		{PlayDemo, SortLocal, PreviousMode, NextMode},
		list, grid, roster, scroll, jumps, common,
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

func (b Bindings) Key(a *Action) string {
	if override, ok := b.custom[a]; ok {
		return override
	}
	return a.key
}
