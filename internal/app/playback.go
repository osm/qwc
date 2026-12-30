package app

import (
	"context"
	"errors"
	"sync"
)

// Playback orders all requests to one ezQuake client. Reserve a turn when
// the user makes a choice, before any background work can be reordered.
type Playback struct {
	selectionMu sync.Mutex
	cancel      context.CancelFunc
	sendMu      sync.Mutex
}

var errSuperseded = errors.New("superseded playback request")

// Only cancel the handoff. A superseded demo can still finish downloading.
func (p *Playback) reserve(
	parent context.Context, launch func(context.Context, string) error,
) func(string) error {
	ctx, cancel := context.WithCancel(parent)
	p.selectionMu.Lock()
	if p.cancel != nil {
		p.cancel()
	}
	p.cancel = cancel
	p.selectionMu.Unlock()

	return func(target string) error {
		defer cancel()
		p.sendMu.Lock()
		defer p.sendMu.Unlock()

		if err := parent.Err(); err != nil {
			return err
		}
		if ctx.Err() != nil {
			return errSuperseded
		}
		return launch(ctx, target)
	}
}

// PrepareLink schedules a native spectate or QTV link. Browser links are
// independent of the current ezQuake session.
func (p *Playback) PrepareLink(
	ctx context.Context, link string,
	open func(context.Context, string) error,
) func() error {
	send := p.reserve(ctx, open)
	return func() error { return send(link) }
}

// PrepareLocal orders local playback with Hub downloads and live links.
func (p *Playback) PrepareLocal(
	ctx context.Context, demos Demos, path string,
) func() error {
	if demos.launch == nil {
		return func() error { return ErrUnavailable }
	}
	send := p.reserve(ctx, demos.play)
	return func() error { return send(path) }
}
