package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/tui/keys"
)

type statusBanner struct {
	text   string
	failed bool
}

type dismissBannerMsg struct{ banner *statusBanner }

const sentToEzQuake = "Sent to ezQuake"

func (m *Model) nextFeedbackID() uint64 {
	m.feedbackID++
	return m.feedbackID
}

func (m *Model) confirm(id uint64, b statusBanner) tea.Cmd {
	if id != m.feedbackID {
		return nil
	}
	return m.showBanner(b)
}

func (m *Model) showError(text string) tea.Cmd {
	m.nextFeedbackID()
	return m.showBanner(statusBanner{text: text, failed: true})
}

// Displaying a result must not invalidate another action still in flight.
func (m *Model) showBanner(b statusBanner) tea.Cmd {
	// Only user input or another error can displace an unread failure.
	if m.banner != nil && m.banner.failed && !b.failed {
		return nil
	}

	m.banner = &b
	if b.failed {
		return nil
	}

	// A timer can only dismiss its own banner.
	return m.after(4*time.Second, dismissBannerMsg{&b})
}

// A temporary confirmation can cover a pending operation. As soon as the
// confirmation clears, show the current progress or error again.
func (m *Model) status() statusBanner {
	switch {
	case m.banner != nil:
		return *m.banner
	case m.inStats() && m.demos.stats.err != nil:
		text := "Stats unavailable - " + m.demos.stats.err.Error()
		return statusBanner{text: text, failed: true}
	case m.inStats() && m.demos.stats.pending != nil:
		return statusBanner{text: "Loading player stats..."}
	case m.cancelling:
		return statusBanner{text: "Cancelling demo download..."}
	case m.transfer != nil:
		text := "Downloading demo..."
		if !m.editing() {
			text += "   " + m.hint(keys.CancelDownload, "cancel")
		}
		return statusBanner{text: text}
	default:
		return m.listStatus()
	}
}

func (m *Model) listStatus() statusBanner {
	p := m.loadState(m.active)
	switch {
	case p.err != nil:
		text := p.err.Error()
		if !m.editing() {
			text = m.hint(keys.Refresh, "retry") + " - " + text
		}
		return statusBanner{text: text, failed: true}
	case p.pending != nil && p.pending.before != nil:
		return statusBanner{text: "Loading older demos..."}
	case p.pending != nil && m.active == demosTab:
		return statusBanner{text: "Loading demos..."}
	case p.pending != nil && m.active == localTab:
		if m.local.all == nil {
			return statusBanner{text: "Scanning local demos..."}
		}
		return statusBanner{}
	case p.pending != nil && m.active == playersTab && m.count() == 0:
		return statusBanner{text: "Loading players..."}
	case p.pending != nil && m.count() == 0:
		return statusBanner{text: "Loading servers..."}
	default:
		return statusBanner{}
	}
}
