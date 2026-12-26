package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/config"
)

type stalledHub struct{ keys io.Writer }

// A subprocess catches cleanup that would otherwise run after main returns.
func TestQuitDuringDownload(t *testing.T) {
	if dir := os.Getenv("QWC_TEST_DOWNLOAD_DIR"); dir != "" {
		runStalledDownload(t, dir)
		checkDownloadDir(t, dir)
		return
	}

	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		ctx, os.Args[0], "-test.run=^TestQuitDuringDownload$",
	)
	cmd.Env = append(os.Environ(), "QWC_TEST_DOWNLOAD_DIR="+dir)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("quit during download: %v\n%s", err, out)
	}

	checkDownloadDir(t, dir)
}

func checkDownloadDir(t *testing.T, dir string) {
	t.Helper()
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf(
			"download directory after shutdown: %v, %v", files,
			err,
		)
	}
}

func runStalledDownload(t *testing.T, dir string) {
	t.Helper()
	input, keys, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	defer keys.Close()

	http.DefaultTransport = stalledHub{keys}
	cfg := config.Config{StartDemos: true, DemoDir: dir}
	if err := run(
		cfg, tea.WithInput(input), tea.WithOutput(io.Discard),
		tea.WithWindowSize(80, 24), tea.WithoutRenderer(),
	); err != nil {
		t.Fatal(err)
	}
}

func (h stalledHub) RoundTrip(req *http.Request) (*http.Response, error) {
	var body string
	switch {
	case strings.HasSuffix(req.URL.Path, "/v1_games"):
		body = `[{"id":42,"mode":"4on4","players":[{"name":"Ada"}],
			"demo_sha256":"` +
			strings.Repeat("a", 64) +
			`"}]`
	case strings.HasSuffix(req.URL.Path, ".ktxstats.json"):
		// A preview means the game is ready for download.
		if _, err := io.WriteString(h.keys, "d"); err != nil {
			return nil, err
		}
		body = "{}"
	case strings.HasSuffix(req.URL.Path, ".mvd.gz"):
		// The store has already created its temporary file.
		if _, err := io.WriteString(h.keys, "q"); err != nil {
			return nil, err
		}
		<-req.Context().Done()
		// Simulate a transport that closes slowly.
		time.Sleep(50 * time.Millisecond)
		return nil, req.Context().Err()
	default:
		return nil, io.ErrUnexpectedEOF
	}

	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}
