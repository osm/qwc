package hub

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/osm/qwc/internal/quake"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func fixture(status int, data string, check func(*http.Request)) *Client {
	return fixtureWithHeaders(status, data, nil, check)
}

func fixtureWithHeaders(
	status int, data string, headers http.Header, check func(*http.Request),
) *Client {
	c := New("anonymous")
	c.http.Transport = roundTrip(func(
		req *http.Request,
	) (*http.Response, error) {
		if check != nil {
			check(req)
		}
		return &http.Response{
			StatusCode: status,
			Header:     headers,
			Body:       io.NopCloser(strings.NewReader(data)),
		}, nil
	})
	return c
}

func TestServers(t *testing.T) {
	const data = `
  [
    {
      "address": "192.0.2.1:27500",
      "player_mode": "1on1",
      "game_mod": "lgc",
      "player_limit": 2,
      "total_spectator_count": 4,
      "spectator_limit": 2,
      "spectators": [{}],
      "info": {"hostname": "Arena\u0087", "map": "dm4", "status": "Standby"},
      "players": [
        {
          "name": {"ascii": "Ada"},
          "team": {"ascii": "red"},
          "ping": 16,
          "frags": 12,
          "bot": null
        },
        {"name": {"ascii": "Bot\n\u001b]0;title\u0007"}, "bot": {"skill": 0}}
      ],
      "teams": [{"name": {"ascii": "red"}, "frags": 12}],
      "qtv_stream": {"url": "1@tv.example:28000"}
    }
  ]
`

	c := fixture(200, data, func(req *http.Request) {
		checkServersRequest(t, req)
	})

	rows, err := c.Servers(t.Context(), false)
	if err != nil || len(rows) != 1 {
		t.Fatalf("servers = %v, %v", rows, err)
	}

	s := rows[0]
	if s.Name != "Arena" ||
		s.Mode != "lgc" ||
		s.Map != "dm4" ||
		s.Capacity != 2 ||
		s.PlayerMode != "1on1" ||
		!s.HasBots() {
		t.Fatalf("server = %+v", s)
	}

	if len(s.Players) != 2 ||
		!s.Players[1].Bot ||
		strings.ContainsAny(s.Players[1].Name, "\x1b\n\a") ||
		s.Players[0].Ping != 16 ||
		s.Teams[0].Name != "red" {
		t.Errorf("roster = %+v", s.Match)
	}

	const web = "https://hub.quakeworld.nu/qtv/?address=192.0.2.1%3A27500"
	if s.WebQTVURL != web {
		t.Errorf("link = %s", s.WebQTVURL)
	}
	if s.QTVURL != "qw://1@tv.example:28000/qtvplay" {
		t.Errorf("QTV = %q", s.QTVURL)
	}
	if s.SpectateURL != "qw://192.0.2.1:27500/spectate" {
		t.Errorf("spectate = %q", s.SpectateURL)
	}
}

func checkServersRequest(t *testing.T, req *http.Request) {
	t.Helper()
	if req.URL.Hostname() != "api.quake.world" ||
		req.URL.Path != "/v1/servers" ||
		req.Method != "GET" {
		t.Errorf("unexpected request %s %s", req.Method, req.URL)
	}

	if req.URL.Query().Get("server_type") != "game" ||
		req.URL.Query().Get("min_players") != "1" ||
		req.Header.Get("apikey") != "" {
		t.Errorf(
			"wrong query or headers %v %v", req.URL.Query(),
			req.Header,
		)
	}
}

func TestSpectateWithoutQTV(t *testing.T) {
	for _, address := range []string{
		"arena.example:27500", "[2001:db8::1]:27500",
	} {
		s := serverRecord{Address: address}.server()
		if s.SpectateURL != "qw://"+address+"/spectate" ||
			s.QTVURL != "" {
			t.Errorf(
				"unexpected spectate/qtv links for %q: %+v",
				address, s,
			)
		}
	}

	for _, address := range []string{
		"", "host", "host:0", "host:65536", "host:27500/join",
		"host;command:27500", "host\n:27500",
	} {
		if s := (serverRecord{
			Address: address,
		}).server(); s.SpectateURL != "" {
			t.Errorf("unexpected spectate link %q", s.SpectateURL)
		}
	}
}

func TestQTVAvailability(t *testing.T) {
	c := fixture(200, `
  [
    {
      "address": "example:27500",
      "qtv_stream": {"url": "3@[2001:db8::1]:28000"}
    },
    {"address": "disabled:27500"},
    {"address": "bad:27500", "qtv_stream": {"url": "1@proxy:28000/extra"}},
    {"address": "bad:27500", "qtv_stream": {"url": "1@proxy;command:28000"}},
    {
      "address": "example:27500",
      "qtv_stream": {"url": "not-a-channel@proxy:28000"}
    }
  ]
`, nil)

	rows, err := c.Servers(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}

	if rows[0].QTVURL != "qw://3@[2001:db8::1]:28000/qtvplay" ||
		rows[0].WebQTVURL == "" {
		t.Errorf("missing QTV links for IPv6 relay: %+v", rows[0])
	}
	for _, s := range rows[1:] {
		if s.QTVURL != "" || s.WebQTVURL != "" {
			t.Errorf("unexpected launch options for %q", s.Address)
		}
	}
}

func TestAllServers(t *testing.T) {
	const data = `[{"address":"example:27500","qtv_stream":null}]`
	c := fixture(200, data, func(req *http.Request) {
		if req.URL.Query().Has("min_players") {
			t.Error("empty servers excluded")
		}
	})

	rows, err := c.Servers(t.Context(), true)
	if err != nil ||
		len(rows) != 1 ||
		rows[0].Name != "example:27500" ||
		rows[0].WebQTVURL != "" {
		t.Fatalf("empty server = %v, %v", rows, err)
	}
}

func TestGames(t *testing.T) {
	hash := strings.Repeat("a", 64)
	data := `
  [
    {
      "id": 42,
      "timestamp": "2026-03-02T10:20:00+00:00",
      "mode": "2on2",
      "map": "dm4",
      "teams": [{"name": "red", "frags": 70, "color": [4, 4]}],
      "players": [
        {
          "name": "Ada",
          "team": "red",
          "frags": 20,
          "ping": 12,
          "color": [12, 4],
          "is_bot": false
        }
      ],
      "server_hostname": "Match server",
      "matchtag": null,
      "demo_sha256": "` + hash + `"
    }
  ]
`

	c := fixture(200, data, func(req *http.Request) {
		checkGamesRequest(t, req)
	})

	filter := quake.GameFilter{
		Players:     []string{"ada", "x'y"},
		Teams:       []string{"RED", "blue"},
		Mode:        "2ON2",
		Map:         "DM4",
		Tag:         "mix",
		Server:      "a&b",
		ExcludeBots: true,
	}
	filter.Before = &quake.GameCursor{
		Time: time.Date(2026, 3, 2, 10, 20, 0, 0, time.UTC),
		ID:   43,
	}

	games, err := c.Games(t.Context(), filter, 51)
	if err != nil || len(games) != 1 {
		t.Fatalf("games = %v, %v", games, err)
	}

	g := games[0]
	shirt := quake.Colors{Top: 12, Bottom: 4, Set: true}
	team := quake.Colors{Top: 4, Bottom: 4, Set: true}
	if g.ID != 42 ||
		!g.Time.Equal(time.Date(2026, 3, 2, 10, 20, 0, 0, time.UTC)) ||
		g.Server != "Match server" ||
		g.Teams[0].Frags != 70 ||
		g.Teams[0].Colors != team ||
		g.Players[0].Colors != shirt ||
		g.Players[0].Team != "red" {
		t.Errorf("game = %+v", g)
	}

	if g.HubURL != "https://hub.quakeworld.nu/games/?gameId=42" ||
		g.DemoHash != hash {
		t.Errorf("links = %q, %q", g.HubURL, g.DemoHash)
	}
}

func TestDemoServerExclusions(t *testing.T) {
	c := New("anonymous", "shaker", "NAQW", "Arena (EU), #1")
	const exclude = "(server_hostname.is.null," +
		`server_hostname.not.imatch."shaker|NAQW|Arena \\(EU\\), #1")`
	f := quake.GameFilter{Server: "Arena", ExcludeBots: true}
	c.http = fixture(200, "[]", func(req *http.Request) {
		q := req.URL.Query()
		if req.URL.Path != "/rest/v1/v1_games" {
			if q.Has("or") {
				t.Error("exclusions changed live servers")
			}
			return
		}
		want := []string{exclude}
		if f.Before != nil {
			want = []string{beforeFilter(*f.Before), exclude}
		}
		if !slices.Equal(q["or"], want) ||
			q.Get("server_hostname") != "ilike.*Arena*" ||
			q.Get("limit") != "51" {
			t.Fatalf("unexpected demo filters: %v", q)
		}
	}).http
	for _, cursor := range []*quake.GameCursor{nil, {ID: 42}} {
		f.Before = cursor
		if _, err := c.Games(t.Context(), f, 51); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.Servers(t.Context(), true); err != nil {
		t.Fatal(err)
	}
}

func TestGamesWithoutKey(t *testing.T) {
	c := New("")
	c.http.Transport = roundTrip(func(
		req *http.Request,
	) (*http.Response, error) {
		if req.Header.Values("apikey") != nil {
			t.Error("unexpected games key")
		}
		if req.URL.Query().Has("or") {
			t.Error("unexpected demo server exclusions")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("[]")),
		}, nil
	})

	if _, err := c.Games(t.Context(), quake.GameFilter{}, 1); err != nil {
		t.Fatal(err)
	}
}

func checkGamesRequest(t *testing.T, req *http.Request) {
	t.Helper()
	if req.URL.Path != "/rest/v1/v1_games" ||
		req.Header.Get("apikey") != "anonymous" {
		t.Errorf("games request = %s, %v", req.URL, req.Header)
	}

	const before = "(timestamp.lt.2026-03-02T10:20:00Z," +
		"and(timestamp.eq.2026-03-02T10:20:00Z,id.lt.43))"
	for k, want := range map[string]string{
		"order": "timestamp.desc,id.desc", "limit": "51",
		"or":              before,
		"players":         `not.cs.[{"is_bot":true}]`,
		"mode":            "eq.2on2",
		"map":             "eq.dm4",
		"server_hostname": "ilike.*a&b*",
		"matchtag":        "ilike.*mix*",
		"team_names":      `cs.{"red","blue"}`,
		"players_fts":     "fts.'ada' & 'x''y'",
	} {
		if got := req.URL.Query().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}

func TestInvalidDemoHashes(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for _, bad := range []string{"", "x", "../" + hash} {
		if (gameRecord{Demo: bad}).game().DemoHash != "" {
			t.Errorf("invalid demo accepted: %q", bad)
		}
	}
}

func TestRequestErrors(t *testing.T) {
	for _, test := range []struct {
		status     int
		data, want string
	}{
		{503, "unavailable", "HTTP 503"},
		{200, "null", "expected a JSON list"},
		{200, "[{}] garbage", "invalid response"},
		{200, strings.Repeat("x", maxBody+1), "exceeds"},
	} {
		_, err := fixture(test.status, test.data, nil).Servers(
			t.Context(), false,
		)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("expected %q in %v", test.want, err)
		}
	}
}

func TestCancellation(t *testing.T) {
	c := New("")
	c.http.Transport = roundTrip(func(
		req *http.Request,
	) (*http.Response, error) {
		return nil, req.Context().Err()
	})

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := c.Servers(ctx, false)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v", err)
	}
}

func TestLiveColors(t *testing.T) {
	const data = `[{
		"players": [
			{"team":{"ascii":"gg"},"top_color":12,"bottom_color":4},
			{"team":{"ascii":"xx"},"top_color":0,"bottom_color":16,
			 "frags":4},
			{"team":{"ascii":"xx"},"bottom_color":11,"frags":5},
			{"top_color":-1,"bottom_color":17},
			{"top_color":null}
		],
		"teams": [
			{"name":{"ascii":"gg"},"top_color":13,"bottom_color":2},
			{"name":{"ascii":"xx"}}
		]
	}]`
	c := fixture(200, data, nil)
	servers, err := c.Servers(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	s := servers[0]
	for i, want := range []quake.Colors{
		{Top: 12, Bottom: 4, Set: true},
		{Top: 0, Bottom: 16, Set: true},
		{Top: 11, Bottom: 11, Set: true},
		{}, {},
	} {
		if got := s.Players[i].Colors; got != want {
			t.Errorf("player %d colors %v, want %v", i, got, want)
		}
	}
	blue := quake.Colors{Top: 13, Bottom: 2, Set: true}
	if s.TeamColors(s.Players[0]) != blue {
		t.Error("team labels should use the reported team colors")
	}
	if s.Teams[1].Colors != s.Players[2].Colors {
		t.Error("missing team colors should follow the leading player")
	}
}
