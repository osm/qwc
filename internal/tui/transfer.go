package tui

import (
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/app"
)

type demoFinishedMsg struct {
	id       uint64
	transfer *app.Transfer
	result   app.DemoResult
}

func (m *Model) requestDemo(action app.DemoAction) tea.Cmd {
	if m.active == localTab && action == app.Play && m.count() > 0 {
		play := m.playback.PrepareLocal(
			m.ctx, m.demoService, m.local.selected().Path,
		)
		return m.openLink(play, sentToEzQuake, "Launch failed")
	}
	if m.transfer != nil || !m.canUseSelection() {
		return nil
	}

	transfer, err := m.playback.PrepareDemo(
		m.ctx, m.demoService, m.gameAtCursor(), action,
	)
	if err != nil {
		message := "Local demo playback unavailable"
		if err == app.ErrNoDemo {
			message = "No demo file for this game"
		}
		return m.showError(message)
	}

	m.transfer = transfer
	id := m.nextFeedbackID()
	return func() tea.Msg {
		return demoFinishedMsg{id, transfer, transfer.Run()}
	}
}

func (m *Model) cancelDownload() {
	if m.transfer != nil {
		m.cancelling = true
		m.transfer.Cancel()
	}
}

func (m *Model) downloadFinished(msg demoFinishedMsg) tea.Cmd {
	if m.transfer != msg.transfer {
		return nil
	}
	m.transfer, m.cancelling = nil, false

	// Keep a newer confirmation visible. An older download completion
	// must also leave any in-flight clipboard or link action valid.
	banner := demoBanner(msg.result, m.home)
	if m.banner != nil && msg.id != m.feedbackID && !banner.failed {
		return nil
	}
	return m.showBanner(banner)
}

func demoBanner(result app.DemoResult, home string) statusBanner {
	switch result.Outcome {
	case app.Saved:
		return statusBanner{
			text: "Saved - " + displayPath(result.Path, home),
		}
	case app.Played:
		return statusBanner{text: sentToEzQuake}
	case app.SaveFailed:
		return statusBanner{
			text:   "Download failed - " + result.Err.Error(),
			failed: true,
		}
	case app.LaunchFailed:
		return statusBanner{
			text:   "Launch failed - " + result.Err.Error(),
			failed: true,
		}
	default:
		return statusBanner{text: "Demo download cancelled"}
	}
}

func displayPath(path, home string) string {
	if home != "" &&
		strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}
