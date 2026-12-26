// Package quake describes the common data behind live and recorded matches.
package quake

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

type Player struct {
	Name, Team  string
	Frags, Ping int
	Bot         bool
}

// ActivePlayer ties a player to the server they are currently on.
type ActivePlayer struct {
	Player
	Server *Server
}

type Team struct {
	Name  string
	Frags int
}

type Match struct {
	Mode, Map, Tag string
	Players        []Player
	Teams          []Team
}

type Server struct {
	Match
	// A mod can override the mode displayed by the server.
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

// GameCursor identifies the last row in timestamp and ID order.
type GameCursor struct {
	Time time.Time
	ID   int64
}

// GameFilter applies to the whole archive, before pagination.
type GameFilter struct {
	Players, Teams         []string
	Map, Mode, Server, Tag string
	ExcludeBots            bool
	Before                 *GameCursor
}

// NormalizeMode groups aliases for the same player format.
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

// RankedPlayers preserves the feed order for tied players and leaves the
// original roster intact for the team columns in the match list.
func (m Match) RankedPlayers() []Player {
	players := slices.Clone(m.Players)
	slices.SortStableFunc(players, func(a, b Player) int {
		return cmp.Compare(b.Frags, a.Frags)
	})
	return players
}

// PlayerFormat uses the display mode when player_mode is missing.
func (s Server) PlayerFormat() string {
	return NormalizeMode(cmp.Or(s.PlayerMode, s.Mode))
}
