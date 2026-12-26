package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
)

type copyResult struct {
	ctx    context.Context
	id     uint64
	text   string
	copied bool
}

func (m *Model) copyText(text string) tea.Cmd {
	if m.cancelCopy != nil {
		m.cancelCopy()
	}

	ctx, cancel := context.WithCancel(m.ctx)
	m.cancelCopy = cancel
	write, lock := m.copyClipboard, &m.desktop.copyLock
	result := copyResult{ctx: ctx, id: m.nextFeedbackID(), text: text}

	return m.desktop.command(ctx, func() tea.Msg {
		// Wait for any cancelled copy process to exit before
		// writing to either selection.
		lock.Lock()
		defer lock.Unlock()
		if ctx.Err() != nil {
			return nil
		}

		result.copied = write != nil && write(ctx, text)
		return result
	})
}

func (m *Model) copyFinished(msg copyResult) tea.Cmd {
	if msg.ctx.Err() != nil {
		return nil
	}
	if msg.copied {
		return m.confirm(
			msg.id, statusBanner{text: "Copied - " + msg.text},
		)
	}

	// The terminal fallback can also be queued behind a newer key press.
	guard := func(cmd tea.Cmd) tea.Cmd {
		return func() tea.Msg {
			if msg.ctx.Err() != nil {
				return nil
			}
			return cmd()
		}
	}

	banner := statusBanner{text: "Terminal copy - " + msg.text}
	return tea.Batch(
		guard(tea.SetClipboard(msg.text)),
		guard(tea.SetPrimaryClipboard(msg.text)),
		m.confirm(msg.id, banner),
	)
}
