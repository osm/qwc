package demo

import (
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/osm/qwc/internal/quake"
)

func writeLocal(t *testing.T, path string, frags byte) {
	t.Helper()
	// A name and a score.
	body := []byte{13, 0, 0x0e, ' ', 'A', 'd', 'a', 0, 14, 0, frags, 0}
	writeFrame(t, path, body)
}

func writeFrame(t *testing.T, path string, body []byte) {
	t.Helper()
	le := binary.LittleEndian
	var prefix []byte
	if filepath.Ext(path) == ".dem" {
		prefix = le.AppendUint32([]byte("-1\n"), uint32(len(body)))
		prefix = append(prefix, make([]byte, 12)...)
	} else {
		prefix = le.AppendUint32([]byte{0, 6}, uint32(len(body)))
	}
	err := os.WriteFile(path, append(prefix, body...), 0600)
	if err != nil {
		t.Fatal(err)
	}
}

func scan(t *testing.T, l Library, want int) map[string]quake.Recording {
	t.Helper()
	first, left := -1, -1
	var rows []quake.Recording
	err := l.Scan(t.Context(), func(snapshot []quake.Recording, n int) {
		if first < 0 {
			first = n
		}
		rows, left = snapshot, n
	})
	if err != nil || first != want || left != 0 {
		t.Fatalf("want %d pending, got %d -> %d, %v",
			want, first, left, err)
	}
	files := make(map[string]quake.Recording)
	for _, d := range rows {
		if d.Path != filepath.Join(l.Dir, d.Filename()) {
			t.Fatalf("invalid playback path: %q", d.Path)
		}
		files[d.Filename()] = d
	}
	return files
}

func TestLibraryRescan(t *testing.T) {
	l := Library{Dir: t.TempDir(), CacheDir: t.TempDir()}
	a := filepath.Join(l.Dir, "a.mvd")
	b := filepath.Join(l.Dir, "b.MVD")
	writeLocal(t, a, 11)
	writeLocal(t, b, 5)
	writeLocal(t, filepath.Join(l.Dir, "gallery.html"), 0)
	if runtime.GOOS != "windows" {
		if err := os.Symlink(a, a+".qwd"); err != nil {
			t.Fatal(err)
		}
	}
	files := scan(t, l, 2)
	if len(files) != 2 || files["a.mvd"].Preview().Players[0].Frags != 11 {
		t.Fatalf("missing match: %+v", files)
	}
	path, err := l.cachePath(l.Dir)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || runtime.GOOS != "windows" &&
		info.Mode().Perm()&0077 != 0 {
		t.Fatalf("expected private cache: %v, %v", info, err)
	}
	scan(t, l, 0)

	// A timestamp change is enough even if the size is the same.
	writeLocal(t, a, 31)
	stamp := time.Unix(1000000000, 0)
	if err := os.Chtimes(a, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	writeLocal(t, filepath.Join(l.Dir, "c.mvd"), 8)
	scan(t, l, 2)
	files = scan(t, l, 0)
	if len(files) != 2 || files["a.mvd"].Preview().Players[0].Frags != 31 ||
		files["c.mvd"].Preview().Players[0].Frags != 8 {
		t.Fatalf("stale matches: %+v", files)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	if len(scan(t, l, 0)) != 1 || len(loadCache(path).Files) != 1 {
		t.Fatal("removal alone did not prune the cache")
	}

	if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	scan(t, l, 1)
}

func TestLibraryResume(t *testing.T) {
	l := Library{Dir: t.TempDir(), CacheDir: t.TempDir()}
	writeLocal(t, filepath.Join(l.Dir, "a.mvd"), 1)
	scan(t, l, 1)
	writeLocal(t, filepath.Join(l.Dir, "b.mvd"), 2)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := l.Scan(ctx, func([]quake.Recording, int) { cancel() })
	if !errors.Is(err, context.Canceled) {
		t.Fatal("expected cancelled scan")
	}
	scan(t, l, 1)
	scan(t, l, 0)

	other := Library{Dir: t.TempDir(), CacheDir: l.CacheDir}
	writeLocal(t, filepath.Join(other.Dir, "a.mvd"), 4)
	scan(t, other, 1)
	scan(t, l, 0)
}

func TestUpgradeDates(t *testing.T) {
	l := Library{Dir: t.TempDir(), CacheDir: t.TempDir()}
	const dated = "20261105-2141_dm3.dem"
	const copied = "copy.dem"
	for _, name := range []string{dated, copied} {
		writeLocal(t, filepath.Join(l.Dir, name), 10)
	}
	scan(t, l, 2)
	path, err := l.cachePath(l.Dir)
	if err != nil {
		t.Fatal(err)
	}
	c := loadCache(path)
	c.Version = 1
	e := c.Files[copied]
	e.Date, e.Estimated = "2026-12-27", true
	c.Files[copied] = e
	if err := c.save(path); err != nil {
		t.Fatal(err)
	}

	got := scan(t, l, 0)
	if got[copied].Date != "" || got[dated].TimeOfDay != "2141" {
		t.Fatal("expected an undated copy and a timed match")
	}
}

func TestUpgradeDemoLabels(t *testing.T) {
	l := Library{Dir: t.TempDir(), CacheDir: t.TempDir()}
	writeLocal(t, filepath.Join(l.Dir, "a.dem"), 1)
	writeLocal(t, filepath.Join(l.Dir, "b.dem"), 2)
	scan(t, l, 2)
	path, err := l.cachePath(l.Dir)
	if err != nil {
		t.Fatal(err)
	}
	c := loadCache(path)
	c.Version = 3
	c.Files["a.dem"].Rounds[0].Players[0].Name = "\ufffd Ada"
	if err := c.save(path); err != nil {
		t.Fatal(err)
	}

	// Re-read just the damaged entry, then reuse the repaired cache.
	for _, pending := range []int{1, 0} {
		got := scan(t, l, pending)
		name := got["a.dem"].Preview().Players[0].Name
		if name != ". Ada" {
			t.Fatalf("player name = %q", name)
		}
	}
}

func TestUpgradeDemoModes(t *testing.T) {
	l := Library{Dir: t.TempDir(), CacheDir: t.TempDir()}
	const name = "4on4_red_vs_blue.mvd"
	// Serverinfo with the game directory, then a player name.
	body := []byte("\x34*gamedir\x00ctf\x00\x0d\x00Ada\x00")
	writeFrame(t, filepath.Join(l.Dir, name), body)
	writeLocal(t, filepath.Join(l.Dir, "run.dem"), 1)
	scan(t, l, 2)
	path, err := l.cachePath(l.Dir)
	if err != nil {
		t.Fatal(err)
	}
	c := loadCache(path)
	c.Version = 4
	c.Files[name].Rounds[0].Mode = "4on4"
	if err := c.save(path); err != nil {
		t.Fatal(err)
	}

	// Only the QuakeWorld recording needs to be decoded again.
	for _, pending := range []int{1, 0} {
		got := scan(t, l, pending)
		if mode := got[name].Preview().Mode; mode != "ctf" {
			t.Fatalf("mode = %q", mode)
		}
	}
}
