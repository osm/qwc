package quake

// A duel can report placeholder teams in the archive.
func (g Game) HasTeams() bool {
	return len(g.Teams) >= 2 && NormalizeMode(g.Mode) != "1on1"
}

// AddTeam runs after the players are known. When the feed omits a team
// color, ezQuake uses the leading player's shirt and pants.
func (m *Match) AddTeam(t Team) {
	if !t.Colors.Set {
		var best int
		for _, p := range m.Players {
			if p.Team != t.Name || !p.Colors.Set {
				continue
			}
			if !t.Colors.Set || p.Frags > best {
				t.Colors, best = p.Colors, p.Frags
			}
		}
	}
	m.Teams = append(m.Teams, t)
}

// Keep team labels consistent even when a player wears different colors.
func (m Match) TeamColors(p Player) Colors {
	for _, t := range m.Teams {
		if t.Name == p.Team && t.Colors.Set {
			return t.Colors
		}
	}
	return p.Colors
}
