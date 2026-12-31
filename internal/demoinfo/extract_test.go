package demoinfo

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/osm/quake/demo/qwz"
	"github.com/osm/quake/packet/command/intermission"
	"github.com/osm/quake/packet/command/modellist"
	"github.com/osm/quake/packet/command/print"
	"github.com/osm/quake/packet/command/serverdata"
	"github.com/osm/quake/packet/command/serverinfo"
	"github.com/osm/quake/packet/command/stufftext"
	"github.com/osm/quake/packet/command/updatefrags"
	"github.com/osm/quake/packet/command/updateping"
	"github.com/osm/quake/packet/command/updateuserinfo"
	"github.com/osm/quake/protocol"
	"github.com/osm/quake/protocol/mvd"
)

type message interface{ Bytes() []byte }

func packet(commands ...message) []byte {
	var body []byte
	for _, cmd := range commands {
		body = append(body, cmd.Bytes()...)
	}
	return body
}

func frame(prefix, body []byte) []byte {
	buf := binary.LittleEndian.AppendUint32(prefix, uint32(len(body)))
	return append(buf, body...)
}

func TestDemoLabels(t *testing.T) {
	for raw, want := range map[string]string{
		"\x0e ParadokS":  ". ParadokS",
		"\x8e zero":      ". zero",
		"ok\x9b\x9a":     "ok98",
		"\xc3\xa1\x0e":   "C!.",
		"\x7f ]sr[ \xff": "]sr[",
	} {
		if got := label(raw); got != want {
			t.Errorf("label(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestMVD(t *testing.T) {
	var raw bytes.Buffer
	write := func(commands ...message) {
		raw.Write(frame([]byte{250, mvd.DemoAll}, packet(commands...)))
	}
	start := func(name string) {
		write(&serverdata.Command{
			IsMVD: true, ProtocolVersion: protocol.VersionQW,
			LevelName: "The Arena",
		}, &modellist.Command{
			ProtocolVersion: protocol.VersionQW,
			Models:          []string{"maps/" + name + ".bsp"},
		})
	}
	start("dm3")
	write(&serverinfo.Command{Key: "hostname", Value: "Arena"},
		&serverinfo.Command{Key: "serverdemo", Value: "20010920"},
		&updateuserinfo.Command{
			UserID: 1, UserInfo: `\name\Ada\team\blue` +
				`\topcolor\0\bottomcolor\13`,
		},
		&updateuserinfo.Command{
			UserID: 2, PlayerIndex: 1, UserInfo: `\name\Joe`,
		},
		&updateuserinfo.Command{
			PlayerIndex: 2, UserInfo: `\name\Spec\*spectator\1`,
		},
		&updatefrags.Command{Frags: 25},
		&updatefrags.Command{PlayerIndex: 1, Frags: -2},
		&updateping.Command{Ping: 30},
	)
	write(&intermission.Command{AngleSize: 1, CoordSize: 2})
	write(&updatefrags.Command{Frags: 0})
	start("dm4")
	write(&updateuserinfo.Command{UserID: 7, UserInfo: `\name\Kim`})

	var zipped bytes.Buffer
	gz := gzip.NewWriter(&zipped)
	gz.Write(raw.Bytes())
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]*bytes.Buffer{
		"match.MVD": &raw, "match.mvd.gz": &zipped,
	} {
		d, err := Extract(t.Context(), src, name)
		if err != nil || len(d.Rounds) != 2 ||
			d.Date != "2001-09-20" || d.Estimated {
			t.Fatalf("%s: %+v, %v", name, d, err)
		}
		r := d.Preview()
		if r.Mode != "1on1" || r.Map != "dm3" || r.Tag != "Result" ||
			r.Server != "Arena" || len(r.Players) != 2 {
			t.Fatalf("main round: %+v", r)
		}
		p := r.Players[0]
		if p.Name != "Ada" || p.Team != "blue" || p.Ping != 30 ||
			p.Frags != 25 || !p.Colors.Set ||
			p.Colors.Bottom != 13 {
			t.Fatalf("lost player data: %+v", p)
		}
		if r := d.Rounds[1]; len(r.Players) != 1 || r.Map != "dm4" ||
			r.Players[0].Name != "Kim" || r.Tag != "Roster" {
			t.Fatalf("second round: %+v", r)
		}
	}
}

func TestCTFMode(t *testing.T) {
	var raw bytes.Buffer
	round := func(dir string, info message) {
		body := packet(&serverdata.Command{
			IsMVD: true, ProtocolVersion: protocol.VersionQW,
			GameDirectory: dir,
		}, info, &modellist.Command{
			ProtocolVersion: protocol.VersionQW,
			Models: []string{
				"maps/e2m2.bsp", "progs/flag.mdl",
			},
		})
		raw.Write(frame([]byte{0, mvd.DemoAll}, body))
	}
	// PureCTF uses a numeric mode. KTX advertises CTF in the mode.
	round("ctf", &serverinfo.Command{Key: "mode", Value: "1"})
	round("qw", &stufftext.Command{
		String: "fullserverinfo \"\\mode\\1\\*gamedir\\CTF\"\n",
	})
	round("qw", &serverinfo.Command{Key: "mode", Value: "ctf-instagib"})
	round("qw", &serverinfo.Command{Key: "hostname", Value: "DM & CTF"})
	round("qw", &serverinfo.Command{Key: "mode", Value: "ctf"})
	raw.Write(frame([]byte{0, mvd.DemoAll}, packet(
		&serverinfo.Command{Key: "mode", Value: "4on4"},
	)))

	d, err := Extract(t.Context(), &raw, "2004_4on4_red_vs_blue_e2m2.mvd")
	want := []string{"ctf", "ctf", "ctf", "4on4", "4on4"}
	if err != nil || len(d.Rounds) != len(want) {
		t.Fatalf("rounds: %+v, %v", d.Rounds, err)
	}
	for i, r := range d.Rounds {
		if r.Mode != want[i] {
			t.Errorf("round %d: %q, want %q", i, r.Mode, want[i])
		}
	}
}

func TestQWDAndQWZ(t *testing.T) {
	info := &updateuserinfo.Command{UserID: 1, UserInfo: `\name\Ada`}
	body := packet(info, &updatefrags.Command{Frags: 42})
	header := []byte{1, 0, 0, 0, 1, 0, 0, 0}
	prefix := []byte{0, 0, 0, 0, protocol.DemoRead}
	raw := frame(prefix, append(header, body...))
	tables, err := qwzTables()
	if err != nil {
		t.Fatal(err)
	}
	compressed, err := qwz.Encode(raw, tables)
	if err != nil {
		t.Fatal(err)
	}
	for ext, data := range map[string][]byte{
		"qwd": raw, "qwz": compressed,
	} {
		name := "4v4_final[dm3]20040304." + ext
		d, err := Extract(t.Context(), bytes.NewReader(data), name)
		r := d.Preview()
		if err != nil || r.Tag != "Last scores" || r.Map != "dm3" ||
			r.Mode != "4on4" || d.Date != "2004-03-04" ||
			len(r.Players) != 1 || r.Players[0].Frags != 42 {
			t.Fatalf("%s: %+v, %v", ext, d, err)
		}
	}
}

func TestQWDMatchDates(t *testing.T) {
	for _, tc := range []struct {
		size int
		msg  string
		want string
	}{
		{40, "matchkey: 46-2007-8-23:1-59-21\n", "2007-08-23"},
		{36, "matchdate: 2008-01-06 01:23:02 CET\n", "2008-01-06"},
		{36, "matchkey: 9-2007-2-29:1-59-21\n", ""},
	} {
		raw := []byte{0, 0, 128, 63, protocol.DemoCmd}
		raw = append(raw, make([]byte, tc.size)...)
		body := packet(
			&print.Command{
				ID:     protocol.PrintChat,
				String: "matchkey: 1-2026-5-1:0-0-0",
			},
			&print.Command{ID: protocol.PrintHigh, String: tc.msg},
			&updateuserinfo.Command{
				UserID: 1, UserInfo: `\name\Ada`,
			},
		)
		raw = append(raw, 86, 228, 132, 66, protocol.DemoRead)
		raw = frame(raw, append(make([]byte, 8), body...))
		d, err := Extract(t.Context(), bytes.NewReader(raw), "demo.qwd")
		if err != nil || d.Date != tc.want {
			t.Errorf("size %d: got %q, %v", tc.size, d.Date, err)
		}
	}
}

func TestFileDate(t *testing.T) {
	stamp := time.Date(2004, 4, 28, 12, 0, 0, 0, time.UTC)
	for name, want := range map[string]string{
		"copied.qwd":                      "",
		"2003_match.qwd":                  "2003",
		"2004_1on1_115918_match.qwd":      "2004-04-28",
		"20261105-2141_4on4_match.mvd.gz": "2026-11-05",
	} {
		if got, _ := FileDate(name, stamp); got != want {
			t.Errorf("%s: got date %q, want %q", name, got, want)
		}
	}
}

func TestFileTime(t *testing.T) {
	for name, want := range map[string]string{
		"2026-11-25_2115_team-sr_vs_hx_dm3.mvd": "2115",
		"2026-11-25_2136_team-sr_vs_hx_dm2.mvd": "2136",
		"20261105-2141_dm3.mvd.gz":              "2141",
		"2004_1on1_115918_match.qwd":            "115918",
		"20261105-2400_dm3.mvd":                 "",
		"2004_1on1_1159180_match.qwd":           "",
	} {
		if got := FileTime(name); got != want {
			t.Errorf("%s: got time %q, want %q", name, got, want)
		}
	}
}

func TestNetQuake(t *testing.T) {
	start := &serverdata.Command{
		ProtocolVersion: protocol.VersionNQ, MaxClients: 1,
		SignOnMessage: "Solo run", Models: []string{"maps/e1m1.bsp"},
	}
	var raw bytes.Buffer
	raw.WriteString("-1\n")
	write := func(msg []byte) {
		buf := binary.LittleEndian.AppendUint32(nil, uint32(len(msg)))
		raw.Write(append(buf, make([]byte, 12)...))
		raw.Write(msg)
	}
	write(start.Bytes())
	write([]byte{protocol.SVCUpdateStat, 12, 4, 0, 0, 0,
		protocol.SVCKilledMonster, protocol.SVCFoundSecret})
	write([]byte{protocol.SVCCDTrack, 3, 3, protocol.SVCIntermission,
		protocol.SVCSetView, 1, 0})
	raw.WriteByte(0) // Truncated tail.
	d, err := Extract(t.Context(), &raw, "run.dem")
	r := d.Preview()
	if err != nil || d.Status != "Partial" || r.Tag != "Complete" ||
		r.Solo == nil || r.Solo.TotalMonsters != 4 ||
		r.Solo.Monsters != 1 || r.Solo.Secrets != 1 {
		t.Fatalf("%+v, %v", d, err)
	}
}

func TestInvalidAndCancelled(t *testing.T) {
	for _, name := range []string{"a.qwd", "b.mvd.gz", "c.dem", "d.qwz"} {
		_, err := Extract(t.Context(), strings.NewReader(""), name)
		if err == nil {
			t.Fatalf("accepted empty %s", name)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := Extract(ctx, strings.NewReader(""), "demo.qwd")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled scan: %v", err)
	}
}
