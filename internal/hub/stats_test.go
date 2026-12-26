package hub

import (
	"net/http"
	"strings"
	"testing"

	"github.com/osm/qwc/internal/quake"
)

func TestDemoStats(t *testing.T) {
	hash := "abc" + strings.Repeat("0", 61)
	const data = `
  {
    "mode": "team",
    "duration": 1200,
    "players": [
      {"name": "old", "ping": 0, "stats": {"frags": 5}},
      {"name": "Kim", "team": "blue", "ping": 22, "stats": {"frags": 20}},
      {
        "name": "\u0010Áda\u0011\u001c\u0013",
        "team": "òåä",
        "ping": 19,
        "stats": {
          "frags": 20,
          "kills": 24,
          "deaths": 10,
          "tk": 3,
          "suicides": 1,
          "spawn-frags": 2
        },
        "dmg": {
          "given": 3200,
          "taken": 2320,
          "self": 432,
          "enemy-weapons": 300,
          "taken-to-die": 232
        },
        "items": {
          "ra": {"took": 5},
          "health_100": {"took": 2},
          "q": {"took": 1}
        },
        "weapons": {
          "sg": {"acc": {"hits": 35, "attacks": 70}},
          "lg": {
            "acc": {"hits": 7, "attacks": 20},
            "kills": {"enemy": 4, "total": 19},
            "pickups": {"taken": 3, "dropped": 1}
          },
          "rl": {"acc": {"hits": 12, "attacks": 52}}
        },
        "ctf": {
          "caps": 2,
          "pickups": 3,
          "returns": 4,
          "defends": 1,
          "runes": [600, 120, 0, 0]
        }
      }
    ]
  }
`

	c := fixture(200, data, func(req *http.Request) {
		if req.URL.String() != "https://d.quake.world/abc/"+hash+
			".mvd.ktxstats.json" ||
			req.Header.Get("apikey") != "" {
			t.Errorf(
				"unexpected stats request %s %v", req.URL,
				req.Header,
			)
		}
	})

	stats, err := c.DemoStats(t.Context(), hash)
	if err != nil ||
		stats.Mode != "team" ||
		stats.Duration != 1200 ||
		len(stats.Players) != 2 {
		t.Fatalf("stats = %+v, %v", stats, err)
	}

	p, ok := stats.ForPlayer(
		quake.Player{Name: "[Ada]•1", Team: "red", Frags: 20, Ping: 19},
	)
	if !ok ||
		p.Kills != 24 ||
		p.TeamKills != 3 ||
		p.SpawnFrags != 2 ||
		p.DamagePerDeath != 232 ||
		p.EnemyWeaponDamage != 300 ||
		p.MegaHealth != 2 ||
		p.RedArmor != 5 ||
		p.GreenArmor != 0 ||
		p.Quad != 1 ||
		p.RL.Hits != 12 ||
		p.SG.Attacks != 70 ||
		p.LG.EnemyKills != 4 ||
		p.LG.Dropped != 1 ||
		p.LG.Taken != 3 ||
		p.Captures != 2 || p.RuneSeconds[0] != 600 {
		t.Fatalf("decoded stats = %+v, found = %v", p, ok)
	}

	if _, ok := stats.ForPlayer(
		quake.Player{Name: "Other", Frags: 20},
	); ok {
		t.Error("must not match a different player with the same score")
	}

	stats.Players = append(stats.Players, p)
	if _, ok := stats.ForPlayer(p.Player); ok {
		t.Error("ambiguous players should not be matched by position")
	}
}

func TestArchiveNameEndCaps(t *testing.T) {
	for raw, listed := range map[string]string{
		"òusti \x1dÆÕ\x1f":     "rusti  FU",
		"Ánza  \u009dæõ\u009f": "Anza   fu",
		"player <x>":           "player <x>",
	} {
		if got := archiveName(raw); got != listed {
			t.Errorf(
				"archiveName(%q) = %q, want %q", raw, got,
				listed,
			)
		}
	}
}

func TestDemoStatsErrors(t *testing.T) {
	c := fixture(
		200, "{}",
		func(*http.Request) {
			t.Fatal("invalid demo hash sent to server")
		},
	)

	for _, hash := range []string{
		"", "x", "../" + strings.Repeat("a", 64),
	} {
		if _, err := c.DemoStats(t.Context(), hash); err == nil {
			t.Errorf("accepted hash %q", hash)
		}
	}

	for _, c := range []*Client{
		fixture(404, "", nil), fixture(200, "not JSON", nil),
	} {
		if _, err := c.DemoStats(
			t.Context(), strings.Repeat("f", 64),
		); err == nil {
			t.Error("expected a stats error")
		}
	}
}
