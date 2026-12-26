package launcher

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestOpen(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses a stand-in xdg-open")
	}

	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("QWC_GAMES_KEY", "test-key")
	t.Setenv("CAPTURE", dir)

	for _, name := range []string{"xdg-open", "test client"} {
		const script = `#!/bin/sh
test -z "$QWC_GAMES_KEY" || exit 1
printf '%s\n' "$@" > "$CAPTURE/${0##*/}.args"
`
		if err := os.WriteFile(
			filepath.Join(dir, name), []byte(script), 0700,
		); err != nil {
			t.Fatal(err)
		}
	}

	const native = "qw://7@relay.example:28000/qtvplay"
	const spectate = "qw://arena.example:27500/spectate"
	const web = "https://hub.quakeworld.nu/qtv/?address=example%3A27500"
	for _, test := range []struct {
		client, target, program, args string
	}{
		{"", native, "xdg-open", native + "\n"},
		{"test client", web, "xdg-open", web + "\n"},
		{
			"test client", native, "test client",
			"+qwurl\n" + native + "\n",
		},
		{"", spectate, "xdg-open", spectate + "\n"},
		{
			"test client", spectate, "test client",
			"+qwurl\n" + spectate + "\n",
		},
	} {
		l := Launcher{Client: test.client}
		if err := l.Open(t.Context(), test.target); err != nil {
			t.Fatal(err)
		}
		checkClientArgs(
			t, filepath.Join(dir, test.program+".args"),
			test.args,
		)
	}
}

func TestLocalClientPlayback(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses a stand-in POSIX client")
	}

	dir := filepath.Join(t.TempDir(), "client")
	t.Setenv("CAPTURE", dir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	client := filepath.Join(dir, "ezq")
	const script = `#!/bin/sh
printf '%s\n' "$PWD" "$@" > "$CAPTURE/capture"
`
	if err := os.WriteFile(client, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}

	capture := filepath.Join(dir, "capture")
	const demo = "/demos/20261222-1230_4on4_blue_vs_red[dm3].mvd.gz"
	l := Launcher{Client: client}
	want := dir + "\n+playdemo\n" + demo + "\n"
	if err := l.PlayDemo(demo); err != nil {
		t.Fatal(err)
	}
	checkClientArgs(t, capture, want)
}

func checkClientArgs(t *testing.T, capture, want string) {
	t.Helper()
	// Native client startup returns before the child exits.
	deadline := time.Now().Add(2 * time.Second)
	for {
		got, err := os.ReadFile(capture)
		if err == nil && string(got) == want {
			break
		}

		if time.Now().After(deadline) {
			t.Fatalf(
				"%s got %q, want %q, %v", capture, got, want,
				err,
			)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestPlaybackInSpacedDirectory(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses a stand-in Linux client")
	}

	dir := t.TempDir()
	client := filepath.Join(dir, "ezq")
	capture := filepath.Join(dir, "capture")
	t.Setenv("CAPTURE", capture)

	const script = `#!/bin/sh
test "$1" = "+playdemo" || exit 1
case "$2" in *" -"*|*" +"*) exit 1 ;; esac
/bin/cat "$2" > "$CAPTURE"
`
	if err := os.WriteFile(client, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}

	l := Launcher{Client: client}
	for _, folder := range []string{"Quake - Demos", "Quake + Demos"} {
		path := filepath.Join(dir, folder, "game.mvd.gz")
		if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(folder), 0600); err != nil {
			t.Fatal(err)
		}

		if err := l.PlayDemo(path); err != nil {
			t.Fatal(err)
		}
		checkClientArgs(t, capture, folder)
	}
}
