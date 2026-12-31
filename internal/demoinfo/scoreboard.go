package demoinfo

import (
	"strconv"
	"strings"

	"github.com/osm/quake/packet/command/foundsecret"
	"github.com/osm/quake/packet/command/intermission"
	"github.com/osm/quake/packet/command/killedmonster"
	"github.com/osm/quake/packet/command/modellist"
	"github.com/osm/quake/packet/command/print"
	"github.com/osm/quake/packet/command/serverdata"
	"github.com/osm/quake/packet/command/serverinfo"
	"github.com/osm/quake/packet/command/setinfo"
	"github.com/osm/quake/packet/command/stufftext"
	"github.com/osm/quake/packet/command/updatecolors"
	"github.com/osm/quake/packet/command/updatefrags"
	"github.com/osm/quake/packet/command/updatename"
	"github.com/osm/quake/packet/command/updateping"
	"github.com/osm/quake/packet/command/updatestat"
	"github.com/osm/quake/packet/command/updateuserinfo"
	"github.com/osm/quake/packet/svc"
	"github.com/osm/quake/protocol"

	"github.com/osm/qwc/internal/quake"
)

type slot struct {
	quake.Player
	id        uint32
	spectator bool
}

type scoreboard struct {
	demo                *quake.Recording
	round               quake.Round
	slots               [256]slot
	teamplay, demoName  string
	gameDir, serverMode string
	packets, badPackets int
	scored, final       bool
}

func label(raw string) string {
	if len(raw) > 256 {
		return ""
	}
	// Each byte in a demo is a separate Quake font index, even when
	// adjacent colored glyphs happen to form a valid UTF-8 sequence.
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		if r := quake.Glyph(rune(raw[i])); r >= 0 {
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func infoFields(raw string, visit func(string, string)) {
	parts := strings.Split(strings.Trim(raw, "\\\" \r\n"), "\\")
	for i := 1; i < len(parts); i += 2 {
		visit(parts[i-1], parts[i])
	}
}

func (p *slot) set(key, value string) {
	switch key {
	case "name":
		p.Name = label(value)
	case "team":
		p.Team = label(value)
	case "spectator", "*spectator":
		p.spectator = value != "" && value != "0"
	case "topcolor", "bottomcolor":
		n, err := strconv.Atoi(value)
		if err != nil || n < 0 || n > 16 {
			return
		}
		p.Colors.Set = true
		if key == "topcolor" {
			p.Colors.Top = n
		} else {
			p.Colors.Bottom = n
		}
	}
}

func (s *scoreboard) server(key, value string) {
	switch key {
	case "hostname":
		s.round.Server = label(value)
	case "*gamedir", "gamedir":
		s.gameDir = value
	case "mode", "gametype":
		// KTX can append modifiers to the mode, e.g. ctf-instagib.
		s.serverMode, _, _ = strings.Cut(value, "-")
	case "teamplay":
		s.teamplay = value
	case "serverdemo":
		s.demoName = label(value)
	}
}

func (s *scoreboard) models(models []string) {
	if len(models) == 0 {
		return
	}
	name := strings.ToLower(label(models[0]))
	if strings.HasPrefix(name, "maps/") && strings.HasSuffix(name, ".bsp") {
		s.round.Map = strings.TrimSuffix(name[5:], ".bsp")
	}
}

func (s *scoreboard) update(data *svc.GameData) {
	changed, final := false, false
	for _, cmd := range data.Commands {
		switch q := cmd.(type) {
		case *serverdata.Command:
			s.finish()
			s.round = quake.Round{}
			s.slots = [256]slot{}
			s.scored, s.final = false, false
			s.teamplay, s.demoName = "", ""
			s.gameDir, s.serverMode = q.GameDirectory, ""
			s.round.Title = label(q.LevelName)
			if data.IsNQ {
				s.round.Title = label(q.SignOnMessage)
				s.models(q.Models)
				if q.MaxClients == 1 {
					s.round.Solo = &quake.SoloStats{}
				}
			}
		case *modellist.Command:
			if q.NumModels == 0 {
				s.models(q.Models)
			}
		case *serverinfo.Command:
			s.server(q.Key, q.Value)
		case *print.Command:
			if s.demo.Date == "" && q.ID == protocol.PrintHigh {
				s.demo.Date = matchDate(q.String)
			}
		case *stufftext.Command:
			const prefix = "fullserverinfo "
			if v, ok := strings.CutPrefix(q.String, prefix); ok {
				infoFields(v, s.server)
			}
		case *updateuserinfo.Command:
			p := &s.slots[q.PlayerIndex]
			if p.id != 0 && p.id != q.UserID || q.UserInfo == "" {
				*p = slot{}
			}
			p.id = q.UserID
			p.Name, p.Team, p.spectator = "", "", false
			infoFields(q.UserInfo, p.set)
			changed = q.UserInfo != "" || changed
		case *setinfo.Command:
			s.slots[q.PlayerIndex].set(q.Key, q.Value)
			changed = true
		case *updatename.Command:
			s.slots[q.PlayerIndex].Name = label(q.Name)
			changed = true
		case *updateping.Command:
			s.slots[q.PlayerIndex].Ping = int(q.Ping)
			changed = true
		case *updatefrags.Command:
			s.slots[q.PlayerIndex].Frags = int(q.Frags)
			changed, s.scored = true, true
		case *updatecolors.Command:
			s.slots[q.PlayerIndex].Colors = quake.Colors{
				Top:    int(q.Color >> 4),
				Bottom: int(q.Color & 15),
				Set:    true,
			}
			changed = true
		case *intermission.Command:
			final = true
		default:
			if solo := s.round.Solo; solo != nil && !s.final {
				updateSolo(solo, cmd)
			}
		}
	}
	if changed || final {
		s.capture(final)
	}
}

func updateSolo(stats *quake.SoloStats, cmd any) {
	switch q := cmd.(type) {
	case *updatestat.Command:
		switch q.Stat {
		case 11:
			stats.TotalSecrets = int(q.Value32)
		case 12:
			stats.TotalMonsters = int(q.Value32)
		case 13:
			stats.Secrets = int(q.Value32)
		case 14:
			stats.Monsters = int(q.Value32)
		}
	case *foundsecret.Command:
		stats.Secrets++
	case *killedmonster.Command:
		stats.Monsters++
	}
}

// Freeze results at intermission. If it is missing, keep the last
// populated scoreboard even if everyone disconnects before the end.
func (s *scoreboard) capture(final bool) {
	if s.final {
		return
	}
	var players []quake.Player
	for i := range 32 {
		p := &s.slots[i]
		if p.Name != "" && !p.spectator && p.Frags > -999 &&
			p.Frags <= 9999 {
			players = append(players, p.Player)
		}
	}
	if len(players) > 0 {
		s.round.Players = players
	}
	s.final = final
}
