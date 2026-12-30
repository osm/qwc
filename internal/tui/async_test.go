package tui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/browser"
)

// keyCommand handles a key press without running the returned command.
// Tests control when the command runs and when its result arrives.
func keyCommand(m *Model, key rune) tea.Cmd {
	_, cmd := m.Update(keyPress(key))
	return cmd
}

func TestShutdownSkipsQueuedActions(t *testing.T) {
	m, src := newTestModel(t)
	link := keyCommand(m, 'v')
	load := keyCommand(m, 'r')
	calls := src.serverCalls

	m.Shutdown()
	if link() != nil || load() != nil || src.serverCalls != calls {
		t.Fatal("queued work ran after shutdown")
	}
}

func TestShutdownCancelsLink(t *testing.T) {
	m, _ := newTestModel(t)
	started := make(chan struct{})
	done := make(chan struct{})
	m.openURL = func(ctx context.Context, _ string) error {
		close(started)
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
			return errors.New("missing cancellation")
		}

		// Simulate a helper that takes time to exit.
		time.Sleep(10 * time.Millisecond)
		close(done)
		return ctx.Err()
	}

	cmd := keyCommand(m, 'v')
	go cmd()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("opening link never started")
	}

	m.Shutdown()
	select {
	case <-done:
	default:
		t.Fatal("opening link outlived session")
	}
}

func TestShutdownStopsTimers(t *testing.T) {
	m, _ := newTestModel(t)
	m.refresh = time.Hour
	tick := m.tick()
	banner := m.showBanner(statusBanner{text: "Saved"})

	done := make(chan tea.Msg, 2)
	go func() { done <- tick() }()
	go func() { done <- banner() }()

	m.Shutdown()
	for range 2 {
		select {
		case msg := <-done:
			if msg != nil {
				t.Errorf("timer sent %T after shutdown", msg)
			}
		case <-time.After(time.Second):
			t.Fatal("timer outlived session")
		}
	}
}

func TestPendingSearchBlocksStaleActions(t *testing.T) {
	m := newDownloadModel(t)
	load := keyCommand(m, tea.KeyRight)
	for _, key := range []rune{'d', 'o', 'c', tea.KeyEnter} {
		if keyCommand(m, key) != nil ||
			m.inStats() || m.transfer != nil {
			t.Fatalf("key %v used the old results", key)
		}
	}

	m.Update(load())
	if m.gameAtCursor().Mode != "1on1" || keyCommand(m, 'c') == nil {
		t.Fatal("actions should resume on the new results")
	}
}

func TestPendingPageKeepsCurrentRowsUsable(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	more := scrollToBatchEnd(t, m)

	press(m, tea.KeyEnter)
	if !m.inStats() {
		t.Fatal("appending rows should not block the current selection")
	}
	m.Update(more())
}

func TestRetryFailedSearch(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	src.err = errors.New("offline")
	m.Update(m.search("map:dm2 mode:1on1")())
	if !strings.Contains(m.status().text, "[r] retry") ||
		m.gameAtCursor().Mode != "4on4" {
		t.Fatal("missing retry or previous results")
	}

	src.err = nil
	press(m, 'r')
	if g := m.gameAtCursor(); g.Mode != "1on1" || g.Map != "dm2" {
		t.Fatalf("retried the wrong search: %+v", g.Match)
	}
}

func TestScrollPreservesFailedSearch(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	m.moveTo(m.count() - 2)
	src.err = errors.New("offline")
	m.Update(m.search("map:dm2 mode:1on1")())

	src.err = nil
	press(m, tea.KeyDown)
	if m.count() != browser.PageSize+2 {
		t.Error("failed search blocked scrolling the old results")
	}
	if !strings.Contains(m.status().text, "[r] retry") {
		t.Error("prefetch erased the failed search")
	}

	press(m, 'r')
	if g := m.gameAtCursor(); g.Mode != "1on1" || g.Map != "dm2" {
		t.Fatalf("retried the wrong search: %+v", g.Match)
	}
}

func TestRetryFailedPage(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	src.err = errors.New("offline")
	fetch := scrollToBatchEnd(t, m)
	m.Update(fetch())
	press(m, tea.KeyDown)

	src.err = nil
	press(m, 'r')
	if m.count() != browser.PageSize+2 ||
		m.demos.cursor != browser.PageSize {
		t.Fatalf(
			"expected the next page, got %d games and cursor %d",
			m.count(), m.demos.cursor,
		)
	}
}

func TestRetryEmptyServers(t *testing.T) {
	m, src := newTestModel(t)
	src.err = errors.New("offline")
	press(m, 'e')

	src.err = nil
	press(m, 'r')
	if !m.feed.data.IncludeEmpty {
		t.Fatal("failed toggle lost on retry")
	}
}

func TestResizeDuringPrefetch(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	next := scrollToBatchEnd(t, m)
	last := m.demos.cursor

	press(m, tea.KeyDown)
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 26})
	m.Update(next())
	if m.demos.cursor != last+1 {
		t.Errorf("cursor %d, want %d", m.demos.cursor, last+1)
	}
}

func TestLeaveDemosDuringPrefetch(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	fetch := scrollToBatchEnd(t, m)
	last := m.demos.cursor
	press(m, tea.KeyDown)
	if len(m.demos.pendingMoves) != 1 {
		t.Fatal("expected a move waiting for the next demo page")
	}

	press(m, '1')
	if len(m.demos.pendingMoves) != 0 {
		t.Fatal("leaving demos kept a queued move")
	}
	press(m, tea.KeyDown)
	press(m, '/')
	send(m, tea.PasteMsg{Content: "south dm4"})
	send(m, ctrl('w'))
	before := m.View().Content
	m.Update(fetch())
	if m.View().Content != before || !m.editing() {
		t.Fatal("a background demo page changed the server search")
	}

	press(m, tea.KeyEsc)
	press(m, '3')
	if m.demos.cursor != last || m.count() <= last+1 {
		t.Fatal("expected the new page without the abandoned move")
	}
}

func TestCompletedLaunchWinsOverLateCancel(t *testing.T) {
	m := newDownloadModel(t)
	completed := keyCommand(m, 'o')()
	keyCommand(m, 'x')
	m.Update(completed)
	if m.status().text != "Sent to ezQuake" {
		t.Fatalf("launch result lost: %q", m.status().text)
	}
}

func TestOutOfOrderCopy(t *testing.T) {
	m, _ := newTestModel(t)
	var writes []string
	m.copyClipboard = func(_ context.Context, s string) bool {
		writes = append(writes, s)
		return true
	}

	first := keyCommand(m, 'c')
	press(m, tea.KeyDown)
	press(m, 'c')
	m.Update(first())

	if got := m.status().text; got != "Copied - south:2" ||
		len(writes) != 1 ||
		writes[0] != "south:2" {
		t.Errorf("stale copy, writes %v, banner %q", writes, got)
	}
}

func TestLateLinkConfirmation(t *testing.T) {
	m, _ := newTestModel(t)
	m.openURL = func(context.Context, string) error { return nil }
	m.copyClipboard = func(context.Context, string) bool { return true }

	earlier := keyCommand(m, 'v')()
	press(m, 'c')
	m.Update(earlier)

	if got := m.status().text; got != "Copied - north:1" {
		t.Fatalf(
			"older launch replaced the latest confirmation: %q",
			got,
		)
	}
}

func TestLateTerminalCopy(t *testing.T) {
	m, _ := newTestModel(t)
	first := keyCommand(m, 'c')()
	press(m, tea.KeyDown)
	press(m, 'c')
	if _, cmd := m.Update(first); cmd != nil ||
		m.status().text != "Terminal copy - south:2" {
		t.Fatal("late fallback attempted to overwrite the latest copy")
	}
}

func TestEmptyRefreshWhileViewingStats(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	refresh := keyCommand(m, 'r')().(loadedMsg)
	press(m, tea.KeyEnter)
	if !m.inStats() {
		t.Fatal("expected stats while the same search refreshes")
	}

	refresh.archive.Games, refresh.archive.Next = nil, nil
	m.Update(refresh)
	if m.inStats() || !strings.Contains(m.View().Content, "No demos.") {
		t.Fatal("expected empty list after refresh")
	}
}

func TestQueuedScrollAccumulates(t *testing.T) {
	m, _ := newTestModel(t)
	press(m, '3')
	fetch := scrollToBatchEnd(t, m)
	start := m.demos.cursor

	press(m, tea.KeyDown)
	press(m, 'j')
	m.Update(fetch())
	if m.demos.cursor != start+2 {
		t.Errorf("two steps from %d reached %d", start, m.demos.cursor)
	}
}

func TestQueuedScrollAcrossBatches(t *testing.T) {
	m, src := newTestModel(t)
	src.totalGames = 2*browser.PageSize + 2
	press(m, '3')
	fetch := scrollToBatchEnd(t, m)

	for range browser.PageSize + 2 {
		press(m, tea.KeyDown)
	}
	_, next := m.Update(fetch())
	if next == nil {
		t.Fatal("expected another fetch to finish scrolling")
	}

	m.Update(next())
	if m.demos.cursor != src.totalGames-1 ||
		len(m.demos.pendingMoves) != 0 {
		t.Error("queued moves should end at the last demo")
	}
}

func TestArchiveRetryFromStats(t *testing.T) {
	m, src := newTestModel(t)
	press(m, '3')
	fetch := scrollToBatchEnd(t, m)
	m.demos.archive.Games[m.demos.cursor].DemoHash = "demo"
	press(m, tea.KeyEnter)

	src.err = errors.New("archive unavailable")
	m.Update(fetch())
	if !strings.Contains(m.status().text, "[r] retry") {
		t.Fatal("missing archive retry hint")
	}

	stats, pages := src.statsCalls, src.gameCalls
	src.err = nil
	press(m, 'r')
	if src.statsCalls != stats || src.gameCalls != pages+1 {
		t.Fatal("retry fetched the wrong data")
	}
	if m.demos.err != nil || !m.inStats() {
		t.Fatal("retry should load the archive and keep stats open")
	}
}

func TestDownloadHintDuringSearch(t *testing.T) {
	m := newDownloadModel(t)
	defer m.Shutdown()
	keyCommand(m, 'd')

	press(m, '/')
	press(m, 'x')
	if m.editor.draft != "x" || m.cancelling {
		t.Fatal("the editor should receive the cancel key as text")
	}
	if strings.Contains(m.status().text, "[x]") {
		t.Error("inactive cancel hint shown in search")
	}

	press(m, tea.KeyEsc)
	if !strings.Contains(m.status().text, "[x] cancel") {
		t.Error("cancel hint missing after leaving search")
	}
}

func TestCopyDuringDownload(t *testing.T) {
	for _, copyFirst := range []bool{false, true} {
		m := newDownloadModel(t)
		m.copyClipboard = func(context.Context, string) bool {
			return true
		}

		save := keyCommand(m, 'd')
		copyCmd := keyCommand(m, 'c')
		if copyFirst {
			m.Update(copyCmd())
			m.Update(save())
		} else {
			m.Update(save())
			m.Update(copyCmd())
		}

		if !strings.HasPrefix(m.status().text, "Copied - ") {
			t.Errorf(
				"copy first %t: %q", copyFirst,
				m.status().text,
			)
		}
	}
}
