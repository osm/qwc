package hub

import (
	"strings"
	"testing"

	"github.com/osm/qwc/internal/quake"
)

func TestServerQuakeText(t *testing.T) {
	const data = `
  [
    {
      "address": "15.220.152.43:27500",
      "info": {
        "hostname": "Hamburg KTX Server #1 (òó vs. mix)\u0087",
        "map": "äí³",
        "mode": "´on´",
        "status": "\u0093\u0092 min left",
        "matchtag": "\u0010íéø\u0011"
      },
      "players": [
        {
          "name": {"ascii": "jOn", "unicode": "jÏn"},
          "team": {"ascii": "rs", "unicode": "òó"}
        },
        {"name": {"unicode": "ok\u001b\u001a"}, "team": {"unicode": "íéø"}}
      ],
      "teams": [{"name": {"unicode": "òó"}}, {"name": {"ascii": "mix"}}]
    }
  ]
`

	servers, err := fixture(200, data, nil).Servers(t.Context(), false)
	if err != nil || len(servers) != 1 {
		t.Fatalf("servers = %+v, %v", servers, err)
	}

	s := servers[0]
	if s.Name != "Hamburg KTX Server #1 (rs vs. mix)" ||
		s.Address != "15.220.152.43:27500" {
		t.Fatalf("server = %q at %q", s.Name, s.Address)
	}
	if s.Map != "dm3" ||
		s.Mode != "4on4" ||
		s.Status != "10 min left" ||
		s.Tag != "[mix]" {
		t.Errorf("info = %+v", s)
	}

	if s.Players[0].Name != "jOn" ||
		s.Players[1].Name != "ok98" ||
		s.Teams[0].Name != "rs" ||
		s.Players[1].Team != "mix" {
		t.Errorf("roster = %+v", s.Match)
	}
}

func TestQuakeGlyphs(t *testing.T) {
	for r := rune(' '); r <= '~'; r++ {
		if quake.Glyph(r) != r || quake.Glyph(r|128) != r {
			t.Errorf(
				"plain and colored glyphs should both read %q",
				r,
			)
		}
	}

	for _, tc := range []struct{ raw, want string }{
		{"\u0010MUSEUM QUAKE\u0011", "[MUSEUM QUAKE]"},
		{
			"\u0090\u0012\u0013\u0014\u0015\u0016" +
				"\u0097\u0098\u0099\u009a\u009b\u0091",
			"[0123456789]",
		},
		{"\u001d\u009e\u001f\u0080\u0081\u0082\u0083", "<->(=)+"},
		{"a\u001cb\u009cc", "a.b.c"},
		{"\u0087\n地図\u200b\r\u0087", "地図"},
		{" \u0087 ", ""},
	} {
		if got := decodeQuakeText(tc.raw); got != tc.want {
			t.Errorf("%q => %q, want %q", tc.raw, got, tc.want)
		}
	}

	var glyphs strings.Builder
	for i := range 256 {
		glyphs.WriteRune(rune(i))
	}
	if got := decodeQuakeText(glyphs.String()); clean(got) != got {
		t.Errorf("unsafe output %q", got)
	}
}

func TestAlreadyTranslatedText(t *testing.T) {
	name := quakeText{ASCII: "Jönköping", Unicode: "other"}
	if got := name.text(); got != name.ASCII {
		t.Errorf("translated text changed to %q", got)
	}
	if got := archiveName("Áda\u001c地図"); got != "Ada•地図" {
		t.Errorf("KTX name = %q", got)
	}
}
