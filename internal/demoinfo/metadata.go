package demoinfo

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/osm/qwc/internal/quake"
)

var (
	datePattern = regexp.MustCompile(
		`(?:^|\D)(199[6-9]|20\d\d)[-._]?(\d\d)[-._]?(\d\d)(?:\D|$)`,
	)
	matchStamp = regexp.MustCompile(
		`(?m)^(?:matchkey: \d+-|matchdate: )` +
			`((?:199[6-9]|20\d\d)-\d{1,2}-\d{1,2})(?:[: \r\n]|$)`,
	)
	yearPattern  = regexp.MustCompile(`^((?:199[6-9]|20\d\d))[-_. ]`)
	clockPattern = regexp.MustCompile(
		`(?:^|\D)(?:\d{8}-|\d{4}-\d\d-\d\d_|\d{4}_\d+on\d+_)` +
			`((?:[01]\d|2[0-3])[0-5]\d(?:[0-5]\d)?)(?:\D|$)`,
	)
	modePattern = regexp.MustCompile(
		`(?i)(?:^|[^a-z0-9])(\d{1,2})(?:on|vs?|x)` +
			`(\d{1,2})(?:[^a-z0-9]|$)`,
	)
	mapPattern = regexp.MustCompile(`\[([a-zA-Z0-9_.-]+)\]`)
)

func recordedDate(name string) string {
	m := datePattern.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	date := m[1] + "-" + m[2] + "-" + m[3]
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return ""
	}
	return date
}

// Older servers print a matchkey with unpadded month and day.
// KTX prints a matchdate with the server's local date and time.
func matchDate(message string) string {
	m := matchStamp.FindStringSubmatch(message)
	if m == nil {
		return ""
	}
	stamp, err := time.Parse("2006-1-2", m[1])
	if err != nil {
		return ""
	}
	return stamp.Format(time.DateOnly)
}

// FileTime returns HHMM or HHMMSS when the filename includes a clock.
func FileTime(name string) string {
	m := clockPattern.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	return m[1]
}

// FileDate provides a provisional recording date before decoding.
func FileDate(name string, modified time.Time) (string, bool) {
	if date := recordedDate(name); date != "" {
		return date, false
	}
	// A timestamp alone can date the copy instead of the match.
	year := yearPattern.FindStringSubmatch(name)
	if year == nil {
		return "", false
	}
	if modified.Format("2006") == year[1] {
		return modified.Format(time.DateOnly), true
	}
	return year[1], true
}

func (s *scoreboard) finish() {
	r, d := &s.round, s.demo
	if (r.Map == "" && len(r.Players) == 0) || len(d.Rounds) >= 128 {
		return
	}
	if d.Date == "" {
		d.Date = recordedDate(s.demoName)
	}
	if r.Map == "" {
		if m := mapPattern.FindStringSubmatch(d.Filename()); m != nil {
			r.Map = strings.ToLower(m[1])
		}
	}
	even := groupTeams(r, s.teamplay)
	r.Mode = s.gameMode(even)
	switch {
	case r.Solo != nil && s.final:
		r.Tag = "Complete"
	case r.Solo != nil:
		r.Tag = "Run"
	case len(r.Players) == 0:
		r.Tag = "No scores"
	case !s.scored:
		r.Tag = "Roster"
	case s.final:
		r.Tag = "Result"
	default:
		r.Tag = "Last scores"
	}

	if len(d.Rounds) == 0 || priority(*r) >= priority(d.Preview()) {
		d.Choice = len(d.Rounds)
	}
	d.Rounds = append(d.Rounds, *r)
}

func priority(r quake.Round) int {
	switch {
	case r.Map == "cachefix":
		return -1
	case r.Tag == "Result" || r.Tag == "Complete":
		return 3
	case r.Tag == "Last scores" || r.Tag == "Run":
		return 2
	case len(r.Players) > 0:
		return 1
	}
	return 0
}

// Only label teams when the roster has two distinct, populated sides.
// Return whether equal team sizes can supply a mode missing from the name.
func groupTeams(r *quake.Round, teamplay string) bool {
	if teamplay == "0" || r.Solo != nil || len(r.Players) <= 2 {
		return false
	}
	var a, b quake.Team
	first := 0
	for _, p := range r.Players {
		if p.Team == "" {
			return false
		}
		switch {
		case a.Name == "" || strings.EqualFold(a.Name, p.Team):
			a.Name, a.Frags = p.Team, a.Frags+p.Frags
			first++
		case b.Name == "" || strings.EqualFold(b.Name, p.Team):
			b.Name, b.Frags = p.Team, b.Frags+p.Frags
		default:
			return false
		}
	}
	if b.Name == "" {
		return false
	}
	if a.Frags < b.Frags {
		a, b = b, a
	}
	r.AddTeam(a)
	r.AddTeam(b)
	return first*2 == len(r.Players)
}

func (s *scoreboard) gameMode(even bool) string {
	r := &s.round
	if r.Solo != nil {
		return "solo"
	}
	// PureCTF uses a numeric mode and can have 4on4 in the filename.
	if strings.EqualFold(s.gameDir, "ctf") ||
		strings.EqualFold(s.serverMode, "ctf") {
		return "ctf"
	}
	for _, name := range []string{s.demoName, s.demo.Filename()} {
		if m := modePattern.FindStringSubmatch(name); m != nil {
			return m[1] + "on" + m[2]
		}
	}
	n := len(r.Players)
	switch {
	case n == 0:
		return "Unknown"
	case n == 1:
		return "POV"
	case n == 2:
		return "1on1"
	case even:
		return fmt.Sprintf("%don%d", n/2, n/2)
	case len(r.Teams) == 2:
		return "team"
	case s.teamplay == "0":
		return "ffa"
	}
	return "Multiplayer"
}
