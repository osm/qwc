// Package quake shares match rules between live and recorded games so
// both views interpret the same player and team data consistently.
package quake

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// Colors holds Quake shirt and pants indices. Zero is a valid color.
type Colors struct {
	Top, Bottom int
	Set         bool
}

type Player struct {
	Name, Team  string
	Frags, Ping int
	Bot         bool
	Colors      Colors
}

// ActivePlayer includes the server because names can repeat across servers.
type ActivePlayer struct {
	Player
	Server *Server
}

type Team struct {
	Name   string
	Frags  int
	Colors Colors
}

type Match struct {
	Mode, Map, Tag string
	Players        []Player
	Teams          []Team
}

type Server struct {
	Match
	PlayerMode            string
	Name, Address, Status string
	Capacity              int
	SpectateURL, QTVURL   string
	WebQTVURL             string
}

type Game struct {
	Match
	ID       int64
	Time     time.Time
	Server   string
	HubURL   string
	DemoHash string
}

// GameCursor needs both fields because games can start at the same time.
type GameCursor struct {
	Time time.Time
	ID   int64
}

// GameFilter belongs on the request so a search can find games on pages
// the user has yet to load.
type GameFilter struct {
	Players, Teams         []string
	Map, Mode, Server, Tag string
	ExcludeBots            bool
	Before                 *GameCursor
}

// NormalizeMode groups duels under 1on1 regardless of the server spelling.
func NormalizeMode(mode string) string {
	mode = strings.ToLower(mode)
	switch mode {
	case "duel", "1v1":
		return "1on1"
	case "2v2":
		return "2on2"
	case "4v4":
		return "4on4"
	}
	return mode
}

func (m Match) HasBots() bool {
	return slices.ContainsFunc(
		m.Players, func(p Player) bool { return p.Bot },
	)
}

// RankedPlayers sorts a copy because the match list uses feed order.
// A stable sort keeps tied players in that order on the scoreboard too.
func (m Match) RankedPlayers() []Player {
	players := slices.Clone(m.Players)
	slices.SortStableFunc(players, func(a, b Player) int {
		return cmp.Compare(b.Frags, a.Frags)
	})
	return players
}

// PlayerFormat prefers player_mode because the displayed mode can name
// a mod like midair without saying whether the game is a duel.
func (s Server) PlayerFormat() string {
	return NormalizeMode(cmp.Or(s.PlayerMode, s.Mode))
}
