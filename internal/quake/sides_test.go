package quake

import (
	"slices"
	"testing"
)

func TestSideNames(t *testing.T) {
	s := Server{
		PlayerMode: "1v1",
		Match: Match{
			Mode:  "midair",
			Teams: []Team{{Name: "red"}, {Name: "blue"}},
		},
	}

	check := func(first, second string) {
		t.Helper()
		if a, b := s.SideNames(); a != first || b != second {
			t.Errorf(
				"got (%q,%q), want (%q,%q)", a, b, first,
				second,
			)
		}
	}

	check("", "")
	s.Players = []Player{{Name: "Ada"}}
	check("Ada", "")
	s.Players = append(s.Players, Player{Name: "Kim"})
	check("Ada", "Kim")
	if s.HasTeams() {
		t.Error("midair duel should ignore placeholder teams")
	}

	s.PlayerMode = "2on2"
	check("red", "blue")
	if !s.HasTeams() {
		t.Error("midair 2on2 should use the reported teams")
	}

	s.Teams = append(s.Teams, Team{Name: "extra"})
	check("", "")
}

func TestSideNamesByPlayerCount(t *testing.T) {
	s := Server{Match: Match{
		Mode: "4on4",
		Teams: []Team{
			{Name: "dot", Frags: 50}, {Name: "CYkE"}, {Name: "aK"},
		},
		Players: []Player{
			{Team: "dot"}, {Team: "CYkE"}, {Team: "aK"},
			{Team: "aK"}, {Team: "aK"}, {}, {},
		},
	}}

	a, b := s.SideNames()
	if a != "aK" || (b != "dot" && b != "CYkE") {
		t.Errorf("wrong teams for second-place tie: %q and %q", a, b)
	}

	s.Players = append(s.Players, Player{Team: "CYkE"})
	if a, b := s.SideNames(); a != "aK" || b != "CYkE" {
		t.Errorf("expected aK and CYkE, got %q and %q", a, b)
	}
}

func TestFFASideNames(t *testing.T) {
	s := Server{Match: Match{
		Mode: "FFA",
		Players: []Player{
			{Name: "Ada"}, {Name: "Kim"}, {Name: "Jo", Frags: 10},
		},
	}}
	if a, b := s.SideNames(); a != "Ada" || b != "Kim" {
		t.Errorf("expected the first two players, got %q and %q", a, b)
	}

	s.Players = nil
	if a, b := s.SideNames(); a != "" || b != "" {
		t.Error("empty FFA server should have blank team columns")
	}
}

func TestSideNamesWithTiedTeams(t *testing.T) {
	s := Server{Match: Match{Mode: "4on4"}}
	teams := []string{"aK", "CYkE", "dot", "mega"}
	for _, name := range teams {
		s.Teams = append(s.Teams, Team{Name: name})
		s.Players = append(s.Players, Player{Team: name})
	}

	first, second := s.SideNames()
	if first == second || !slices.Contains(teams, first) ||
		!slices.Contains(teams, second) {
		t.Fatalf("invalid pair of teams: %q and %q", first, second)
	}

	slices.Reverse(s.Players)
	slices.Reverse(s.Teams)
	if a, b := s.SideNames(); a != first || b != second {
		t.Error("reordering a tied roster changed the team columns")
	}
}

func TestSidesPreserveNameAndScore(t *testing.T) {
	m := Match{
		Mode: "duel",
		Players: []Player{
			{Name: "Ada", Frags: -2}, {Name: "Kim", Frags: 10},
		},
		Teams: []Team{
			{Name: "red", Frags: 12}, {Name: "blue", Frags: 32},
		},
	}

	want := []Team{{Name: "Ada", Frags: -2}, {Name: "Kim", Frags: 10}}
	if got := m.Sides(); !slices.Equal(got, want) {
		t.Fatalf("duel: %v", got)
	}

	m.Mode = "4on4"
	if got := m.Sides(); !slices.Equal(got, m.Teams) {
		t.Fatalf("team match: %v", got)
	}

	m.Teams = nil
	if got := m.Sides(); !slices.Equal(got, want) {
		t.Fatalf("two players without teams: %v", got)
	}
}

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
