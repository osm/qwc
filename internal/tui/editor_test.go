package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func ctrl(key rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: key, Mod: tea.ModCtrl}
}

func alt(key rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: key, Mod: tea.ModAlt}
}

func TestSearchEditing(t *testing.T) {
	query := tea.PasteMsg{Content: "Ada  map:dm4  "}
	for _, tab := range []rune{'1', '2', '3'} {
		m, _ := newTestModel(t)
		press(m, tab)
		press(m, '/')
		for _, step := range []struct {
			msg  tea.Msg
			want string
		}{
			{ctrl('w'), "█"},
			{query, "Ada  map:dm4  █"},
			{ctrl('w'), "Ada  █"},
			{ctrl('w'), "█"},
			{ctrl('y'), "Ada  map:dm4  █"},
			{ctrl('a'), "█Ada  map:dm4  "},
			{alt('f'), "Ada█  map:dm4  "},
			{ctrl('k'), "Ada█"},
			{ctrl('y'), "Ada  map:dm4  █"},
			{alt('b'), "Ada  map:█dm4  "},
			{alt('d'), "Ada  map:█  "},
			{ctrl('u'), "█  "},
			{ctrl('y'), "Ada  map:dm4█  "},
			{alt(tea.KeyBackspace), "Ada  map:█  "},
			{ctrl('b'), "Ada  map█:  "},
			{ctrl('d'), "Ada  map█  "},
			{ctrl('f'), "Ada  map █ "},
			{ctrl('h'), "Ada  map█ "},
			{ctrl('k'), "Ada  map█"},
			{ctrl('t'), "Ada  mpa█"},
			{ctrl('_'), "Ada  map█"},
			{keyPress(tea.KeyLeft), "Ada  ma█p"},
			{tea.PasteMsg{Content: "地\nø"}, "Ada  ma地ø█p"},
			{keyPress(tea.KeyRight), "Ada  ma地øp█"},
			{ctrl('a'), "█Ada  ma地øp"},
			{ctrl('e'), "Ada  ma地øp█"},
		} {
			send(m, step.msg)
			got := viewLine(m, m.height-1)
			if !strings.Contains(got, "/ "+step.want+" ") {
				t.Fatalf("tab %c: want %q in %q",
					tab, step.want, got)
			}
		}
	}
}

func TestSearchHistory(t *testing.T) {
	m, _ := newTestModel(t)
	for _, s := range []string{"dm4", "dm6"} {
		press(m, '/')
		send(m, tea.PasteMsg{Content: s})
		press(m, tea.KeyEnter)
	}
	press(m, '/')
	press(m, 'x')
	press(m, tea.KeyHome)
	send(m, ctrl('p'))
	if m.editor.draft != "dm6" {
		t.Fatal("expected most recent search")
	}
	press(m, tea.KeyUp)
	if m.editor.draft != "dm4" {
		t.Fatal("expected older search")
	}
	send(m, ctrl('n'))
	press(m, tea.KeyDown)
	press(m, 'y')
	if m.editor.draft != "yx" {
		t.Fatal("lost draft or cursor on return from history")
	}
	send(m, ctrl('g'))
	if m.editing() || m.list().Query != "dm6" {
		t.Fatal("cancel changed active search")
	}
	press(m, '2')
	press(m, '/')
	press(m, tea.KeyUp)
	if m.editor.draft != "" {
		t.Fatal("server history carried over to players")
	}
}

func TestSearchCursorInLongLine(t *testing.T) {
	m, _ := newTestModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	press(m, '/')
	send(m, tea.PasteMsg{Content: strings.Repeat("地", 140)})
	for range 64 {
		press(m, tea.KeyLeft)
	}
	send(m, tea.PasteMsg{Content: "ignored"})
	line := strings.TrimSpace(viewLine(m, m.height-1))
	if len([]rune(m.editor.draft)) != 128 ||
		!strings.HasPrefix(line, "/ ...") ||
		!strings.Contains(line, "地█地") ||
		!strings.HasSuffix(line, "[esc] cancel") ||
		ansi.StringWidth(line) != m.layout().Width {
		t.Fatalf("clipped cursor or hint on long search: %q", line)
	}
}
