package demo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/osm/qwc/internal/demoinfo"
	"github.com/osm/qwc/internal/quake"
)

type Library struct {
	Dir      string
	CacheDir string // Defaults to os.UserCacheDir.
}

func isDemoName(name string) bool {
	if quake.DemoFormat(name) == "" {
		return false
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// Scan sends cached rows immediately, then replaces pending rows as
// workers finish. Only the directory listing supplies playback paths.
func (l Library) Scan(
	ctx context.Context, publish func([]quake.Recording, int),
) error {
	if l.Dir == "" {
		return errors.New("set local_demo_dir in qwc.conf")
	}
	dir, err := filepath.Abs(l.Dir)
	if err != nil {
		return err
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	path, err := l.cachePath(dir)
	if err != nil {
		return err
	}
	old := loadCache(path)
	next := cache{cacheVersion, make(map[string]entry)}
	rows, pending, err := inventory(ctx, dir, files, old.Files, next.Files)
	if err != nil {
		return err
	}
	if len(pending) == 0 && old.Version == cacheVersion &&
		len(next.Files) == len(old.Files) {
		publish(rows, 0)
		return ctx.Err()
	}
	publish(slices.Clone(rows), len(pending))

	// Start with the newest dates, the default sort order.
	slices.SortStableFunc(pending, func(a, b job) int {
		return strings.Compare(b.Date, a.Date)
	})

	last := time.Now()
	saved := last
	left := len(pending)
	for j := range extract(ctx, pending) {
		next.Files[j.Filename()] = j.entry
		rows[j.index] = j.Recording
		left--
		if left == 0 || time.Since(last) >= 500*time.Millisecond {
			publish(slices.Clone(rows), left)
			last = time.Now()
		}
		if time.Since(saved) >= 5*time.Second {
			// Retry a failed checkpoint at the final save.
			_ = next.save(path)
			saved = time.Now()
		}
	}
	if err := next.save(path); err != nil {
		return fmt.Errorf("save demo cache: %w", err)
	}
	return ctx.Err()
}

type job struct {
	index int
	entry
}

func inventory(
	ctx context.Context, dir string, files []os.DirEntry,
	old, current map[string]entry,
) ([]quake.Recording, []job, error) {
	rows := make([]quake.Recording, 0, len(files))
	var pending []job
	for _, file := range files {
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		name := file.Name()
		if !file.Type().IsRegular() || !isDemoName(name) {
			continue
		}
		info, err := file.Info()
		if errors.Is(err, os.ErrNotExist) {
			continue // Removed since ReadDir.
		}
		if err != nil {
			return nil, nil, err
		}
		e, ok := old[name]
		mod := info.ModTime().UnixNano()
		changed := !ok || e.Size != info.Size() || e.Modified != mod
		if changed {
			e = entry{Size: info.Size(), Modified: mod}
			e.Date, e.Estimated = demoinfo.FileDate(
				name, info.ModTime(),
			)
			e.Status = "Indexing"
		}
		e.Path = filepath.Join(dir, name)
		e.TimeOfDay = demoinfo.FileTime(name)
		if changed {
			pending = append(pending, job{len(rows), e})
		} else {
			current[name] = e
		}
		rows = append(rows, e.Recording)
	}
	return rows, pending, nil
}

// Workers only receive copies. The scan owns the row list and the cache.
func extract(ctx context.Context, pending []job) <-chan job {
	jobs := make(chan job, len(pending))
	for _, j := range pending {
		jobs <- j
	}
	close(jobs)
	results := make(chan job)
	var workers sync.WaitGroup
	for range min(len(pending), runtime.GOMAXPROCS(0), 4) {
		workers.Go(func() {
			for j := range jobs {
				if ctx.Err() != nil {
					return
				}
				readDemo(ctx, &j.Recording)
				if ctx.Err() == nil {
					results <- j
				}
			}
		})
	}
	go func() {
		workers.Wait()
		close(results)
	}()
	return results
}

func readDemo(ctx context.Context, d *quake.Recording) {
	d.Status = "Unreadable"
	f, err := os.Open(d.Path)
	if err != nil {
		return
	}
	defer f.Close()
	result, err := demoinfo.Extract(ctx, cancelReader{ctx, f}, d.Filename())
	if err != nil {
		return
	}
	result.Path, result.TimeOfDay = d.Path, d.TimeOfDay
	if result.Date == "" {
		result.Date, result.Estimated = d.Date, d.Estimated
	}
	*d = result
}
