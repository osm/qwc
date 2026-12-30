package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/quake"
	"github.com/osm/qwc/internal/tui/keys"
	"github.com/osm/qwc/internal/tui/render"
)

// Prepare display values once per report. The preview and dialog share them
// across both player changes and terminal resizes.
type reportView struct {
	hasPlayers bool
	sheets     map[quake.Player]render.Sheet
}

func (m *Model) View() tea.View {
	screen := m.screen()
	v := tea.NewView(screen.Draw(m.width, m.height))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

// The renderer receives values for the active screen, never the model itself.
func (m *Model) screen() render.Screen {
	status := m.status()
	s := render.Screen{
		List:     m.list(),
		QuitHint: m.hint(keys.ForceQuit, "quit"),
		Banner: render.Banner{
			Text:   status.text,
			Failed: status.failed,
		},
	}

	if m.inStats() {
		stats := m.statsView()
		s.Stats = &stats
	}
	return s
}

func (m *Model) list() render.List {
	load := m.loadState(m.active)

	v := m.listContent()
	if m.editing() {
		left, right := m.editor.split()
		v.Search = &render.SearchInput{
			Left: left, Right: right,
			CancelHint: m.hint(keys.Cancel, "cancel"),
		}
	}
	v.ShowEmptyHint = m.count() == 0 &&
		load.pending == nil && load.err == nil

	v.Shortcuts = m.shortcuts()
	v.ClearHint = m.hint(keys.ClearSearch, "clear")
	return v
}

func (m *Model) listContent() render.List {
	pane := m.pane(m.active)
	v := render.List{Cursor: pane.cursor, Top: pane.top}
	if m.active == demosTab {
		// Until the search succeeds, the visible rows still belong
		// to the previous query and mode.
		a := m.demos.archive
		v.Tab, v.Games, v.Query = render.Demos, a.Games, a.Query
		v.Mode, v.Modes = a.Mode, demoModes
		v.Roster = m.demos.roster.view(m.demos.stats.report)
		v.HasMore = a.Next != nil
		return v
	}

	if m.active == playersTab {
		p := &m.players
		v.Tab, v.Players, v.Query = render.Players, p.rows, p.query
		return v
	}

	s := &m.servers
	v.SelectedServer = m.selectedServer()
	v.Tab, v.Servers, v.Query = render.Servers, s.rows, s.query
	v.Roster = render.Roster{
		Players: s.ranked, Top: s.playerTop, Cursor: -1,
	}
	return v
}

func (r *demoRoster) view(report *reportView) render.Roster {
	v := render.Roster{Players: r.ranked, Top: r.top, Cursor: r.cursor}
	if report != nil {
		v.Sheets = report.sheets
	}
	return v
}

func (m *Model) hint(action *keys.Action, label string) string {
	return render.Shortcut(m.bindings.Key(action), label)
}

func (m *Model) shortcuts() []string {
	hint := m.hint
	if m.active == demosTab {
		return []string{
			hint(keys.PlayDemo, "play demo"),
			hint(keys.Download, "download"),
			hint(keys.Copy, "copy"),
		}
	}

	return []string{
		hint(keys.Spectate, "spectate"),
		hint(keys.WatchQTV, "qtv"),
		hint(keys.WebQTV, "web qtv"),
		hint(keys.Copy, "copy"),
	}
}

func prepareReport(ranked []quake.Player, report *quake.DemoStats) *reportView {
	sheets := make(map[quake.Player]render.Sheet, len(ranked))
	for player, stats := range report.MatchRoster(ranked) {
		sheets[player] = render.NewSheet(stats, report)
	}
	return &reportView{hasPlayers: len(report.Players) > 0, sheets: sheets}
}

func (m *Model) statsView() render.Stats {
	g, r := m.gameAtCursor(), &m.demos.stats
	s := render.Stats{
		Player: m.demos.roster.selected(),
		Map:    g.Map, TeamGame: g.HasTeams(), Scroll: r.scroll,
	}
	s.Actions = m.hint(keys.Back, "close")
	if r.err != nil {
		s.Actions = m.hint(keys.Refresh, "retry") + "  " + s.Actions
	}

	if r.report != nil {
		if sheet, ok := r.report.sheets[s.Player]; ok {
			s.Sheet = sheet
			return s
		}
	}

	switch {
	case g.DemoHash == "":
		s.Message = "No demo for this match."
	case r.pending != nil || r.err != nil:
		// Progress and errors are shown in the banner.
	case r.report == nil || !r.report.hasPlayers:
		s.Message = "No stats for this demo."
	default:
		s.Message = "No stats for this player."
	}
	return s
}

func (m *Model) tooSmall() bool { return render.TooSmall(m.width, m.height) }

func (m *Model) layout() render.Layout {
	return m.listContent().Layout(m.width, m.height)
}

func (m *Model) serverLayout(cursor int) render.Layout {
	v := render.List{SelectedServer: &m.servers.rows[cursor]}
	return v.Layout(m.width, m.height)
}

func (m *Model) dialogLayout() render.DialogLayout {
	return m.statsView().Layout(m.width, m.height)
}
