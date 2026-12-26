package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/quake"
)

// The preview, scoreboard and player dialog share the selected demo's report.
type rosterState struct {
	ranked      []quake.Player
	cursor, top int
	report      *reportView
	pending     *statsRequest
	err         error
}

type statsRequest struct {
	cancel context.CancelFunc
}

type statsMsg struct {
	req    *statsRequest
	report quake.DemoStats
	err    error
}

func (m *Model) resetRoster() {
	if m.roster.pending != nil {
		m.roster.pending.cancel()
	}
	m.roster = rosterState{}
}

func (r *rosterState) selected() quake.Player {
	return r.ranked[r.cursor]
}

func (m *Model) closeStats() {
	m.focus, m.scroll = listFocus, 0
}

// Wait for the cursor to settle before asking the Hub for efficiency.
// The selected match may move in memory when the archive grows.
func (m *Model) previewStats(previous, next *quake.Game) tea.Cmd {
	if previous != nil && next != nil && sameRoster(*previous, *next) {
		if m.roster.err != nil && !m.inStats() {
			return m.loadStats()
		}
		return nil
	}

	if m.inStats() {
		m.closeStats()
	}
	m.resetRoster()
	if next == nil {
		return nil
	}

	m.roster.ranked = next.RankedPlayers()
	return m.requestStats(250 * time.Millisecond)
}

func (m *Model) loadStats() tea.Cmd { return m.requestStats(0) }

func (m *Model) requestStats(delay time.Duration) tea.Cmd {
	game := m.gameAtCursor()
	if game.DemoHash == "" ||
		len(game.Players) == 0 ||
		m.roster.pending != nil {
		return nil
	}

	ctx, cancel := context.WithCancel(m.ctx)
	req := &statsRequest{cancel: cancel}
	m.roster.pending, m.roster.err, m.scroll = req, nil, 0

	src := m.src
	return func() tea.Msg {
		defer cancel()
		if !delayElapsed(ctx, delay) {
			return nil
		}

		report, err := src.DemoStats(ctx, game.DemoHash)
		return statsMsg{req: req, report: report, err: err}
	}
}

func (m *Model) openStats() tea.Cmd {
	if !m.canUseSelection() || len(m.roster.ranked) == 0 {
		return nil
	}

	m.demos.pendingMoves = nil
	m.focus, m.scroll = statsFocus, 0
	if m.roster.report != nil || m.roster.err != nil {
		return nil
	}
	return m.loadStats()
}

func (m *Model) statsLoaded(msg statsMsg) {
	if m.roster.pending != msg.req {
		return
	}

	r := &m.roster
	r.pending, r.err = nil, msg.err
	if msg.err == nil {
		// Keep the previous view if refreshing the report failed.
		r.report = prepareReport(r.ranked, &msg.report)
	}

	if m.inStats() {
		m.moveSelection(0)
	}
}
