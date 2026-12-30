package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/app"
	"github.com/osm/qwc/internal/quake"
)

func checkCenteredBanner(t *testing.T, m *Model, want string) {
	t.Helper()
	view := ansi.Strip(m.View().Content)
	lines := strings.Split(view, "\n")
	text := strings.TrimSpace(ansi.Strip(m.screen().Banner.Draw(m.width)))
	if len(lines) != m.height ||
		!strings.Contains(text, want) ||
		text == "" {
		t.Fatalf(
			"expected a %q banner in %d rows:\n%s", want,
			m.height, view,
		)
	}

	row := bannerRow(t, m, view, lines)
	line := lines[row]
	before, _, ok := strings.Cut(line, text)
	left := (m.width - ansi.StringWidth(text)) / 2
	if !ok ||
		ansi.StringWidth(before) != left ||
		strings.Count(view, text) != 1 {
		t.Fatalf("expected %q centered on row %d:\n%s", text, row, view)
	}

	if !m.inStats() &&
		!strings.Contains(lines[m.height-1], m.list().Shortcuts[0]) {
		t.Errorf("banner replaced list shortcuts:\n%s", view)
	}
}

func bannerRow(t *testing.T, m *Model, view string, lines []string) int {
	t.Helper()
	row := (m.height - 1) / 2
	if m.inStats() {
		// Match the centered dialog, ignoring cards behind it.
		width := m.dialogLayout().Width + 6
		left := (m.width - width) / 2
		row = len(lines)
		seenTop := false
		for i, line := range lines {
			edge := ansi.Cut(line, left, left+width)
			if strings.HasPrefix(edge, "┌─ ") {
				seenTop = true
			}
			if seenTop && strings.HasPrefix(edge, "└─") &&
				strings.HasSuffix(edge, "─┘") {
				row = i + 1
				break
			}
		}
		if row >= len(lines) {
			t.Fatalf("no space below dialog for banner:\n%s", view)
		}
		if row < len(lines)-1 {
			// The list can remain visible beside the dialog.
			if strings.TrimSpace(
				ansi.Cut(lines[row], left, left+width),
			) != "" {
				t.Fatalf(
					"missing gap below dialog:\n%s",
					view,
				)
			}
			row++
		}
	}

	return row
}

func TestDemoBanner(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	game := &m.demos.archive.Games[0]
	game.DemoHash = strings.Repeat("a", 64)
	game.Players = make([]quake.Player, 8)
	m.demoService = app.NewDemos(func(
		context.Context, quake.Game,
	) (string, error) {
		return "/tmp/demo.mvd.gz", nil
	}, launchTestDemo)

	check := func(want string) {
		t.Helper()
		checkCenteredBanner(t, m, want)
	}

	_, save := m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	check("Downloading demo")

	m.copyClipboard = func(context.Context, string) bool { return true }
	game.HubURL = "https://example.com/demo"
	press(m, 'c')
	check("Copied")
	m.Update(dismissBannerMsg{m.banner})
	check("[x] cancel")

	for _, size := range [][2]int{{80, 24}, {44, 12}, {120, 30}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		shift(m, tea.KeyDown)
		check("[x] cancel")
	}

	_, clear := m.Update(save())
	if clear == nil {
		t.Fatal("missing success timer")
	}
	check("Saved - /tmp/demo.mvd.gz")

	previous := m.banner
	_, play := m.Update(tea.KeyPressMsg{Code: 'o', Text: "o"})
	m.Update(dismissBannerMsg{previous})
	check("[x] cancel")
	m.Update(play())
	check("Sent to ezQuake")

	m.Update(dismissBannerMsg{m.banner})
	if strings.Contains(m.View().Content, "Sent to ezQuake") {
		t.Error("completed demo banner still visible")
	}
}

func TestDemoFailureBanner(t *testing.T) {
	m := newDownloadModel(t)
	m.demoService = app.NewDemos(
		saveTestDemo,
		func(string) error {
			return errors.New(
				"bad path\n" + strings.Repeat("地", 80),
			)
		},
	)

	press(m, 'o')
	checkCenteredBanner(t, m, "Launch failed")

	press(m, tea.KeyDown)
	if m.banner != nil {
		t.Error("input should dismiss an error")
	}
}

func TestLongSavePath(t *testing.T) {
	m := newDownloadModel(t)
	m.Update(tea.WindowSizeMsg{Width: 44, Height: 12})
	m.demoService = app.NewDemos(func(
		context.Context, quake.Game,
	) (string, error) {
		return "/tmp/" + strings.Repeat("long/", 20) +
			"hub-266971.mvd.gz", nil
	}, nil)

	press(m, 'd')
	checkCenteredBanner(t, m, "hub-266971.mvd.gz")
}
