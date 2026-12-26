package tui

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/tui/keys"
)

func (m *Model) editSearch(action *keys.Action, text string) tea.Cmd {
	switch action {
	case keys.Apply:
		return m.search(strings.TrimSpace(m.draft))
	case keys.Cancel:
		m.focus = listFocus
	case keys.Erase:
		r := []rune(m.draft)
		if len(r) > 0 {
			m.draft = string(r[:len(r)-1])
		}
	case keys.Clear:
		m.draft = ""
	default:
		m.typeText(text)
	}
	return nil
}

func (m *Model) typeText(s string) {
	m.banner = nil
	runes := []rune(m.draft)
	for _, r := range s {
		if len(runes) >= 128 {
			break
		}
		if unicode.IsPrint(r) {
			runes = append(runes, r)
		}
	}
	m.draft = string(runes)
}

func (m *Model) search(query string) tea.Cmd {
	if m.active == demosTab {
		return m.searchDemos(query)
	}

	m.focus = listFocus
	if m.active == playersTab {
		m.players.search(m.servers.data, query)
	} else {
		m.servers.search(query)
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
