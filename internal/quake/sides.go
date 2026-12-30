package quake

import (
	"hash/maphash"
	"strings"
)

// SideNames uses the first two players in feed order for duels and FFA.
// Empty servers can still carry team names from the previous match.
func (s Server) SideNames() (first, second string) {
	if len(s.Players) == 0 {
		return "", ""
	}

	format := s.PlayerFormat()
	if format == "1on1" || format == "ffa" {
		first = s.Players[0].Name
		if len(s.Players) > 1 {
			second = s.Players[1].Name
		}
		return first, second
	}

	switch len(s.Teams) {
	case 0:
		return "", ""
	case 1:
		return s.Teams[0].Name, ""
	case 2:
		return s.Teams[0].Name, s.Teams[1].Name
	default:
		return s.mostUsedTeams()
	}
}

func (s Server) mostUsedTeams() (first, second string) {
	counts := make(map[string]int)
	for _, player := range s.Players {
		if name := strings.TrimSpace(player.Team); name != "" {
			counts[name]++
		}
	}

	ahead := func(a, b string) bool {
		if counts[a] != counts[b] {
			return counts[a] > counts[b]
		}
		return s.teamTieBreak(a) < s.teamTieBreak(b)
	}

	for name := range counts {
		if ahead(name, first) {
			first, second = name, first
		} else if ahead(name, second) {
			second = name
		}
	}

	return first, second
}

// Randomize ties once per session so refreshes don't shuffle the columns.
var teamSeed = maphash.MakeSeed()

func (s Server) teamTieBreak(name string) uint64 {
	return maphash.Comparable(teamSeed, [2]string{s.Address, name})
}

// A mod can replace the display mode without changing the player format.
func (s Server) HasTeams() bool {
	return s.hasTeams(s.PlayerFormat())
}

func (m Match) HasTeams() bool {
	return m.hasTeams(NormalizeMode(m.Mode))
}

func (m Match) hasTeams(format string) bool {
	return len(m.Teams) >= 2 && format != "1on1"
}

// Sides pairs each name with its score in archive order. In a duel each
// player is a side, even if the server also reported dummy team names.
func (m Match) Sides() []Team {
	switch {
	case len(m.Players) == 2 && !m.HasTeams():
		return []Team{m.Players[0].ownSide(), m.Players[1].ownSide()}
	case len(m.Teams) >= 2:
		return m.Teams
	case len(m.Players) == 1:
		return []Team{m.Players[0].ownSide()}
	default:
		return nil
	}
}

func (p Player) ownSide() Team { return Team{Name: p.Name, Frags: p.Frags} }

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
