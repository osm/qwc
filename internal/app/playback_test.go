package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/osm/qwc/internal/quake"
)

func TestNewLinkCancelsBusyHandler(t *testing.T) {
	var playback Playback
	started := make(chan struct{})
	first := playback.PrepareLink(t.Context(), "first", func(
		ctx context.Context, _ string,
	) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})

	done := make(chan error, 1)
	go func() { done <- first() }()
	<-started

	second := playback.PrepareLink(t.Context(), "second", acceptLink)
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("previous handler returned %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("previous handler was still running")
	}

	if err := second(); err != nil {
		t.Fatal(err)
	}
}

func acceptLink(context.Context, string) error { return nil }

func TestLocalPlaybackSupersedesHubDemo(t *testing.T) {
	var playback Playback
	var played string
	d := NewDemos(func(context.Context, quake.Game) (string, error) {
		return "saved.mvd.gz", nil
	}, func(path string) error {
		played = path
		return nil
	})
	transfer, err := playback.PrepareDemo(t.Context(), d, game, Play)
	if err != nil {
		t.Fatal(err)
	}
	play := playback.PrepareLocal(t.Context(), d, "local.qwd")
	if err := play(); err != nil {
		t.Fatal(err)
	}
	got := transfer.Run()
	if got.Outcome != Saved || played != "local.qwd" {
		t.Fatalf("transfer = %+v, played %q", got, played)
	}
}

func TestServerRequestDuringSave(t *testing.T) {
	var playback Playback
	save := func(ctx context.Context, _ quake.Game) (string, error) {
		send := playback.PrepareLink(t.Context(), "server", acceptLink)
		if err := send(); err != nil {
			t.Fatal(err)
		}
		return "saved.mvd.gz", ctx.Err()
	}
	d := NewDemos(save, func(string) error {
		t.Fatal("started a superseded demo")
		return nil
	})

	transfer, err := playback.PrepareDemo(t.Context(), d, game, Play)
	if err != nil {
		t.Fatal(err)
	}

	want := DemoResult{Outcome: Saved, Path: "saved.mvd.gz"}
	if got := transfer.Run(); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDownloadLeavesPlaybackAlone(t *testing.T) {
	var playback Playback
	send := playback.PrepareLink(t.Context(), "server", acceptLink)
	d := NewDemos(func(context.Context, quake.Game) (string, error) {
		return "saved.mvd.gz", nil
	}, nil)

	transfer, err := playback.PrepareDemo(t.Context(), d, game, Download)
	if err != nil {
		t.Fatal(err)
	}
	if got := transfer.Run(); got.Outcome != Saved {
		t.Fatal(got)
	}

	if err := send(); err != nil {
		t.Fatalf("download interrupted server request: %v", err)
	}
}
