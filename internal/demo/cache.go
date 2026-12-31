package demo

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/osm/qwc/internal/demoinfo"
	"github.com/osm/qwc/internal/quake"
)

type entry struct {
	Size, Modified int64
	quake.Recording
}

// Bump the version when changes to the decoder require reindexing.
const cacheVersion = 5

type cache struct {
	Version int
	Files   map[string]entry
}

func (l Library) cachePath(dir string) (string, error) {
	root := l.CacheDir
	if root == "" {
		var err error
		root, err = os.UserCacheDir()
		if err != nil {
			return "", err
		}
	}
	hash := sha256.Sum256([]byte(dir))
	name := fmt.Sprintf("demos-%x.json", hash[:8])
	return filepath.Join(root, "qwc", name), nil
}

func loadCache(path string) cache {
	var c cache
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &c) != nil {
		return cache{}
	}
	switch c.Version {
	case 1, 2:
		upgradeDates(c.Files)
		fallthrough
	case 3:
		maps.DeleteFunc(c.Files, hasBrokenLabels)
		fallthrough
	case 4:
		// Older caches lack the QuakeWorld game directory and mode
		// needed to distinguish CTF from ordinary team games.
		maps.DeleteFunc(c.Files, func(name string, e entry) bool {
			format := quake.DemoFormat(name)
			return len(e.Rounds) > 0 &&
				strings.TrimSuffix(format, ".GZ") != "DEM"
		})
	case cacheVersion:
	default:
		return cache{}
	}
	return c
}

// Older decoders could emit invalid bytes for Quake glyphs such as
// the 0x0e dot. JSON replaced them with U+FFFD, losing the original byte.
func hasBrokenLabels(_ string, e entry) bool {
	broken := func(s string) bool {
		return strings.ContainsAny(s, "\ufffd\x7f")
	}
	for _, r := range e.Rounds {
		if broken(r.Title) || broken(r.Server) || broken(r.Map) {
			return true
		}
		for _, p := range r.Players {
			if broken(p.Name) || broken(p.Team) {
				return true
			}
		}
	}
	return false
}

// Older caches used file timestamps even for undated demos.
func upgradeDates(files map[string]entry) {
	for name, e := range files {
		if !e.Estimated {
			continue
		}
		e.Date, e.Estimated = demoinfo.FileDate(
			name, time.Unix(0, e.Modified),
		)
		files[name] = e
	}
}

func (c cache) save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".demos-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(c)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
