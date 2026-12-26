package quake

import "testing"

func TestPlayerPercentages(t *testing.T) {
	player := PlayerStats{Kills: 2, Deaths: 1, RuneSeconds: [4]float64{90}}
	if got, ok := player.Efficiency(); !ok || got != 200.0/3 {
		t.Errorf("unrounded efficiency = %g, %t", got, ok)
	}
	if got, ok := (WeaponStats{
		Hits:    17,
		Attacks: 40,
	}).Accuracy(); !ok ||
		got != 42.5 {
		t.Errorf("accuracy = %g, %t", got, ok)
	}
	if got, ok := player.RunePercentage(0, 600); !ok || got != 15 {
		t.Errorf("rune time = %g, %t", got, ok)
	}

	if got, ok := (PlayerStats{Deaths: 1}).Efficiency(); !ok || got != 0 {
		t.Errorf("zero efficiency = %g, %t", got, ok)
	}
	if _, ok := (PlayerStats{}).Efficiency(); ok {
		t.Error("no kills or deaths should give undefined efficiency")
	}
	if _, ok := (WeaponStats{}).Accuracy(); ok {
		t.Error("no shots should give undefined accuracy")
	}
	if _, ok := player.RunePercentage(0, 0); ok {
		t.Error("zero duration should give undefined rune time")
	}
}
