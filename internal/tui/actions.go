package tui

import tea "charm.land/bubbletea/v2"

type linkResult struct {
	id     uint64
	banner statusBanner
}

func (m *Model) spectateSelection() tea.Cmd {
	server := m.selectedServer()
	if server == nil {
		return nil
	}

	if server.SpectateURL == "" {
		return m.showError("No valid server address")
	}
	return m.openNative(server.SpectateURL, "Spectate failed")
}

func (m *Model) watchSelection(native bool) tea.Cmd {
	server := m.selectedServer()
	if server == nil {
		return nil
	}

	if server.QTVURL == "" {
		return m.showError("No QTV stream on this server")
	}
	if native {
		return m.openNative(server.QTVURL, "QTV launch failed")
	}

	if server.WebQTVURL == "" {
		return m.showError("No Web QTV link")
	}
	ctx, open, link := m.ctx, m.openURL, server.WebQTVURL
	browse := func() error { return open(ctx, link) }
	return m.openLink(browse, "Sent to browser", "Could not open browser")
}

func (m *Model) openNative(link, failure string) tea.Cmd {
	send := m.playback.PrepareLink(m.ctx, link, m.openURL)
	return m.openLink(send, sentToEzQuake, failure)
}

func (m *Model) openLink(open func() error, success, failure string) tea.Cmd {
	id := m.nextFeedbackID()
	return m.desktop.command(m.ctx, func() tea.Msg {
		if err := open(); err != nil {
			text := failure + " - " + err.Error()
			banner := statusBanner{text: text, failed: true}
			return linkResult{id, banner}
		}
		return linkResult{id, statusBanner{text: success}}
	})
}

// A replacement query can change which match a row represents. Background
// refreshes and older pages keep the visible selection usable.
func (m *Model) canUseSelection() bool {
	if m.active != demosTab {
		return m.count() > 0
	}

	d := &m.demos
	return len(d.archive.Games) > 0 &&
		(d.pending == nil ||
			d.pending.search == d.archive.GameSearch)
}

func (m *Model) copySelection() tea.Cmd {
	if m.active == localTab && m.count() > 0 {
		return m.copyText(m.local.selected().Path)
	}
	if server := m.selectedServer(); server != nil {
		return m.copyText(server.Address)
	}
	if m.active == demosTab && m.canUseSelection() {
		return m.copyText(m.gameAtCursor().HubURL)
	}
	return nil
}

func (m *Model) qtv() tea.Cmd    { return m.watchSelection(true) }
func (m *Model) webQTV() tea.Cmd { return m.watchSelection(false) }
