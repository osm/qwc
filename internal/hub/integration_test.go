//go:build integration

package hub

import (
	"flag"
	"os"
	"testing"

	"github.com/osm/qwc/internal/config"
	"github.com/osm/qwc/internal/quake"
)

// Optional smoke test for the public APIs. The normal suite runs offline.
func TestHubAPI(t *testing.T) {
	c := New(testGamesKey(t))

	t.Run("servers", func(t *testing.T) {
		servers, err := c.Servers(t.Context(), true)
		if err != nil {
			t.Fatal(err)
		}
		if len(servers) == 0 || servers[0].Address == "" {
			t.Fatal("expected game server addresses")
		}
		t.Logf("%d servers", len(servers))
	})

	t.Run("games", func(t *testing.T) {
		games := recentGames(t, c)
		checkGameStats(t, c, games)
	})
}

func testGamesKey(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	defaults, err := os.ReadFile("../../qwc.conf")
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Parse(
		flag.NewFlagSet("qwc", flag.ContinueOnError), nil,
		string(defaults),
	)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.GamesKey
}

func recentGames(t *testing.T, c *Client) []quake.Game {
	t.Helper()
	filter := quake.GameFilter{ExcludeBots: true, Mode: "4on4"}
	games, err := c.Games(t.Context(), filter, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 5 ||
		games[0].ID == 0 ||
		games[0].Time.IsZero() ||
		len(games[0].Players) == 0 {
		t.Fatal("expected five recent games with match data")
	}

	last := games[len(games)-1]
	filter.Before = &quake.GameCursor{Time: last.Time, ID: last.ID}
	older, err := c.Games(t.Context(), filter, 5)
	if err != nil || len(older) != 5 {
		t.Fatalf("got %d older games, err = %v", len(older), err)
	}

	for i, g := range append(games, older...) {
		if g.HasBots() || g.Mode != filter.Mode {
			t.Errorf("game %d does not match filters", g.ID)
		}
		if i > 0 &&
			(g.Time.After(last.Time) ||
				(g.Time.Equal(last.Time) &&
					g.ID >= last.ID)) {
			t.Errorf("game %d out of order after %d", g.ID, last.ID)
		}
		last = g
	}

	t.Logf("latest game %d on %s", games[0].ID, games[0].Map)
	return games
}

func checkGameStats(t *testing.T, c *Client, games []quake.Game) {
	t.Helper()
	for _, g := range games {
		if g.DemoHash == "" {
			continue
		}

		stats, err := c.DemoStats(t.Context(), g.DemoHash)
		if err != nil || len(stats.Players) == 0 {
			t.Logf(
				"game %d has no published stats yet: %v",
				g.ID, err,
			)
			continue
		}

		for _, p := range g.Players {
			if _, ok := stats.ForPlayer(p); !ok {
				t.Errorf(
					"no matching stats for %q in game %d",
					p.Name, g.ID,
				)
			}
		}

		t.Logf(
			"checked stats for %d players in game %d",
			len(g.Players), g.ID,
		)
		return
	}
	t.Fatal("no recent demo reports available")
}
