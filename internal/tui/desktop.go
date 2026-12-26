package tui

import (
	"context"
	"sync"

	tea "charm.land/bubbletea/v2"
)

// Bubble Tea can discard a queued command without calling it. Only count
// work that has actually started, and skip late calls after cancellation.
type desktopCommands struct {
	active   sync.RWMutex
	closed   bool
	copyLock sync.Mutex
}

func (d *desktopCommands) command(ctx context.Context, run tea.Cmd) tea.Cmd {
	return func() tea.Msg {
		d.active.RLock()
		defer d.active.RUnlock()

		if d.closed || ctx.Err() != nil {
			return nil
		}
		return run()
	}
}

// Taking the exclusive lock waits for running helpers to exit. Commands
// still queued when close returns cannot start a new process.
func (d *desktopCommands) close() {
	d.active.Lock()
	d.closed = true
	d.active.Unlock()
}
