package tui

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/osm/qwc/internal/app"
	"github.com/osm/qwc/internal/demo"
	"github.com/osm/qwc/internal/quake"
)

func saveTestDemo(
	context.Context, quake.Game,
) (string, error) {
	return "demo.mvd.gz", nil
}

func launchTestDemo(string) error { return nil }

func newDownloadModel(t *testing.T) *Model {
	t.Helper()
	m, _ := newTestModel(t)
	press(m, '3')
	m.demos.archive.Games[0].DemoHash = "demo"
	m.demoService = app.NewDemos(saveTestDemo, launchTestDemo)
	return m
}

func TestCopyCannotHideDownloadFailure(t *testing.T) {
	for _, copyFirst := range []bool{false, true} {
		m := newDownloadModel(t)
		m.demoService = app.NewDemos(failSave, nil)
		m.copyClipboard = func(context.Context, string) bool {
			return true
		}

		first, second := keyCommand(m, 'd'), keyCommand(m, 'c')
		if copyFirst {
			first, second = second, first
		}
		m.Update(first())
		m.Update(second())

		b := m.status()
		if !b.failed || !strings.Contains(b.text, "disk full") {
			t.Errorf("copy first %t: got %q", copyFirst, b.text)
		}

		press(m, 'c')
		if !strings.HasPrefix(m.status().text, "Copied - ") {
			t.Error("a new key should dismiss the error")
		}
	}
}

func failSave(context.Context, quake.Game) (string, error) {
	return "", errors.New("disk full")
}

func TestShutdownWaitsForPartialFileRemoval(t *testing.T) {
	for _, cancelFirst := range []bool{false, true} {
		m := newDownloadModel(t)
		started := make(chan struct{})
		store := demo.Store{
			Dir: t.TempDir(),
			Download: func(
				ctx context.Context, _ string, _ io.Writer,
			) (string, error) {
				close(started)
				<-ctx.Done()
				return "", ctx.Err()
			}}
		m.demoService = app.NewDemos(store.Save, nil)

		cmd := keyCommand(m, 'd')
		go cmd()
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatal("download did not start")
		}

		if cancelFirst {
			press(m, 'x')
		}
		m.Shutdown()
		if entries, err := os.ReadDir(store.Dir); err != nil ||
			len(entries) != 0 {
			t.Fatalf(
				"after shutdown (cancel %t): %v, %v",
				cancelFirst, entries, err,
			)
		}
	}
}

func TestShutdownSkipsQueuedPlayback(t *testing.T) {
	m := newDownloadModel(t)
	m.demoService = app.NewDemos(func(
		context.Context, quake.Game,
	) (string, error) {
		t.Fatal("save started after shutdown")
		return "", nil
	}, launchTestDemo)

	cmd := keyCommand(m, 'o')
	m.Shutdown()
	cmd()
}
