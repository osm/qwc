package app

import (
	"context"
	"errors"
	"testing"

	"github.com/osm/qwc/internal/quake"
)

var game = quake.Game{ID: 42, DemoHash: "demo"}

func TestDemoActions(t *testing.T) {
	failure := errors.New("failed")
	for _, tc := range []struct {
		name               string
		action             DemoAction
		saveErr, launchErr error
		want               DemoResult
	}{
		{
			"download", Download, nil, nil,
			DemoResult{Outcome: Saved, Path: "game.mvd.gz"},
		},
		{"play", Play, nil, nil, DemoResult{Outcome: Played}},
		{
			"save error", Play, failure, nil,
			DemoResult{Outcome: SaveFailed, Err: failure},
		},
		{
			"launch error", Play, nil, failure,
			DemoResult{Outcome: LaunchFailed, Err: failure},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var saves, launches int
			d := Demos{
				save: func(
					_ context.Context, g quake.Game,
				) (string, error) {
					saves++
					if g.ID != game.ID {
						t.Fatalf("wrong game %d", g.ID)
					}
					return "game.mvd.gz", tc.saveErr
				},
				launch: func(path string) error {
					launches++
					if path != "game.mvd.gz" {
						t.Fatalf("wrong path %q", path)
					}
					return tc.launchErr
				},
			}

			var playback Playback
			transfer, err := playback.PrepareDemo(
				t.Context(), d, game, tc.action,
			)
			if err != nil {
				t.Fatal(err)
			}

			got := transfer.Run()
			transfer.CancelAndWait()
			if got != tc.want || transfer.Run() != got {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}

			wantLaunches := 0
			if tc.action == Play && tc.saveErr == nil {
				wantLaunches = 1
			}
			if saves != 1 || launches != wantLaunches {
				t.Fatalf(
					"%d saves and %d launches", saves,
					launches,
				)
			}
		})
	}
}

func TestCancelAfterSaving(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	d := Demos{
		save: func(context.Context, quake.Game) (string, error) {
			cancel()
			return "saved.mvd.gz", nil
		},
		launch: func(string) error {
			t.Fatal("launched after cancellation")
			return nil
		},
	}

	var playback Playback
	transfer, err := playback.PrepareDemo(ctx, d, game, Play)
	if err != nil {
		t.Fatal(err)
	}

	if got := transfer.Run(); got.Outcome != Cancelled {
		t.Errorf("got %+v", got)
	}
}
