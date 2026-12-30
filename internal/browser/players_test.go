package browser

import (
	"testing"

	"github.com/osm/qwc/internal/quake"
)

func TestActivePlayers(t *testing.T) {
	src := &stubSource{rows: []quake.Server{
		{Name: "Empty"},
		{Name: "arena", Address: "host:1", Match: quake.Match{
			Map: "dm2", Mode: "4on4", Tag: "mix",
			Players: []quake.Player{
				{Name: "Zed"}, {Name: "ada", Team: "red"},
			},
		}},
		{Name: "arena", Address: "host:2", Match: quake.Match{
			Mode: "2on2", Players: []quake.Player{{Name: "Bob"}},
		}},
		{Name: "Duel", Match: quake.Match{
			Mode: "1on1", Players: []quake.Player{{Name: "ada"}},
		}},
		{Name: "Bots", Match: quake.Match{
			Players: []quake.Player{{Name: "Bob"}, {Bot: true}},
		}},
	}}
	snapshot, err := LoadServers(t.Context(), src, true)
	if err != nil {
		t.Fatal(err)
	}

	rows := snapshot.Players("")
	if len(rows) != 4 || rows[0].Name != "ada" ||
		rows[0].Server.Address != "host:1" || rows[1].Name != "Zed" ||
		rows[1].Server.Address != "host:1" || rows[2].Name != "Bob" ||
		rows[2].Server.Address != "host:2" || rows[3].Name != "ada" ||
		rows[3].Server.Name != "Duel" {
		t.Fatalf("unexpected players: %+v", rows)
	}

	for _, query := range []string{"AdA DM2", "red mix", "arena 4on4 ada"} {
		got := snapshot.Players(query)
		if len(got) != 1 || got[0] != rows[0] {
			t.Errorf("search %q returned %+v", query, got)
		}
	}
	if got := snapshot.Rows("")[0].Players[0].Name; got != "Zed" {
		t.Error("listing players reordered the server roster")
	}
}
