package demo

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/osm/qwc/internal/quake"
)

const demoData = "demo contents"
const demoName = "20261222-1230_4on4_blue_vs_red[dm3].mvd.gz"

func gameFixture() quake.Game {
	return quake.Game{
		ID: 42,
		Time: time.Date(
			2026, 12, 22, 13, 30, 41, 0,
			time.FixedZone("CET", 3600),
		),
		DemoHash: fmt.Sprintf("%x", sha256.Sum256([]byte(demoData))),
	}
}

func compressedDemo(t *testing.T, data string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := io.WriteString(w, data); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestMissingDirectory(t *testing.T) {
	s := Store{}
	if path, err := s.Save(t.Context(), gameFixture()); err == nil ||
		path != "" {
		t.Fatalf("saved without a demo directory: %q, %v", path, err)
	}
}

func TestSaveAndReuse(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "saved")
	game := gameFixture()
	data := compressedDemo(t, demoData)
	calls := 0
	s := Store{
		Dir: dir,
		Download: func(
			ctx context.Context, hash string, w io.Writer,
		) (string, error) {
			calls++
			if hash != game.DemoHash {
				t.Fatalf("downloaded %q", hash)
			}
			_, err := w.Write(data)
			return demoName, err
		}}

	want := filepath.Join(dir, demoName)
	for range 2 {
		path, err := s.Save(t.Context(), game)
		if err != nil || path != want {
			t.Fatalf("saved %q, err=%v", path, err)
		}
		if got, err := os.ReadFile(path); err != nil ||
			!bytes.Equal(got, data) {
			t.Fatalf("gzip bytes changed: %q, err=%v", got, err)
		}
	}

	if calls != 1 {
		t.Fatalf("expected one download, got %d", calls)
	}
	if files, err := os.ReadDir(filepath.Dir(want)); err != nil ||
		len(files) != 1 {
		t.Fatalf("unexpected files %v: %v", files, err)
	}

	if runtime.GOOS != "windows" {
		if st, err := os.Stat(want); err != nil ||
			st.Mode().Perm()&0077 != 0 {
			t.Fatal("expected a private demo")
		}
	}
}

func TestSaveNameCollision(t *testing.T) {
	dir := t.TempDir()
	game := gameFixture()
	data := compressedDemo(t, demoData)
	s := Store{
		Dir: dir,
		Download: func(
			_ context.Context, _ string, w io.Writer,
		) (string, error) {
			_, err := w.Write(data)
			return demoName, err
		}}

	want := filepath.Join(dir, demoName)
	if err := os.WriteFile(want, []byte("mine"), 0600); err != nil {
		t.Fatal(err)
	}

	if got, err := s.Save(t.Context(), game); err != nil ||
		filepath.Base(got) != "hub-42.mvd.gz" {
		t.Fatalf("collision: got %q, %v", got, err)
	}
	if data, err := os.ReadFile(want); err != nil ||
		string(data) != "mine" {
		t.Fatal("overwrote a different demo")
	}
}

func TestUnsafeNames(t *testing.T) {
	data := compressedDemo(t, demoData)
	for _, name := range []string{
		"", "../demo.mvd.gz", "/tmp/demo.mvd.gz", "invalid.mvd",
		"20261222-1230_a;b.mvd.gz", "20261222-1230_a\ncmd.mvd.gz",
		"20261222-1230_../b.mvd.gz", "20261222-1230_a +cmd.mvd.gz",
		"20261222-1230_invalid.mvd", `a\b.mvd.gz`,
	} {
		s := Store{
			Dir: t.TempDir(),
			Download: func(
				_ context.Context, _ string, w io.Writer,
			) (string, error) {
				_, err := w.Write(data)
				return name, err
			}}

		if got, err := s.Save(t.Context(), gameFixture()); err != nil ||
			got != filepath.Join(s.Dir, "hub-42.mvd.gz") {
			t.Fatalf("%q: got %q, %v", name, got, err)
		}
	}
}

func TestIncompleteDemo(t *testing.T) {
	for _, failure := range []string{
		"checksum", "cancelled", "network", "truncated", "not gzip",
	} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()

			s := Store{
				Dir: t.TempDir(),
				Download: func(
					ctx context.Context, hash string,
					w io.Writer,
				) (string, error) {
					data := compressedDemo(t, demoData)
					switch failure {
					case "network":
						return "", errors.New("offline")
					case "cancelled":
						cancel()
					case "truncated":
						data = data[:len(data)-1]
					case "not gzip":
						data = []byte(demoData)
					case "checksum":
						data = compressedDemo(
							t, "wrong content",
						)
					}

					_, err := w.Write(data)
					return demoName, err
				}}

			if path, err := s.Save(
				ctx, gameFixture(),
			); err == nil ||
				path != "" {
				t.Fatalf("returned %q, err=%v", path, err)
			}

			if files, err := os.ReadDir(s.Dir); err != nil ||
				len(files) != 0 {
				t.Fatalf(
					"left temporary files %v, err=%v",
					files, err,
				)
			}
		})
	}
}

func TestReuseUnexpectedHubName(t *testing.T) {
	data := compressedDemo(t, demoData)
	calls := 0
	download := func(
		_ context.Context, _ string, dst io.Writer,
	) (string, error) {
		calls++
		_, err := dst.Write(data)
		return "game.mvd.gz", err
	}
	store := Store{Dir: t.TempDir(), Download: download}

	first, err := store.Save(t.Context(), gameFixture())
	if err != nil {
		t.Fatal(err)
	}

	next, err := store.Save(t.Context(), gameFixture())
	if err != nil || next != first || calls != 1 {
		t.Errorf(
			"got %q then %q, %d downloads, %v", first, next,
			calls, err,
		)
	}
}
