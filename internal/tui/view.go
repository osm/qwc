package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/quake"
	"github.com/osm/qwc/internal/tui/keys"
	"github.com/osm/qwc/internal/tui/render"
)

// Cache the sheets so switching players in the stats dialog or resizing
// the terminal avoids matching the entire roster again.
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
	if m.active == localTab {
		order := "Newest first"
		if m.local.search.OldestFirst {
			order = "Oldest first"
		}
		v.SortHint = order + "  " + m.hint(keys.SortLocal, "sort")
	}
	if len(v.Games) > 0 {
		stats := m.hint(keys.ShowStats, "stats")
		v.Shortcuts = append(v.Shortcuts, stats)
	}
	v.RosterHint = m.hint(keys.RosterDown, "roster")
	v.ClearHint = m.hint(keys.ClearSearch, "clear")
	return v
}

func (m *Model) listContent() render.List {
	pane := m.pane(m.active)
	v := render.List{Cursor: pane.cursor, Top: pane.top}
	if m.active == localTab {
		l := &m.local
		v.Tab = render.LocalDemos
		v.Recordings, v.Query = l.rows, l.search.Query
		v.Mode, v.Modes = l.search.Mode, localModes
		v.Roster = l.roster.view()
		v.Remaining, v.Total = l.remaining, len(l.all)
		return v
	}
	if m.active == demosTab {
		// Until the search succeeds, the visible rows still belong
		// to the previous query and mode.
		a := m.demos.archive
		v.Tab, v.Games, v.Query = render.Demos, a.Games, a.Query
		v.Mode, v.Modes = a.Mode, demoModes
		v.Roster = m.demos.roster.view()
		return v
	}

	if m.active == playersTab {
		p := &m.players
		v.Tab, v.Players, v.Query = render.Players, p.rows, p.query
		return v
	}

	s := &m.servers
	v.Tab, v.Servers, v.Query = render.Servers, s.rows, s.query
	v.Roster = render.Roster{
		Players: s.ranked, Top: s.playerTop, Cursor: -1,
	}
	return v
}

func (r *demoRoster) view() render.Roster {
	return render.Roster{Players: r.ranked, Top: r.top, Cursor: r.cursor}
}

func (m *Model) hint(action *keys.Action, label string) string {
	return render.Shortcut(m.bindings.Key(action), label)
}

func (m *Model) shortcuts() []string {
	hint := m.hint
	if m.active == localTab {
		return []string{
			hint(keys.PlayDemo, "play"),
			hint(keys.Copy, "copy path"),
			hint(keys.Search, "search"),
			hint(keys.Refresh, "rescan"),
		}
	}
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
	if r.err != nil {
		s.Actions = m.hint(keys.Refresh, "retry")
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
		// The banner already explains why the sheet is missing.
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

func (m *Model) dialogLayout() render.DialogLayout {
	return m.statsView().Layout(m.width, m.height)
}
