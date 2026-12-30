// Package tui drives the interactive browser. Only the Bubble Tea update
// loop mutates state. Commands capture their own inputs and return messages.
package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/app"
	"github.com/osm/qwc/internal/browser"
	"github.com/osm/qwc/internal/tui/keys"
)

type tab int

type pane struct {
	cursor, top int
}

type loadState struct {
	loadedAt time.Time
	err      *loadFailure
	pending  *pendingRequest
}

type Options struct {
	Bindings   keys.Bindings
	Refresh    time.Duration
	StartDemos bool
	StartLocal bool
	ScanLocal  LocalScan
	OpenURL    func(context.Context, string) error
	CopyText   func(context.Context, string) bool
	Demos      app.Demos
	Home       string
}

type Model struct {
	ctx           context.Context
	cancel        context.CancelFunc
	src           browser.Source
	refresh       time.Duration
	openURL       func(context.Context, string) error
	copyClipboard func(context.Context, string) bool
	demoService   app.Demos
	playback      app.Playback
	home          string
	desktop       desktopCommands
	cancelCopy    context.CancelFunc
	feedbackID    uint64
	transfer      *app.Transfer
	cancelling    bool
	banner        *statusBanner
	width, height int

	bindings keys.Bindings
	active   tab
	focus    focus
	feed     serverFeed
	servers  serverList
	players  playerList
	demos    demoList
	local    localList

	editor  searchEditor
	history [tabCount]searchHistory
}

const (
	serverTab tab = iota
	playersTab
	demosTab
	localTab
	tabCount
)

func (t tab) usesServerFeed() bool {
	return t == serverTab || t == playersTab
}

func (m *Model) pane(t tab) *pane {
	switch t {
	case playersTab:
		return &m.players.pane
	case demosTab:
		return &m.demos.pane
	case localTab:
		return &m.local.pane
	default:
		return &m.servers.pane
	}
}

// Servers and Players share requests, errors and retries.
func (m *Model) loadState(t tab) *loadState {
	if t.usesServerFeed() {
		return &m.feed.loadState
	}
	if t == localTab {
		return &m.local.loadState
	}
	return &m.demos.loadState
}

func New(parent context.Context, src browser.Source, opts Options) *Model {
	ctx, cancel := context.WithCancel(parent)
	m := &Model{
		bindings:      opts.Bindings,
		ctx:           ctx,
		cancel:        cancel,
		src:           src,
		refresh:       opts.Refresh,
		openURL:       opts.OpenURL,
		copyClipboard: opts.CopyText,
		demoService:   opts.Demos,
		home:          opts.Home,
	}

	m.demos.archive.Mode = "4on4"
	m.local.scan = opts.ScanLocal
	m.local.search.Mode = "all"
	if opts.StartLocal {
		m.active = localTab
	} else if opts.StartDemos {
		m.active = demosTab
	}
	return m
}

// Shutdown cancels session work after the event loop stops. Wait for any
// partial download to be removed before the process exits.
func (m *Model) Shutdown() {
	m.cancel()
	m.local.worker.Wait()
	m.desktop.close()
	if m.transfer != nil {
		m.transfer.CancelAndWait()
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.reload(), m.tick())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	previous := m.activeDemo()
	cmd := m.handleMessage(msg)
	if next := m.activeDemo(); next != previous {
		cmd = tea.Batch(cmd, m.demoChanged(previous, next))
	}
	return m, cmd
}

func (m *Model) handleMessage(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.reflow()
	case tea.KeyPressMsg:
		return m.key(msg)
	case tea.MouseWheelMsg:
		return m.wheel(msg)
	case tea.PasteMsg:
		if m.editing() && !m.tooSmall() {
			m.banner = nil
			return m.editSearch(nil, msg.Content)
		}
	default:
		return m.handleResult(msg)
	}
	return nil
}

func (m *Model) handleResult(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tickMsg:
		return m.refreshServers()
	case loadedMsg:
		return m.loaded(msg)
	case localMsg:
		return m.localLoaded(msg)
	case statsMsg:
		m.statsLoaded(msg)
	case linkResult:
		return m.confirm(msg.id, msg.banner)
	case copyResult:
		return m.copyFinished(msg)
	case demoFinishedMsg:
		return m.downloadFinished(msg)
	case dismissBannerMsg:
		if m.banner == msg.banner {
			m.banner = nil
		}
	}
	return nil
}

func (m *Model) count() int {
	switch m.active {
	case playersTab:
		return len(m.players.rows)
	case demosTab:
		return len(m.demos.archive.Games)
	case localTab:
		return len(m.local.rows)
	default:
		return len(m.servers.rows)
	}
}
