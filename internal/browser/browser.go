// Package browser implements browsing and search independently of the
// transport and terminal. Server filtering is local. Games are searched
// remotely so a query applies to all pages in the archive.
package browser

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/osm/qwc/internal/quake"
)

type Source interface {
	Servers(context.Context, bool) ([]quake.Server, error)
	Games(context.Context, quake.GameFilter, int) ([]quake.Game, error)
	DemoStats(context.Context, string) (quake.DemoStats, error)
}

// ServerSnapshot supplies both lists from a single Hub request.
type ServerSnapshot struct {
	IncludeEmpty bool
	servers      []quake.Server
}

type GameSearch struct {
	Query string
	Mode  string
}

type Archive struct {
	GameSearch
	Games []quake.Game
	Next  *quake.GameCursor
}

const PageSize = 50

func LoadServers(
	ctx context.Context, src Source, includeEmpty bool,
) (ServerSnapshot, error) {
	servers, err := src.Servers(ctx, includeEmpty)
	if err != nil {
		return ServerSnapshot{}, err
	}

	visible := make([]quake.Server, 0, len(servers))
	for _, s := range servers {
		if s.HasBots() || (!includeEmpty && len(s.Players) == 0) {
			continue
		}
		visible = append(visible, s)
	}

	// Group by the same format used for filtering, busiest servers first
	// within each group. Searches preserve this order.
	slices.SortFunc(visible, func(a, b quake.Server) int {
		return cmp.Or(
			strings.Compare(a.PlayerFormat(), b.PlayerFormat()),
			cmp.Compare(len(b.Players), len(a.Players)),
			strings.Compare(a.Name, b.Name),
			strings.Compare(a.Address, b.Address),
		)
	})

	return ServerSnapshot{IncludeEmpty: includeEmpty, servers: visible}, nil
}

func (snapshot ServerSnapshot) Rows(query, mode string) []quake.Server {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 && mode == "" {
		return slices.Clone(snapshot.servers)
	}

	var rows []quake.Server
	for _, s := range snapshot.servers {
		if mode != "" && s.PlayerFormat() != mode {
			continue
		}
		if len(terms) == 0 || matchesServer(s, terms) {
			rows = append(rows, s)
		}
	}

	return rows
}

func matchesServer(s quake.Server, terms []string) bool {
	fields := []string{
		s.Address, s.Name, s.Mode, s.PlayerMode,
		s.Map, s.Tag, s.Status, s.QTVURL,
	}
	for _, team := range s.Teams {
		fields = append(fields, team.Name)
	}
	for _, p := range s.Players {
		fields = append(fields, p.Name, p.Team)
	}
	return matchesTerms(fields, terms)
}

func matchesTerms(fields, terms []string) bool {
	text := strings.ToLower(strings.Join(fields, " "))
	for _, term := range terms {
		if !strings.Contains(text, term) {
			return false
		}
	}
	return true
}

// WithQuery validates a draft and keeps mode: in sync with the selector.
func (s GameSearch) WithQuery(query string) (GameSearch, error) {
	var terms []string
	for _, word := range strings.Fields(query) {
		key, value, tagged := strings.Cut(word, ":")
		if tagged && strings.EqualFold(key, "mode") && value != "" {
			if !strings.EqualFold(value, "all") {
				s.Mode = strings.ToLower(value)
			}
			continue
		}
		terms = append(terms, word)
	}

	s.Query = strings.Join(terms, " ")
	_, err := parseFilter(s.Query)
	return s, err
}

func LoadArchive(
	ctx context.Context, src Source, search GameSearch,
	before *quake.GameCursor,
) (Archive, error) {
	filter, err := parseFilter(search.Query)
	if err != nil {
		return Archive{}, err
	}
	filter.Mode = search.Mode
	filter.ExcludeBots = true
	filter.Before = before

	// One extra game is enough to detect the end without a count request.
	games, err := src.Games(ctx, filter, PageSize+1)
	if err != nil {
		return Archive{}, err
	}

	a := Archive{GameSearch: search, Games: games}
	if len(games) > PageSize {
		a.Games = games[:PageSize:PageSize]
		last := games[PageSize-1]
		a.Next = &quake.GameCursor{Time: last.Time, ID: last.ID}
	}

	return a, nil
}

func parseFilter(query string) (quake.GameFilter, error) {
	var f quake.GameFilter
	for _, word := range strings.Fields(query) {
		key, value, tagged := strings.Cut(word, ":")
		if !tagged {
			f.Players = append(f.Players, word)
			continue
		}
		if value == "" {
			return f, fmt.Errorf("missing value for %s", key)
		}

		switch strings.ToLower(key) {
		case "map":
			f.Map = value
		case "team":
			f.Teams = append(f.Teams, value)
		case "server":
			f.Server = value
		case "tag":
			f.Tag = value
		default:
			const valid = "map, mode, team, server, tag"
			return f, fmt.Errorf(
				"unknown filter %q (%s)", key, valid,
			)
		}
	}

	return f, nil
}
