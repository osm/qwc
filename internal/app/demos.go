// Package app coordinates demo storage and playback in the game client.
package app

import (
	"context"
	"errors"
	"sync"

	"github.com/osm/qwc/internal/quake"
)

type Demos struct {
	save   func(context.Context, quake.Game) (string, error)
	launch func(string) error
}

type DemoAction int

type DemoOutcome int

type DemoResult struct {
	Outcome DemoOutcome
	Path    string
	Err     error
}

// A Transfer can be run at most once. Concurrent callers wait for the same
// result, so shutdown can safely join a worker or discard queued work.
type Transfer struct {
	cancel context.CancelFunc
	run    func() DemoResult
}

const (
	Download DemoAction = iota
	Play
)

const (
	Cancelled DemoOutcome = iota
	Saved
	Played
	SaveFailed
	LaunchFailed
)

var (
	ErrNoDemo      = errors.New("no demo file for this game")
	ErrUnavailable = errors.New("local demo playback unavailable")
)

func NewDemos(
	save func(context.Context, quake.Game) (string, error),
	launch func(string) error,
) Demos {
	return Demos{save: save, launch: launch}
}

// PrepareDemo snapshots the request before it is queued. A transfer can be
// cancelled even if its worker has not started yet.
func (p *Playback) PrepareDemo(
	parent context.Context, d Demos, game quake.Game, action DemoAction,
) (*Transfer, error) {
	if game.DemoHash == "" {
		return nil, ErrNoDemo
	}
	if d.save == nil || (action == Play && d.launch == nil) {
		return nil, ErrUnavailable
	}

	ctx, cancel := context.WithCancel(parent)
	if action == Play {
		launch := d.launch
		start := func(_ context.Context, path string) error {
			return launch(path)
		}
		d.launch = p.reserve(ctx, start)
	}

	return &Transfer{
		cancel: cancel,
		run: sync.OnceValue(func() DemoResult {
			defer cancel()
			return d.run(ctx, game, action)
		}),
	}, nil
}

func (d Demos) run(
	ctx context.Context, game quake.Game, action DemoAction,
) DemoResult {
	if ctx.Err() != nil {
		return DemoResult{Outcome: Cancelled}
	}

	path, err := d.save(ctx, game)
	switch {
	case ctx.Err() != nil && (err != nil || action == Play):
		return DemoResult{Outcome: Cancelled}
	case err != nil:
		return DemoResult{Outcome: SaveFailed, Err: err}
	case action != Play:
		return DemoResult{Outcome: Saved, Path: path}
	}

	switch err := d.launch(path); err {
	case nil:
		return DemoResult{Outcome: Played}
	case errSuperseded:
		return DemoResult{Outcome: Saved, Path: path}
	case context.Canceled:
		return DemoResult{Outcome: Cancelled}
	default:
		return DemoResult{Outcome: LaunchFailed, Err: err}
	}
}

func (t *Transfer) Run() DemoResult { return t.run() }

func (t *Transfer) Cancel() { t.cancel() }

// CancelAndWait cancels queued or running work and waits for cleanup.
func (t *Transfer) CancelAndWait() {
	t.cancel()
	t.Run()
}
