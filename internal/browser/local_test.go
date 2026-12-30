package browser

import (
	"testing"

	"github.com/osm/qwc/internal/quake"
)

func TestLocalSearch(t *testing.T) {
	files := []quake.Recording{{
		Path: "teams.MVD.gz", Date: "2026-11-25",
		Rounds: []quake.Round{
			{Match: quake.Match{Map: "dm2"}},
			{Server: "Stockholm", Match: quake.Match{
				Map: "dm3", Mode: "4on4",
				Players: []quake.Player{
					{Name: ". zero", Team: "]sr["},
				},
			}},
		},
	}}
	for query, want := range map[string]int{
		"player:ZERO team:sr map:dm3 mode:4v4": 1,
		"server:stock year:2026 format:mvd":    1,
		"zero file:teams format:mvd.gz":        1,
		"team:sr map:dm2":                      0,
		"player:sr":                            0,
		"team:zero":                            0,
	} {
		search, err := (LocalSearch{}).WithQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		got := search.Rows(files)
		if len(got) != want || len(got) > 0 && got[0].Choice != 1 {
			t.Errorf("%q: got %+v", query, got)
		}
	}
	if files[0].Choice != 0 {
		t.Fatal("filtering changed the default preview")
	}
}

func TestLocalDateOrder(t *testing.T) {
	files := []quake.Recording{
		{Path: "undated"},
		{Path: "early", Date: "2026-11-05", TimeOfDay: "2010"},
		{Path: "old", Date: "2007-08-23"},
		{Path: "late", Date: "2026-11-05", TimeOfDay: "2141"},
	}
	var search LocalSearch
	rows := search.Rows(files)
	check := func(want ...string) {
		t.Helper()
		for i, name := range want {
			if rows[i].Path != name {
				t.Fatalf("row %d: want %s, got %s",
					i, name, rows[i].Path)
			}
		}
	}
	check("late", "early", "old", "undated")
	search.OldestFirst = true
	search.Sort(rows)
	check("old", "early", "late", "undated")
}
