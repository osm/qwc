package quake

// DemoStats covers a complete demo. Player order can differ from both
// the game listing and the scoreboard, especially when frags are tied.
type DemoStats struct {
	Mode     string
	Duration float64
	Players  []PlayerStats
}

type PlayerStats struct {
	Player
	Kills, Deaths, SpawnFrags, Suicides, TeamKills int
	DamageGiven, DamageTaken, SelfDamage           int
	EnemyWeaponDamage, DamagePerDeath              int

	GreenArmor, YellowArmor, RedArmor, MegaHealth int
	Quad, Pent, Ring                              int
	SG, LG, RL                                    WeaponStats
	FlagPickups, Captures, Defends, Returns       int
	RuneSeconds                                   [4]float64
}

type WeaponStats struct {
	Hits, Attacks              int
	Taken, EnemyKills, Dropped int
}

// A missing team or ping is common in older reports. Use either field
// to distinguish names only when both sources supply it.
func samePlayer(a, b Player) bool {
	return a.Name == b.Name && a.Frags == b.Frags &&
		(a.Team == "" || b.Team == "" || a.Team == b.Team) &&
		(a.Ping == 0 || b.Ping == 0 || a.Ping == b.Ping)
}

// MatchRoster only accepts one-to-one matches. Neither a roster player
// nor a stats entry may have more than one candidate in the other list.
func (s DemoStats) MatchRoster(roster []Player) map[Player]PlayerStats {
	matches := make(map[Player]PlayerStats)
	for _, stats := range s.Players {
		player, ok := uniquePlayer(stats.Player, roster)
		if !ok {
			continue
		}
		if _, ok := s.ForPlayer(player); ok {
			matches[player] = stats
		}
	}

	return matches
}

func uniquePlayer(target Player, roster []Player) (Player, bool) {
	var found Player
	count := 0
	for _, p := range roster {
		if samePlayer(target, p) {
			found = p
			count++
		}
	}

	return found, count == 1
}

func (s DemoStats) ForPlayer(player Player) (PlayerStats, bool) {
	var found PlayerStats
	count := 0
	for _, stats := range s.Players {
		if samePlayer(player, stats.Player) {
			found = stats
			count++
		}
	}

	return found, count == 1
}

// Efficiency and Accuracy return an unrounded percentage and whether the
// sample has a denominator. A missing measurement differs from a zero score.
func (p PlayerStats) Efficiency() (float64, bool) {
	return percentage(float64(p.Kills), float64(p.Kills)+float64(p.Deaths))
}

func (w WeaponStats) Accuracy() (float64, bool) {
	return percentage(float64(w.Hits), float64(w.Attacks))
}

func (p PlayerStats) RunePercentage(
	index int, duration float64,
) (float64, bool) {
	if index < 0 || index >= len(p.RuneSeconds) {
		return 0, false
	}
	return percentage(p.RuneSeconds[index], duration)
}

func percentage(value, total float64) (float64, bool) {
	if total <= 0 {
		return 0, false
	}
	return 100 * value / total, true
}
