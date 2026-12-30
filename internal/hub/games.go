package hub

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/osm/qwc/internal/quake"
)

type gameRecord struct {
	ID     int64     `json:"id"`
	Time   time.Time `json:"timestamp"`
	Mode   string    `json:"mode"`
	Map    string    `json:"map"`
	Tag    string    `json:"matchtag"`
	Server string    `json:"server_hostname"`
	Demo   string    `json:"demo_sha256"`
	Teams  []struct {
		Name  string
		Frags int
		Color gameColors
	} `json:"teams"`
	Players []struct {
		Name, Team  string
		Frags, Ping int
		Color       gameColors
		Bot         bool `json:"is_bot"`
	} `json:"players"`
}

func (c *Client) Games(
	ctx context.Context, filter quake.GameFilter, limit int,
) ([]quake.Game, error) {
	params := gameParams(filter)
	if c.demoServerFilter != "" {
		// Add a separate OR group so the page cursor still applies.
		params.Add("or", c.demoServerFilter)
	}
	params.Set("limit", strconv.Itoa(limit))

	var records []gameRecord
	if err := c.getJSON(ctx, gameEndpoint, params, &records); err != nil {
		return nil, err
	}

	games := make([]quake.Game, 0, len(records))
	for _, record := range records {
		games = append(games, record.game())
	}
	return games, nil
}

// Match literal fragments case-insensitively and keep unnamed servers.
// Quote the fragments for the regex, then the whole value for PostgREST.
func serverExclusionFilter(names []string) string {
	var patterns []string
	for _, name := range names {
		if name != "" {
			patterns = append(patterns, regexp.QuoteMeta(name))
		}
	}
	if len(patterns) == 0 {
		return ""
	}
	pattern := strconv.Quote(strings.Join(patterns, "|"))
	return "(server_hostname.is.null,server_hostname.not.imatch." +
		pattern + ")"
}

func gameParams(f quake.GameFilter) url.Values {
	const columns = "id,timestamp,mode,matchtag,map,teams,players," +
		"demo_sha256,server_hostname"
	params := url.Values{
		"select": {columns},
		"order":  {"timestamp.desc,id.desc"},
	}
	if f.Before != nil {
		params.Set("or", beforeFilter(*f.Before))
	}

	addRosterFilters(params, f)
	if f.Map != "" {
		params.Set("map", "eq."+strings.ToLower(f.Map))
	}
	if f.Mode != "" {
		params.Set("mode", "eq."+strings.ToLower(f.Mode))
	}
	if f.Server != "" {
		params.Set("server_hostname", "ilike.*"+f.Server+"*")
	}
	if f.Tag != "" {
		params.Set("matchtag", "ilike.*"+f.Tag+"*")
	}

	return params
}

// An offset would shift as new games arrive. The ID also distinguishes
// games that share a timestamp across a page boundary.
func beforeFilter(cursor quake.GameCursor) string {
	stamp := cursor.Time.UTC().Format(time.RFC3339Nano)
	const filter = "(timestamp.lt.%s,and(timestamp.eq.%s,id.lt.%d))"
	return fmt.Sprintf(filter, stamp, stamp, cursor.ID)
}

func addRosterFilters(params url.Values, f quake.GameFilter) {
	if f.ExcludeBots {
		// Filtering locally could make a short page look like the end.
		params.Set("players", `not.cs.[{"is_bot":true}]`)
	}
	if len(f.Teams) > 0 {
		params.Set("team_names", teamNamesFilter(f.Teams))
	}
	if len(f.Players) > 0 {
		params.Set("players_fts", playerSearch(f.Players))
	}
}

// URL escaping alone leaves commas and quotes meaningful to Postgres
// after the server decodes the query.
func teamNamesFilter(teams []string) string {
	names := make([]string, len(teams))
	for i, team := range teams {
		names[i] = strconv.Quote(strings.ToLower(team))
	}
	return "cs.{" + strings.Join(names, ",") + "}"
}

func playerSearch(players []string) string {
	escape := strings.NewReplacer(`\`, `\\`, "'", "''")
	terms := make([]string, len(players))
	for i, player := range players {
		terms[i] = "'" + escape.Replace(player) + "'"
	}
	return "fts." + strings.Join(terms, " & ")
}

var demoHashPattern = regexp.MustCompile("^[0-9a-f]{64}$")

func (r gameRecord) game() quake.Game {
	g := quake.Game{
		ID: r.ID, Time: r.Time, Server: clean(r.Server),
		HubURL: fmt.Sprintf(
			"https://hub.quakeworld.nu/games/?gameId=%d", r.ID,
		),
	}
	g.Map, g.Mode, g.Tag = clean(r.Map), clean(r.Mode), clean(r.Tag)

	for _, p := range r.Players {
		g.Players = append(g.Players, quake.Player{
			Name: clean(p.Name), Team: clean(p.Team),
			Frags: p.Frags, Ping: p.Ping, Bot: p.Bot,
			Colors: p.Color.colors(),
		})
	}

	for _, t := range r.Teams {
		g.AddTeam(quake.Team{
			Name: clean(t.Name), Frags: t.Frags,
			Colors: t.Color.colors(),
		})
	}

	if demoHashPattern.MatchString(r.Demo) {
		g.DemoHash = r.Demo
	}
	return g
}

func demoBase(hash string) string {
	return "https://d.quake.world/" + hash[:3] + "/" + hash + ".mvd"
}
