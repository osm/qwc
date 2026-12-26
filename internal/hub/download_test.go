package hub

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestDownloadDemo(t *testing.T) {
	hash := strings.Repeat("a", 64)
	const name = "20261222-1230_4on4_blue_vs_red[dm3].mvd.gz"
	const body = "\x1f\x8b\x08compressed bytes"

	check := func(req *http.Request) {
		url := "https://d.quake.world/aaa/" + hash + ".mvd.gz"
		if req.URL.String() != url ||
			req.Header.Get("apikey") != "" ||
			req.Header.Get("Accept-Encoding") != "identity" {
			t.Errorf("request %s %v", req.URL, req.Header)
		}
	}

	for _, headers := range []http.Header{
		{"Content-Disposition": {`attachment;filename="` + name + `"`}},
		{"X-Amz-Meta-Filename": {name}},
	} {
		c := fixtureWithHeaders(200, body, headers, check)
		var out bytes.Buffer
		got, err := c.DownloadDemo(t.Context(), hash, &out)
		if err != nil || got != name || out.String() != body {
			t.Fatalf("got %q, bytes %q, err=%v", got, &out, err)
		}
	}
}

func TestInvalidDemoDownload(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for _, c := range []*Client{
		fixture(404, "not found", nil), fixture(200, "", nil),
	} {
		if _, err := c.DownloadDemo(
			t.Context(), hash, io.Discard,
		); err == nil {
			t.Error("accepted an invalid download")
		}
	}

	noRequest := fixture(
		200, "",
		func(*http.Request) { t.Fatal("request for bad hash") },
	)
	if _, err := noRequest.DownloadDemo(
		t.Context(), "../bad", io.Discard,
	); err == nil {
		t.Fatal("accepted bad hash")
	}
}
