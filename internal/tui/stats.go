package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/quake"
)

type statsState struct {
	scroll  int
	report  *reportView
	pending *statsRequest
	err     error
}

type statsRequest struct {
	cancel context.CancelFunc
}

type statsMsg struct {
	req    *statsRequest
	report quake.DemoStats
	err    error
}

func (s *statsState) reset() {
	if s.pending != nil {
		s.pending.cancel()
	}
	*s = statsState{}
}

func (m *Model) closeStats() {
	m.focus, m.demos.stats.scroll = listFocus, 0
}

func (m *Model) loadStats() tea.Cmd { return m.requestStats(0) }

func (m *Model) requestStats(delay time.Duration) tea.Cmd {
	s := &m.demos.stats
	game := m.gameAtCursor()
	if game.DemoHash == "" ||
		len(game.Players) == 0 ||
		s.pending != nil {
		return nil
	}

	ctx, cancel := context.WithCancel(m.ctx)
	req := &statsRequest{cancel: cancel}
	s.pending, s.err, s.scroll = req, nil, 0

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
	if !m.canUseSelection() || len(m.demos.roster.ranked) == 0 {
		return nil
	}

	m.demos.pendingMoves = nil
	s := &m.demos.stats
	m.focus, s.scroll = statsFocus, 0
	if s.report != nil || s.err != nil {
		return nil
	}
	return m.loadStats()
}

func (m *Model) statsLoaded(msg statsMsg) {
	s := &m.demos.stats
	if s.pending != msg.req {
		return
	}

	s.pending, s.err = nil, msg.err
	if msg.err == nil {
		// Keep the previous view if refreshing the report failed.
		s.report = prepareReport(m.demos.roster.ranked, &msg.report)
	}

	if m.inStats() {
		m.moveSelection(0)
	}
}
