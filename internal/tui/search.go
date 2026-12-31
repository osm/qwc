package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/tui/keys"
)

func (m *Model) startSearch() {
	m.editor.reset()
	m.focus = searchFocus
}

func (m *Model) editSearch(action *keys.Action, text string) tea.Cmd {
	history := m.history[m.active]
	switch action {
	case keys.Apply:
		query := strings.TrimSpace(m.editor.draft)
		cmd := m.search(query)
		if !m.editing() {
			m.history[m.active] = history.remember(query)
		}
		return cmd
	case keys.Cancel:
		m.focus = listFocus
	case keys.PreviousSearch:
		m.editor.recall(history, 1)
	case keys.NextSearch:
		m.editor.recall(history, -1)
	default:
		m.editor.edit(action, text)
	}
	return nil
}

func (m *Model) search(query string) tea.Cmd {
	if m.active == localTab {
		search, err := m.local.search.WithQuery(query)
		if err != nil {
			return m.showError(err.Error())
		}
		m.focus = listFocus
		m.local.filter(search)
		return nil
	}
	if m.active == demosTab {
		return m.searchDemos(query)
	}

	m.focus = listFocus
	if m.active == playersTab {
		m.players.search(m.feed.data, query)
	} else {
		m.servers.search(m.feed.data, query)
	}
	return nil
}

func (m *Model) searchDemos(query string) tea.Cmd {
	d := &m.demos
	search, err := d.search().WithQuery(query)
	if err != nil {
		return m.showError(err.Error())
	}

	m.focus = listFocus
	if search == d.archive.GameSearch &&
		d.pending == nil && !d.loadedAt.IsZero() {
		d.err = nil
		return nil
	}
	return m.load(request{tab: demosTab, search: search})
}

var demoModes = []string{"1on1", "2on2", "4on4"}
var localModes = slices.Concat([]string{"all"}, demoModes, []string{"ctf"})

func (m *Model) changeMode(step int) tea.Cmd {
	if m.active == localTab {
		search := m.local.search
		search.Mode = nextMode(localModes, search.Mode, step)
		m.local.filter(search)
		return nil
	}
	search := m.demos.search()
	search.Mode = nextMode(demoModes, search.Mode, step)
	return m.load(request{tab: demosTab, search: search})
}

func nextMode(modes []string, selected string, step int) string {
	i := slices.Index(modes, selected)
	if i < 0 && step < 0 {
		i = 0
	}
	return modes[(i+step+len(modes))%len(modes)]
}
