package browser

import (
	"fmt"
	"slices"
	"strings"

	"github.com/osm/qwc/internal/quake"
)

type LocalSearch struct {
	Query, Mode string
	OldestFirst bool
	terms       []localTerm
}

type localTerm struct{ field, value string }

func (s LocalSearch) WithQuery(query string) (LocalSearch, error) {
	var words []string
	s.terms = nil
	for _, word := range strings.Fields(query) {
		key, value, tagged := strings.Cut(strings.ToLower(word), ":")
		if !tagged {
			key, value = "", key
		}
		if value == "" {
			return s, fmt.Errorf("missing value for %s", key)
		}
		switch key {
		case "mode":
			s.Mode = quake.NormalizeMode(value)
			continue
		case "", "map", "team", "player", "server", "year",
			"file", "format":
			s.terms = append(s.terms, localTerm{key, value})
		default:
			return s, fmt.Errorf("unknown local filter %q", key)
		}
		words = append(words, word)
	}
	s.Query = strings.Join(words, " ")
	return s, nil
}

// Keep one row per file. Prefer its best scoreboard, then try the other
// rounds so a map or player search previews the actual matching round.
func (s LocalSearch) Rows(all []quake.Recording) []quake.Recording {
	rows := make([]quake.Recording, 0, len(all))
	for _, d := range all {
		if !s.matches(d, d.Preview()) {
			if len(d.Rounds) < 2 {
				continue
			}
			match := func(r quake.Round) bool {
				return s.matches(d, r)
			}
			d.Choice = slices.IndexFunc(d.Rounds, match)
			if d.Choice < 0 {
				continue
			}
		}
		rows = append(rows, d)
	}
	s.Sort(rows)
	return rows
}

// Sort dated matches first in both directions. Preserve file order on ties.
func (s LocalSearch) Sort(rows []quake.Recording) {
	slices.SortStableFunc(rows, func(a, b quake.Recording) int {
		if a.Date == "" || b.Date == "" {
			return strings.Compare(b.Date, a.Date)
		}
		order := strings.Compare(a.Date, b.Date)
		if order == 0 {
			order = strings.Compare(a.TimeOfDay, b.TimeOfDay)
		}
		if s.OldestFirst {
			return order
		}
		return -order
	})
}

func (s LocalSearch) matches(d quake.Recording, r quake.Round) bool {
	if s.Mode != "" && s.Mode != "all" &&
		quake.NormalizeMode(r.Mode) != s.Mode {
		return false
	}
	for _, term := range s.terms {
		if !term.matches(d, r) {
			return false
		}
	}
	return true
}

func (term localTerm) matches(d quake.Recording, r quake.Round) bool {
	has := func(v string) bool {
		return strings.Contains(strings.ToLower(v), term.value)
	}
	switch term.field {
	case "map":
		return strings.EqualFold(r.Map, term.value)
	case "year":
		return strings.HasPrefix(d.Date, term.value)
	case "file":
		return has(d.Filename())
	case "server":
		return has(r.Server)
	case "format":
		format := strings.ToLower(quake.DemoFormat(d.Path))
		return format == term.value ||
			strings.TrimSuffix(format, ".gz") == term.value ||
			term.value == "gz" && strings.HasSuffix(format, ".gz")
	case "":
		if has(d.Filename()) || has(d.Date) || has(d.Status) ||
			has(r.Map) || has(r.Title) || has(r.Mode) ||
			has(r.Tag) || has(r.Server) {
			return true
		}
	}
	for _, p := range r.Players {
		if term.field != "team" && has(p.Name) ||
			term.field != "player" && has(p.Team) {
			return true
		}
	}
	return false
}
