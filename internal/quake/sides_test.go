package quake

import "testing"

func TestTeamColorFallback(t *testing.T) {
	yellow := Colors{Top: 12, Bottom: 4, Set: true}
	blue := Colors{Top: 13, Bottom: 0, Set: true}
	m := Match{Players: []Player{
		{Team: "A", Frags: -3, Colors: yellow},
		{Team: "B", Frags: 10, Colors: blue},
		{Team: "A", Frags: -1, Colors: blue},
		{Team: "A", Frags: 5},
	}}
	m.AddTeam(Team{Name: "A"})
	m.AddTeam(Team{Name: "B", Colors: yellow})
	if m.TeamColors(m.Players[0]) != blue || m.Players[0].Colors != yellow {
		t.Fatal("expected team and player colors to stay distinct")
	}
	if m.TeamColors(m.Players[1]) != yellow {
		t.Fatal("a reported team color takes precedence")
	}
}

func TestGameTeams(t *testing.T) {
	g := Game{Match: Match{Teams: []Team{{Name: "red"}, {Name: "blue"}}}}
	for _, mode := range []string{"duel", "1v1", "1on1"} {
		g.Mode = mode
		if g.HasTeams() {
			t.Errorf("%s should ignore placeholder teams", mode)
		}
	}
	g.Mode = "2on2"
	if !g.HasTeams() {
		t.Error("expected both teams")
	}
	g.Teams = g.Teams[:1]
	if g.HasTeams() {
		t.Error("one team cannot form a matchup")
	}
}
