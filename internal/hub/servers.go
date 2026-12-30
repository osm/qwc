package hub

import (
	"cmp"
	"context"
	"net/url"
	"strings"

	"github.com/osm/qwc/internal/quake"
	"github.com/osm/qwc/internal/qwurl"
)

type quakeText struct {
	ASCII   string `json:"ascii"`
	Unicode string `json:"unicode"`
}

type serverRecord struct {
	Address  string `json:"address"`
	Mode     string `json:"player_mode"`
	Mod      string `json:"game_mod"`
	Capacity int    `json:"player_limit"`
	Info     struct {
		Hostname string `json:"hostname"`
		Map      string `json:"map"`
		Mode     string `json:"mode"`
		Status   string `json:"status"`
		Tag      string `json:"matchtag"`
	} `json:"info"`
	QTV struct {
		URL string `json:"url"`
	} `json:"qtv_stream"`
	Players []struct {
		colorRecord
		Name, Team  quakeText
		Frags, Ping int
		Bot         *struct{}
	} `json:"players"`
	Teams []struct {
		colorRecord
		Name  quakeText
		Frags int
	} `json:"teams"`
}

func (t quakeText) text() string {
	if name := clean(t.ASCII); name != "" {
		return name
	}
	return decodeQuakeText(t.Unicode)
}

// Hub encodes each Quake font byte as a Unicode code point. Decode
// before removing controls, which include digits.
func decodeQuakeText(s string) string {
	return strings.TrimSpace(strings.Map(quake.Glyph, s))
}

func (c *Client) Servers(
	ctx context.Context, includeEmpty bool,
) ([]quake.Server, error) {
	params := url.Values{"server_type": {"game"}}
	if !includeEmpty {
		params.Set("min_players", "1")
	}

	var records []serverRecord
	if err := c.getJSON(ctx, serverEndpoint, params, &records); err != nil {
		return nil, err
	}

	servers := make([]quake.Server, 0, len(records))
	for _, record := range records {
		servers = append(servers, record.server())
	}
	return servers, nil
}

func (r serverRecord) server() quake.Server {
	s := quake.Server{
		Address:    clean(r.Address),
		Name:       decodeQuakeText(r.Info.Hostname),
		Status:     decodeQuakeText(r.Info.Status),
		Capacity:   r.Capacity,
		PlayerMode: clean(r.Mode),
	}
	s.Name = cmp.Or(s.Name, s.Address)
	s.Match = r.match(s.PlayerMode)
	r.setLinks(&s)
	return s
}

func (r serverRecord) match(playerMode string) quake.Match {
	m := quake.Match{
		Map: decodeQuakeText(r.Info.Map),
		Tag: decodeQuakeText(r.Info.Tag),
		Mode: cmp.Or(
			clean(r.Mod), playerMode, decodeQuakeText(r.Info.Mode),
		),
	}

	for _, p := range r.Players {
		m.Players = append(m.Players, quake.Player{
			Name: p.Name.text(), Team: p.Team.text(),
			Frags: p.Frags, Ping: p.Ping, Bot: p.Bot != nil,
			Colors: p.colors(),
		})
	}

	for _, t := range r.Teams {
		m.AddTeam(quake.Team{
			Name: t.Name.text(), Frags: t.Frags, Colors: t.colors(),
		})
	}

	return m
}

func (r serverRecord) setLinks(s *quake.Server) {
	s.SpectateURL = qwurl.Spectate(r.Address)
	s.QTVURL = qwurl.QTV(r.QTV.URL)
	if s.QTVURL != "" {
		const base = "https://hub.quakeworld.nu/qtv/?address="
		s.WebQTVURL = base + url.QueryEscape(s.Address)
	}
}
