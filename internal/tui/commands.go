package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type tickMsg struct{}

type request struct {
	tab          tab
	includeEmpty bool
	search       browser.GameSearch
	before       *quake.GameCursor
}

type pendingRequest struct {
	request
	cancel context.CancelFunc
}

type loadFailure struct {
	request
	error
}

type loadedMsg struct {
	req     *pendingRequest
	servers browser.ServerSnapshot
	archive browser.Archive
	err     error
}

// Bubble Tea commands can still be running after the event loop stops.
func (m *Model) after(delay time.Duration, msg tea.Msg) tea.Cmd {
	ctx := m.ctx
	return func() tea.Msg {
		if !delayElapsed(ctx, delay) {
			return nil
		}
		return msg
	}
}

func delayElapsed(ctx context.Context, delay time.Duration) bool {
	if delay > 0 {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(delay):
		}
	}
	return ctx.Err() == nil
}

func (m *Model) tick() tea.Cmd {
	if m.refresh == 0 {
		return nil
	}
	return m.after(m.refresh, tickMsg{})
}

func (m *Model) refreshServers() tea.Cmd {
	next := m.tick()
	if m.active.usesServerFeed() && m.feed.pending == nil {
		return tea.Batch(next, m.reload())
	}
	return next
}

// Scrolling can load more of the previous results while a failed search
// waits for retry. Only a new list request may replace that retry target.
func (p *loadState) setLoadError(r request, err error) {
	if r.before != nil && p.err != nil && p.err.before == nil {
		return
	}

	p.err = nil
	if err != nil {
		p.err = &loadFailure{request: r, error: err}
	}
}

// Keep the retry key and its hint pointed at the same failed request.
func (m *Model) shouldRefreshStats() bool {
	if !m.inStats() {
		return false
	}
	r := &m.demos.stats
	return r.err != nil || r.pending != nil || m.demos.err == nil
}

func (m *Model) refreshView() tea.Cmd {
	if m.shouldRefreshStats() {
		return m.loadStats()
	}
	return m.reload()
}

func (m *Model) reload() tea.Cmd {
	if m.active == localTab {
		return m.scanLocal()
	}
	p := m.loadState(m.active)
	if p.err != nil {
		return m.load(p.err.request)
	}
	if p.pending != nil {
		return nil
	}

	if m.active == demosTab {
		return m.load(request{tab: demosTab, search: m.demos.search()})
	}
	return m.load(request{
		tab: serverTab, includeEmpty: m.feed.data.IncludeEmpty,
	})
}

func (m *Model) load(r request) tea.Cmd {
	p := m.loadState(r.tab)
	if p.pending != nil {
		p.pending.cancel()
	}
	if r.tab == demosTab && r.before == nil {
		m.demos.pendingMoves = nil
	}

	ctx, cancel := context.WithCancel(m.ctx)
	pending := &pendingRequest{request: r, cancel: cancel}
	p.pending = pending
	p.setLoadError(r, nil)

	src, previous := m.src, m.demos.archive
	return func() tea.Msg {
		defer cancel()
		if ctx.Err() != nil {
			return nil
		}
		return pending.fetch(ctx, src, previous)
	}
}

func (r *pendingRequest) fetch(
	ctx context.Context, src browser.Source, previous browser.Archive,
) loadedMsg {
	msg := loadedMsg{req: r}
	switch {
	case r.tab.usesServerFeed():
		msg.servers, msg.err = browser.LoadServers(
			ctx, src, r.includeEmpty,
		)
	case r.before == nil && r.search == previous.GameSearch:
		msg.archive, msg.err = previous.Refresh(ctx, src)
	default:
		msg.archive, msg.err = browser.LoadArchive(
			ctx, src, r.search, r.before,
		)
	}
	return msg
}

func (m *Model) loaded(msg loadedMsg) tea.Cmd {
	tab := msg.req.tab
	p := m.loadState(tab)
	if p.pending != msg.req {
		return nil // A newer query superseded this one.
	}

	p.pending = nil
	if msg.err != nil {
		p.setLoadError(msg.req.request, msg.err)
		return nil
	}

	p.loadedAt = time.Now()
	switch {
	case tab.usesServerFeed():
		m.updateServers(msg.servers)
	case msg.req.before != nil:
		return m.appendDemos(msg.archive)
	default:
		m.demos.replace(msg.archive)
	}

	if p == m.loadState(m.active) && m.count() > 0 {
		m.moveSelection(0)
	}
	return nil
}
