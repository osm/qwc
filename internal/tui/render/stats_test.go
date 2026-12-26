package render

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/osm/qwc/internal/quake"
)

func TestStatsSummaryWidth(t *testing.T) {
	player := quake.Player{Team: strings.Repeat("地", 20), Frags: -12}
	for width := 34; width <= 60; width++ {
		d := dialog{
			DialogLayout: DialogLayout{Width: width},
			title:        "Ada",
			mapName:      strings.Repeat("longmap", 6),
		}
		if top := ansi.Strip(d.topBorder()); !strings.HasPrefix(
			top, "┌─ Ada ",
		) ||
			!strings.HasSuffix(top, "... ─┐") ||
			ansi.StringWidth(top) != width+6 {
			t.Errorf("misaligned map at %d cells: %q", width, top)
		}

		row := ansi.Strip(playerSummary(player, true, width))
		before, after, ok := strings.Cut(row, "Frags")
		headings := ansi.Strip(
			section("Combat", "Damage").render(width),
		)
		if !ok ||
			ansi.StringWidth(row) != width ||
			!strings.HasPrefix(before, "Team ") ||
			ansi.StringWidth(before) != strings.Index(
				headings, "Damage",
			) ||
			!strings.HasSuffix(after, "-12") {
			t.Errorf(
				"misaligned summary at %d cells: %q", width,
				row,
			)
		}
	}
}

func TestStatsLayout(t *testing.T) {
	for _, mode := range []string{"duel", "team", "ctf"} {
		for w := 34; w <= 60; w++ {
			report := quake.DemoStats{Mode: mode, Duration: 600}
			rows := NewSheet(
				quake.PlayerStats{
					RuneSeconds: [4]float64{90, 0, 0, 0},
				},
				&report,
			).render(w)

			for _, row := range rows {
				if ansi.StringWidth(row) > w {
					t.Errorf(
						"%s row overflow at %d: %s",
						mode, w, row,
					)
				}
			}

			content := ansi.Strip(strings.Join(rows, "\n"))
			if strings.Contains(content, "NaN") ||
				strings.Contains(content, "Inf") {
				t.Fatal("invalid percentage")
			}
			if mode == "ctf" &&
				(!strings.Contains(content, "15%") ||
					!strings.Contains(content, "Caps") ||
					strings.Contains(
						content, "SG accuracy",
					)) {
				t.Errorf("bad CTF stats: %s", content)
			}
		}
	}
}

func TestStatsColumnAlignment(t *testing.T) {
	p := quake.PlayerStats{
		Kills:       53,
		Deaths:      9,
		DamageGiven: 10132,
		DamageTaken: 820,
		LG: quake.WeaponStats{
			Taken:      9,
			EnemyKills: 22,
			Dropped:    3,
		},
		RL: quake.WeaponStats{
			Taken:      14,
			EnemyKills: 2,
			Dropped:    12,
		},
	}

	for _, w := range []int{34, 47, 60} {
		rows := NewSheet(p, &quake.DemoStats{Mode: "team"}).render(w)

		line := func(prefix string) string {
			t.Helper()
			for _, row := range rows {
				text := ansi.Strip(row)
				if strings.HasPrefix(text, prefix) {
					return text
				}
			}
			t.Fatalf("no row for %s", prefix)
			return ""
		}

		right := strings.Index(line("Combat"), "Damage")
		if right != strings.Index(line("Pickups"), "Shooting") ||
			right != strings.Index(line("Powerups"), "Weapons") ||
			strings.Index(line("Kills"), "53")+2 != strings.Index(
				line("Deaths"), "9",
			)+1 ||
			!strings.HasSuffix(line("Kills"), "10132") ||
			!strings.HasSuffix(line("Deaths"), "820") {
			t.Errorf("stat columns drift at %d cells", w)
		}

		lg := strings.Index(line("Powerups"), "LG") + 2
		if strings.Index(line("Quad"), "9")+1 != lg ||
			strings.Index(line("Pent"), "22")+2 != lg ||
			!strings.HasSuffix(line("Quad"), "14") ||
			!strings.HasSuffix(line("Pent"), "2") {
			t.Errorf("weapon values misaligned at %d cells", w)
		}
	}
}

func TestMeasuredRowsMatchDialog(t *testing.T) {
	for _, mode := range []string{"team", "duel", "ctf"} {
		stats := Stats{
			Sheet: NewSheet(
				quake.PlayerStats{},
				&quake.DemoStats{Mode: mode},
			),
		}

		for _, data := range []Stats{stats, {}, {Message: "No stats"}} {
			for height := 12; height <= 32; height++ {
				d := data.dialog(80, height)
				if d.RowCount != len(d.rows) {
					t.Fatalf(
						"%s height %d: %d vs %d rows",
						mode, height, d.RowCount,
						len(d.rows),
					)
				}
			}
		}
	}
}
