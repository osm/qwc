package quake

import (
	"path/filepath"
	"strings"
)

// A recording can span several maps. Choice selects the main scoreboard
// or a different round that matched the current search.
type Recording struct {
	Path         string `json:"-"`
	TimeOfDay    string `json:"-"` // HHMM or HHMMSS from the filename
	Date, Status string
	Estimated    bool
	Rounds       []Round
	Choice       int
}

type Round struct {
	Match
	Title, Server string
	Solo          *SoloStats
}

type SoloStats struct {
	Secrets, TotalSecrets   int
	Monsters, TotalMonsters int
}

func (r Recording) Preview() Round {
	if r.Choice < 0 || r.Choice >= len(r.Rounds) {
		return Round{}
	}
	return r.Rounds[r.Choice]
}

func (r Recording) Filename() string { return filepath.Base(r.Path) }

// DemoFormat returns the recording format including any gzip suffix,
// or an empty string for unsupported files.
func DemoFormat(path string) string {
	ext := filepath.Ext(path)
	suffix := ""
	if strings.EqualFold(ext, ".gz") {
		suffix = ".GZ"
		ext = filepath.Ext(strings.TrimSuffix(path, ext))
	}
	ext = strings.ToUpper(ext)
	switch ext {
	case ".MVD", ".QWD", ".QWZ", ".DEM":
		return ext[1:] + suffix
	}
	return ""
}
