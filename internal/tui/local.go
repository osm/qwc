package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/quake"
)

type LocalScan func(context.Context, func([]quake.Recording, int)) error

type localList struct {
	pane
	loadState
	scan      LocalScan
	worker    sync.WaitGroup
	all, rows []quake.Recording
	remaining int
	rescan    bool
	search    browser.LocalSearch
	roster    demoRoster
}

type localMsg struct {
	rows []quake.Recording
	left int
	err  error
	next tea.Cmd // nil on completion
}

// Keep the scan independent of tab switches. Only the update loop applies
// snapshots, always with the current search and selection.
func (m *Model) scanLocal() tea.Cmd {
	l := &m.local
	if l.pending != nil {
		// A file may have arrived after the directory was listed.
		l.rescan = true
		return nil
	}
	req := request{tab: localTab}
	if l.scan == nil {
		err := errors.New("set local_demo_dir in qwc.conf")
		l.setLoadError(req, err)
		return nil
	}
	l.pending = &pendingRequest{request: req}
	l.err = nil
	ctx, scan := m.ctx, l.scan
	updates := make(chan localMsg, 1)
	wait := func() tea.Msg {
		select {
		case msg := <-updates:
			return msg
		case <-ctx.Done():
			return nil
		}
	}
	send := func(msg localMsg) {
		select {
		case updates <- msg:
		case <-ctx.Done():
		}
	}
	l.worker.Go(func() {
		err := scan(ctx, func(rows []quake.Recording, left int) {
			send(localMsg{rows: rows, left: left, next: wait})
		})
		send(localMsg{err: err})
	})
	return wait
}

func (m *Model) localLoaded(msg localMsg) tea.Cmd {
	l := &m.local
	if msg.next != nil {
		l.all, l.remaining = msg.rows, msg.left
		l.refreshRows()
		if m.active == localTab {
			m.reflow()
		}
		return msg.next
	}

	rescanned := !l.loadedAt.IsZero()
	l.pending = nil
	l.setLoadError(request{tab: localTab}, msg.err)
	if msg.err == nil {
		l.loadedAt = time.Now()
	}
	if l.rescan {
		l.rescan = false
		return m.scanLocal()
	}
	if rescanned && msg.err == nil && m.active == localTab &&
		m.banner == nil && !m.editing() {
		text := fmt.Sprintf("Rescanned %d local demos", len(l.all))
		return m.showBanner(statusBanner{text: text})
	}
	return nil
}

func (l *localList) selected() *quake.Recording {
	return &l.rows[l.cursor]
}

func (l *localList) filter(search browser.LocalSearch) {
	l.search = search
	l.rows = search.Rows(l.all)
	l.selectFirst()
}

// A scan can change the order as it discovers dates. Keep the selected
// file and its roster position while the recording is still visible.
func (l *localList) refreshRows() {
	old := l.rows
	l.rows = l.search.Rows(l.all)
	cursor := -1
	if len(old) > 0 {
		path := old[l.cursor].Path
		cursor = slices.IndexFunc(l.rows, func(d quake.Recording) bool {
			return d.Path == path
		})
	}
	if cursor < 0 {
		l.selectFirst()
		return
	}
	l.top = max(0, l.top+cursor-l.cursor)
	l.cursor = cursor
	players := l.selected().Preview().RankedPlayers()
	if !slices.Equal(l.roster.ranked, players) {
		l.roster = demoRoster{ranked: players}
	}
}

func (m *Model) toggleLocalSort() {
	l := &m.local
	l.search.OldestFirst = !l.search.OldestFirst
	l.search.Sort(l.rows)
	l.selectFirst()
}

func (l *localList) selectFirst() {
	l.pane = pane{cursor: -1}
	l.moveTo(0)
}

func (l *localList) moveTo(cursor int) {
	if l.cursor == cursor {
		return
	}
	l.cursor = cursor
	l.roster = demoRoster{}
	if len(l.rows) > 0 {
		l.roster.ranked = l.selected().Preview().RankedPlayers()
	}
}
