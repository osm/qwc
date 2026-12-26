package browser

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/osm/qwc/internal/quake"
)

type stubSource struct {
	rows   []quake.Server
	games  []quake.Game
	filter quake.GameFilter
	limit  int
}

func (s *stubSource) DemoStats(
	context.Context, string,
) (quake.DemoStats, error) {
	panic("browsing should not fetch player stats")
}

func (s *stubSource) Servers(context.Context, bool) ([]quake.Server, error) {
	return s.rows, nil
}

func (s *stubSource) Games(
	_ context.Context, f quake.GameFilter, limit int,
) ([]quake.Game, error) {
	s.filter, s.limit = f, limit
	return s.games, nil
}

func TestServerPriorityAndSearch(t *testing.T) {
	bot := quake.Player{Name: "Robot", Bot: true}
	src := &stubSource{rows: []quake.Server{
		{Name: "Empty"},
		{
			Name: "Bots",
			Match: quake.Match{
				Players: []quake.Player{bot, bot, bot},
			},
		},
		{
			Name: "Mixed",
			Match: quake.Match{
				Players: []quake.Player{{Name: "Ada"}, bot},
			},
		},
		{
			Name:    "Arena",
			Address: "example:27500",
			Match: quake.Match{
				Map: "dm4",
				Players: []quake.Player{
					{Name: "Ada", Team: "Red"},
					{Name: "Opponent"},
				},
			},
		},
	}}

	snapshot, err := LoadServers(t.Context(), src, true)
	if err != nil {
		t.Fatal(err)
	}

	rows := snapshot.Rows("", "")
	if len(rows) != 2 ||
		rows[0].Name != "Arena" ||
		rows[1].Name != "Empty" {
		t.Fatalf("order = %v", rows)
	}
	if len(snapshot.Rows("robot", "")) != 0 {
		t.Error("search returned a server with bots")
	}

	active, err := LoadServers(t.Context(), src, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := active.Rows("", ""); len(got) != 1 || got[0].Name != "Arena" {
		t.Errorf("active servers = %v", got)
	}

	for _, query := range []string{
		"aDa DM4", " red 27500 ", "arena opponent",
	} {
		if got := snapshot.Rows(query, ""); len(got) != 1 ||
			got[0].Name != "Arena" {
			t.Errorf("%q matched %v", query, got)
		}
	}
	if len(snapshot.Rows("ada empty", "")) != 0 {
		t.Error("all terms must match the same server")
	}
}

func TestServerModeFilter(t *testing.T) {
	snapshot := ServerSnapshot{servers: []quake.Server{
		{
			Name:       "Air",
			PlayerMode: "1on1",
			Match:      quake.Match{Mode: "midair"},
		},
		{Name: "Duel", Match: quake.Match{Mode: "DUEL"}},
		{Name: "Pairs", Match: quake.Match{Mode: "2v2"}},
		{Name: "Teams", Match: quake.Match{Mode: "4on4", Map: "dm3"}},
		{Name: "4on4 in name only", Match: quake.Match{Mode: "ffa"}},
		{Name: "Unknown"},
	}}

	for _, tt := range []struct {
		query, mode string
		count       int
	}{
		{"", "", 6}, {"", "4on4", 1}, {"dm3", "4on4", 1},
		{"dm3", "2on2", 0},
		{"", "2on2", 1},
		{"", "1on1", 2},
		{"midair", "1on1", 1},
	} {
		got := snapshot.Rows(tt.query, tt.mode)
		if len(got) != tt.count {
			t.Errorf(
				"query %q, mode %q got %v, want %d servers",
				tt.query, tt.mode, got, tt.count,
			)
		}
	}
}

func TestServersByPlayerCount(t *testing.T) {
	server := func(address, name, mode string, players int) quake.Server {
		return quake.Server{
			Address:    address,
			Name:       name,
			PlayerMode: "1on1",
			Match: quake.Match{
				Mode:    mode,
				Players: make([]quake.Player, players),
			},
		}
	}

	src := &stubSource{rows: []quake.Server{
		server("a", "Alpha", "1on1", 1),
		server("b", "Beta", "1on1", 2),
		server("d", "Alpha", "midair", 2),
		server("c", "Alpha", "midair", 2),
	}}

	snapshot, err := LoadServers(t.Context(), src, false)
	if err != nil {
		t.Fatal(err)
	}

	rows := snapshot.Rows("", "1on1")
	for i, want := range []string{"c", "d", "b", "a"} {
		if rows[i].Address != want {
			t.Errorf(
				"row %d = %q, want %q", i, rows[i].Address,
				want,
			)
		}
	}
}

func TestAllServersGroupedByFormat(t *testing.T) {
	server := func(mode string, players int) quake.Server {
		return quake.Server{Match: quake.Match{
			Map: "dm2", Mode: mode,
			Players: make([]quake.Player, players),
		}}
	}
	mod := server("midair", 2)
	mod.PlayerMode = "1on1"
	src := &stubSource{rows: []quake.Server{
		server("4on4", 8), server("duel", 1), server("ffa", 5),
		server("2v2", 4), mod, server("4v4", 3),
	}}

	snapshot, err := LoadServers(t.Context(), src, false)
	if err != nil {
		t.Fatal(err)
	}
	rows := snapshot.Rows("dm2", "")
	var modes []string
	for _, s := range rows {
		modes = append(modes, s.Mode)
	}
	want := []string{"midair", "duel", "2v2", "4on4", "4v4", "ffa"}
	if !slices.Equal(modes, want) {
		t.Errorf("mode order %v, want %v", modes, want)
	}
}

func TestArchivePagination(t *testing.T) {
	src := &stubSource{games: make([]quake.Game, PageSize+1)}
	src.games[PageSize-1].ID = 57
	const filter = "ada bob map:dm4 team:red team:blue server:qw tag:mix"
	query := filter + " mode:2on2"
	search, err := GameSearch{Mode: "4on4"}.WithQuery(query)
	if err != nil {
		t.Fatal(err)
	}

	a, err := LoadArchive(t.Context(), src, search, nil)
	if err != nil {
		t.Fatal(err)
	}

	want := quake.GameFilter{
		Players:     []string{"ada", "bob"},
		Teams:       []string{"red", "blue"},
		Map:         "dm4",
		Mode:        "2on2",
		Server:      "qw",
		Tag:         "mix",
		ExcludeBots: true,
	}
	if !reflect.DeepEqual(src.filter, want) || src.limit != PageSize+1 {
		t.Errorf("query = %+v, limit %d", src.filter, src.limit)
	}

	if a.Next == nil ||
		a.Next.ID != 57 ||
		len(a.Games) != PageSize ||
		a.Query != filter ||
		a.Mode != "2on2" {
		t.Fatal("wrong page size, filters or cursor")
	}

	src.games = src.games[:PageSize]
	want.Before = a.Next
	a, err = LoadArchive(t.Context(), src, a.GameSearch, a.Next)
	if err != nil || a.Next != nil || !reflect.DeepEqual(src.filter, want) {
		t.Error("exactly one page should end pagination")
	}
}

func TestInvalidFilter(t *testing.T) {
	for _, query := range []string{"map:", "mode:", "year:2025"} {
		var search GameSearch
		if _, err := search.WithQuery(query); err == nil {
			t.Errorf("accepted invalid search %q", query)
		}
		search.Query = query
		_, err := LoadArchive(t.Context(), nil, search, nil)
		if err == nil {
			t.Errorf("loaded invalid filter %q", query)
		}
	}
}

func TestArchiveRefreshUsesTimestampBeforeID(t *testing.T) {
	src := &stubSource{games: make([]quake.Game, PageSize+1)}
	for i := range src.games {
		src.games[i] = quake.Game{
			ID: int64(i), Time: time.Unix(int64(-i), 0),
		}
	}

	old := Archive{Games: slices.Clone(src.games[1:])}
	old.Games[0].Tag = "stale"
	next, err := old.Refresh(t.Context(), src)
	if err != nil {
		t.Fatal(err)
	}
	if next.Next != nil || !reflect.DeepEqual(next.Games, src.games) {
		t.Error("refresh did not join the older results in time order")
	}
}

func TestArchiveRefreshRejectsRepeatedPage(t *testing.T) {
	old := Archive{Games: []quake.Game{{ID: 1}}}
	src := &stubSource{games: make([]quake.Game, PageSize+1)}
	for i := range src.games {
		src.games[i].ID = int64(PageSize + 2 - i)
	}

	if _, err := old.Refresh(t.Context(), src); err == nil {
		t.Fatal("source ignored the cursor during refresh")
	}
}
