// Package hub translates the Hub's server, archive and KTX responses
// so callers can work with the same Quake types across all three.
package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
)

type Client struct {
	http             *http.Client
	gamesKey         string
	demoServerFilter string
}

const (
	serverEndpoint = "https://api.quake.world/v1/servers"
	gameEndpoint   = "https://ncsphkjfominimxztjip.supabase.co" +
		"/rest/v1/v1_games"
	maxBody = 8 << 20
)

func New(gamesKey string, excludedDemoServers ...string) *Client {
	return &Client{
		http: &http.Client{
			Timeout: 12 * time.Second,
			// A redirect could send the key to another host.
			CheckRedirect: func(
				*http.Request, []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
		gamesKey:         gamesKey,
		demoServerFilter: serverExclusionFilter(excludedDemoServers),
	}
}

func (c *Client) getJSON(
	ctx context.Context, endpoint string, params url.Values, dest any,
) error {
	req, err := c.jsonRequest(ctx, endpoint, params)
	if err != nil {
		return err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return requestError(req, err)
	}
	defer resp.Body.Close()

	list := endpoint == gameEndpoint || endpoint == serverEndpoint
	if err := decodeResponse(resp, list, dest); err != nil {
		return requestError(req, err)
	}
	return nil
}

func (c *Client) jsonRequest(
	ctx context.Context, endpoint string, params url.Values,
) (*http.Request, error) {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, endpoint, nil,
	)
	if err != nil {
		return nil, err
	}

	req.URL.RawQuery = params.Encode()
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "qwc")
	if endpoint == gameEndpoint && c.gamesKey != "" {
		req.Header.Set("apikey", c.gamesKey)
	}
	return req, nil
}

// A url.Error includes the full query, which can expose a player's
// search terms in screenshots or bug reports.
func requestError(req *http.Request, err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		err = urlErr.Err
	}
	return fmt.Errorf("%s: %w", req.URL.Hostname(), err)
}

func httpError(code int) error {
	return fmt.Errorf("HTTP %d %s", code, http.StatusText(code))
}

func decodeResponse(resp *http.Response, list bool, dest any) error {
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpError(resp.StatusCode)
	}

	body := io.LimitReader(resp.Body, maxBody+1)
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if len(data) > maxBody {
		return fmt.Errorf("response exceeds %d MiB", maxBody>>20)
	}

	// JSON null decodes into a nil slice and would clear the list
	// just like a successful refresh with no matches.
	if list && !bytes.HasPrefix(bytes.TrimSpace(data), []byte("[")) {
		return errors.New("expected a JSON list")
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("invalid response: %w", err)
	}
	return nil
}

// Control characters can move the terminal cursor. Raw Quake text needs
// decoding first because some digits occupy those same character codes.
func clean(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, s))
}
