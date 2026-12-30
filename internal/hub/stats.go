package hub

import (
	"context"
	"errors"
	"strings"

	"github.com/osm/qwc/internal/quake"
)

type statsRecord struct {
	Mode     string
	Duration float64
	Players  []playerRecord
}

type playerRecord struct {
	Name, Team string
	Ping       *int
	Stats      *struct {
		Frags, Kills, Deaths, TK, Suicides int
		SpawnFrags                         int `json:"spawn-frags"`
	}
	Dmg struct {
		Given, Taken, Self int
		EnemyWeapons       int `json:"enemy-weapons"`
		PerDeath           int `json:"taken-to-die"`
	}
	Items struct {
		GA, YA, RA, Q, P, R itemRecord
		Mega                itemRecord `json:"health_100"`
	}
	Weapons struct{ SG, LG, RL weaponRecord }
	CTF     struct {
		Pickups, Caps, Defends, Returns int
		Runes                           [4]float64
	}
}

type itemRecord struct{ Took int }
type weaponRecord struct {
	Acc     struct{ Hits, Attacks int }
	Pickups struct{ Taken, Dropped int }
	Kills   struct{ Enemy int }
}

func (w weaponRecord) weapon() quake.WeaponStats {
	return quake.WeaponStats{
		Hits: w.Acc.Hits, Attacks: w.Acc.Attacks,
		Taken:      w.Pickups.Taken,
		EnemyKills: w.Kills.Enemy,
		Dropped:    w.Pickups.Dropped,
	}
}

// DemoStats fetches the same KTX report the Hub uses, without downloading
// the demo itself. Sparse weapon and pickup counters default to zero.
func (c *Client) DemoStats(
	ctx context.Context, hash string,
) (quake.DemoStats, error) {
	if !demoHashPattern.MatchString(hash) {
		return quake.DemoStats{}, errors.New("no demo for this match")
	}

	var record statsRecord
	endpoint := demoBase(hash) + ".ktxstats.json"
	if err := c.getJSON(ctx, endpoint, nil, &record); err != nil {
		return quake.DemoStats{}, err
	}
	return record.report(), nil
}

func (r statsRecord) report() quake.DemoStats {
	stats := quake.DemoStats{Mode: clean(r.Mode), Duration: r.Duration}
	for _, p := range r.Players {
		// KTX includes disconnected entries with a zero ping.
		if p.Stats == nil || (p.Ping != nil && *p.Ping == 0) {
			continue
		}
		stats.Players = append(stats.Players, p.playerStats())
	}
	return stats
}

func (p playerRecord) playerStats() quake.PlayerStats {
	player := quake.Player{
		Name:  archiveName(p.Name),
		Team:  archiveName(p.Team),
		Frags: p.Stats.Frags,
	}
	if p.Ping != nil {
		player.Ping = *p.Ping
	}

	stats := quake.PlayerStats{
		Player: player,
		Kills:  p.Stats.Kills, Deaths: p.Stats.Deaths,
		Suicides: p.Stats.Suicides, SpawnFrags: p.Stats.SpawnFrags,
		TeamKills:   p.Stats.TK,
		DamageGiven: p.Dmg.Given, DamageTaken: p.Dmg.Taken,
		SelfDamage:        p.Dmg.Self,
		EnemyWeaponDamage: p.Dmg.EnemyWeapons,
		DamagePerDeath:    p.Dmg.PerDeath,
		SG:                p.Weapons.SG.weapon(),
		LG:                p.Weapons.LG.weapon(),
		RL:                p.Weapons.RL.weapon(),
	}
	p.setItemsAndCTF(&stats)
	return stats
}

func (p playerRecord) setItemsAndCTF(s *quake.PlayerStats) {
	items := p.Items
	s.GreenArmor = items.GA.Took
	s.YellowArmor = items.YA.Took
	s.RedArmor = items.RA.Took
	s.MegaHealth = items.Mega.Took
	s.Quad, s.Pent, s.Ring = items.Q.Took, items.P.Took, items.R.Took

	s.FlagPickups, s.Captures = p.CTF.Pickups, p.CTF.Caps
	s.Defends, s.Returns = p.CTF.Defends, p.CTF.Returns
	s.RuneSeconds = p.CTF.Runes
}

// Match the archive's spelling of Quake glyphs in KTX reports. The listing
// uses bullets for dots and spaces for both colors of the bracket end caps.
func archiveName(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch r {
		case 0x1d, 0x1f, 0x9d, 0x9f:
			return ' '
		}
		if r == 0 || r == 128 || quake.IsDot(r) {
			return '•'
		}
		return quake.Glyph(r)
	}, s))
}
