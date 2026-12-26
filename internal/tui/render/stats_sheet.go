package render

import (
	"fmt"
	"math"

	"github.com/osm/qwc/internal/quake"
)

// Sheet contains the display values for one player, independent of the
// terminal size. Scrolling and rendering use the same rows.
type Sheet struct {
	efficiency string
	rows       []statRow
}

type statRow struct {
	left, right statCell
	heading     bool
}

type statCell struct {
	label, short, value string
	lg, rl              string
}

func metric(label string, value any) statCell {
	return statCell{label: label, value: fmt.Sprint(value)}
}

func pair(left, right statCell) statRow {
	return statRow{left: left, right: right}
}

func section(left, right string) statRow {
	return statRow{
		left:    statCell{label: left},
		right:   statCell{label: right},
		heading: true,
	}
}

func percent(value float64, defined bool) string {
	if !defined {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", math.Round(value))
}

func NewSheet(p quake.PlayerStats, report *quake.DemoStats) Sheet {
	eff := percent(p.Efficiency())
	rows := combatRows(p, report.Mode, eff)
	if report.Mode == "ctf" {
		rows = append(rows, ctfRows(p, report.Duration)...)
	} else {
		rows = append(rows, pickupRows(p)...)
		if report.Mode == "team" {
			rows = append(rows, weaponRows(p)...)
		}
	}

	return Sheet{efficiency: eff, rows: rows}
}

func combatRows(p quake.PlayerStats, mode, eff string) []statRow {
	rows := []statRow{
		section("Combat", "Damage"),
		pair(metric("Kills", p.Kills), metric("Given", p.DamageGiven)),
		pair(
			metric("Deaths", p.Deaths),
			metric("Taken", p.DamageTaken),
		),
		pair(metric("Efficiency", eff), metric("Self", p.SelfDamage)),
	}

	suicides := metric("Suicides", p.Suicides)
	if mode == "ctf" {
		return append(rows, statRow{left: suicides})
	}
	rows = append(
		rows, pair(suicides, metric("Per death", p.DamagePerDeath)),
	)

	if mode == "team" {
		enemy := metric("Enemy weapons", p.EnemyWeaponDamage)
		enemy.short = "EWEP"
		return append(
			rows, pair(metric("Team kills", p.TeamKills), enemy),
		)
	}
	return append(rows, statRow{left: metric("Spawn frags", p.SpawnFrags)})
}

func pickupRows(p quake.PlayerStats) []statRow {
	return []statRow{
		{}, section("Pickups", "Shooting"),
		pair(
			metric("Green armor", p.GreenArmor),
			metric("SG accuracy", percent(p.SG.Accuracy())),
		),
		pair(
			metric("Yellow armor", p.YellowArmor),
			metric("LG accuracy", percent(p.LG.Accuracy())),
		),
		pair(
			metric("Red armor", p.RedArmor),
			metric("RL direct", p.RL.Hits),
		),
		{left: metric("Megahealth", p.MegaHealth)},
	}
}

func weaponRows(p quake.PlayerStats) []statRow {
	counts := func(label string, lg, rl int) statCell {
		return statCell{
			label: label,
			lg:    fmt.Sprint(lg),
			rl:    fmt.Sprint(rl),
		}
	}

	return []statRow{
		{},
		{
			heading: true,
			left:    statCell{label: "Powerups"},
			right:   statCell{label: "Weapons", lg: "LG", rl: "RL"},
		},
		pair(
			metric("Quad", p.Quad),
			counts("Taken", p.LG.Taken, p.RL.Taken),
		),
		pair(
			metric("Pent", p.Pent),
			counts("Kills", p.LG.EnemyKills, p.RL.EnemyKills),
		),
		pair(
			metric("Ring", p.Ring),
			counts("Dropped", p.LG.Dropped, p.RL.Dropped),
		),
	}
}

func ctfRows(p quake.PlayerStats, duration float64) []statRow {
	rows := []statRow{
		{}, section("Pickups", "Powerups"),
		pair(
			metric("Green armor", p.GreenArmor),
			metric("Quad", p.Quad),
		),
		pair(
			metric("Yellow armor", p.YellowArmor),
			metric("Pent", p.Pent),
		),
		{left: metric("Red armor", p.RedArmor)},
		{left: metric("Megahealth", p.MegaHealth)},
	}
	return append(rows, flagRows(p, duration)...)
}

func flagRows(p quake.PlayerStats, duration float64) []statRow {
	runeTime := func(i int) string {
		return percent(p.RunePercentage(i, duration))
	}

	return []statRow{
		{}, section("Flags", "Rune time"),
		pair(
			metric("Picks", p.FlagPickups),
			metric("Resistance", runeTime(0)),
		),
		pair(
			metric("Caps", p.Captures),
			metric("Strength", runeTime(1)),
		),
		pair(
			metric("Defends", p.Defends),
			metric("Haste", runeTime(2)),
		),
		pair(
			metric("Returns", p.Returns),
			metric("Regen", runeTime(3)),
		),
	}
}
