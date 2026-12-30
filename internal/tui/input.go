package tui

import (
	"math"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/app"
	"github.com/osm/qwc/internal/tui/keys"
)

func (m *Model) keyScope() keys.Scope {
	switch {
	case m.editing():
		return keys.SearchEditor
	case m.inStats():
		return keys.Stats
	case m.active == localTab:
		return keys.LocalList
	case m.active == demosTab:
		return keys.DemoList
	case m.active == playersTab:
		return keys.PlayerList
	default:
		return keys.ServerList
	}
}

func (m *Model) key(k tea.KeyPressMsg) tea.Cmd {
	action := m.bindings.Lookup(m.keyScope(), k)
	if action == keys.ForceQuit {
		return tea.Quit
	}
	if m.tooSmall() {
		return nil
	}

	m.banner = nil
	if m.editing() {
		return m.editSearch(action, k.Text)
	}

	if run := commands[action]; run != nil {
		return run(m)
	}
	if change := changes[action]; change != nil {
		change(m)
	}
	return nil
}

// Bindings are resolved once, by screen. Only these actions return commands.
var commands = map[*keys.Action]func(*Model) tea.Cmd{
	keys.Quit:        func(*Model) tea.Cmd { return tea.Quit },
	keys.Refresh:     (*Model).refreshView,
	keys.Copy:        (*Model).copySelection,
	keys.ShowStats:   (*Model).openStats,
	keys.ClearSearch: func(m *Model) tea.Cmd { return m.search("") },
	keys.NextTab:     func(m *Model) tea.Cmd { return m.cycleTab(1) },
	keys.PreviousTab: func(m *Model) tea.Cmd { return m.cycleTab(-1) },
	keys.ShowServers: func(m *Model) tea.Cmd {
		return m.switchTab(serverTab)
	},
	keys.ShowPlayers: func(m *Model) tea.Cmd {
		return m.switchTab(playersTab)
	},
	keys.ShowDemos: func(m *Model) tea.Cmd {
		return m.switchTab(demosTab)
	},
	keys.ShowLocal: func(m *Model) tea.Cmd {
		return m.switchTab(localTab)
	},
	keys.PreviousMode: func(m *Model) tea.Cmd { return m.changeMode(-1) },
	keys.NextMode:     func(m *Model) tea.Cmd { return m.changeMode(1) },
	keys.Up:           func(m *Model) tea.Cmd { return m.arrow(0, -1) },
	keys.Down:         func(m *Model) tea.Cmd { return m.arrow(0, 1) },
	keys.Left:         func(m *Model) tea.Cmd { return m.arrow(-1, 0) },
	keys.Right:        func(m *Model) tea.Cmd { return m.arrow(1, 0) },
	keys.PageDown:     (*Model).pageDown,
	keys.ToggleEmpty:  (*Model).toggleEmpty,
	keys.WatchQTV:     (*Model).qtv,
	keys.WebQTV:       (*Model).webQTV,
	keys.Spectate:     (*Model).spectateSelection,
	keys.Download: func(m *Model) tea.Cmd {
		return m.requestDemo(app.Download)
	},
	keys.PlayDemo: func(m *Model) tea.Cmd {
		return m.requestDemo(app.Play)
	},
}

var changes = map[*keys.Action]func(*Model){
	keys.CancelDownload: (*Model).cancelDownload,
	keys.Search:         (*Model).startSearch,
	keys.SortLocal:      (*Model).toggleLocalSort,
	keys.Back:           (*Model).closeStats,
	keys.RosterUp:       func(m *Model) { m.movePlayer(-1) },
	keys.RosterDown:     func(m *Model) { m.movePlayer(1) },
	keys.RosterPageUp:   func(m *Model) { m.pageRoster(-1) },
	keys.RosterPageDown: func(m *Model) { m.pageRoster(1) },
	keys.PreviousPlayer: func(m *Model) { m.movePlayer(-1) },
	keys.NextPlayer:     func(m *Model) { m.movePlayer(1) },
	keys.PageUp:         func(m *Model) { m.moveSelection(m.pageStep(-1)) },
	keys.First:          func(m *Model) { m.moveTo(0) },
	keys.Last:           func(m *Model) { m.moveTo(math.MaxInt) },
}
