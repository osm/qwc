//go:build linux || darwin || freebsd

package launcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestRunningClient(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ezquake_fifo")
	if err := unix.Mkfifo(path, 0600); err != nil {
		t.Fatal(err)
	}

	fd, err := unix.Open(
		path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)

	l := Launcher{Client: "/no/such/client", fifo: path}
	const compressed = "/recorded games/Quake - Demos/" +
		"20261222-1230_4on4_blue_vs_red[dm3].mvd.gz"
	if err := l.PlayDemo(compressed); err != nil {
		t.Fatal(err)
	}
	checkCommand(t, fd, "playdemo \""+compressed+"\"\n\x00")

	for _, path := range []string{
		"/demos/a.mvd", "/demos/b.QWD", "/demos/c.dem.gz",
		"/demos/game - dm3.qwz",
	} {
		if err := l.PlayDemo(path); err != nil {
			t.Fatal(err)
		}
		checkCommand(t, fd, "playdemo \""+path+"\"\n\x00")
	}

	for _, target := range []string{
		"qw://1@relay.example:28000/qtvplay",
		"qw://arena.example:27500/spectate",
	} {
		if err := l.Open(t.Context(), target); err != nil {
			t.Fatal(err)
		}
		checkCommand(t, fd, target+"\x00")
	}

	for _, path := range []string{
		"relative.mvd.gz", "/tmp/demo.zip", "/tmp/bad;cmd.mvd.gz",
		"/tmp/bad\ncmd.mvd.gz",
		"/tmp/" + strings.Repeat("x", 1024) + ".mvd.gz",
	} {
		if err := l.PlayDemo(path); err == nil {
			t.Errorf("accepted invalid demo path %q", path)
		}
	}

	for _, target := range []string{
		"qw://1@server;cmd:28000/qtvplay",
		"qw://server;cmd:27500/spectate",
		"qw://arena:0/spectate", "qw://relay:28000/qtvplay",
		"qw://stream@relay:28000/qtvplay",
		"qw://server:27500/join/spectate", "qw:///spectate",
	} {
		if err := l.Open(t.Context(), target); err == nil {
			t.Errorf("accepted invalid native URL %q", target)
		}
	}
}

func checkCommand(t *testing.T, fd int, want string) {
	t.Helper()
	var data [1024]byte
	n, err := unix.Read(fd, data[:])
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data[:n]); got != want {
		t.Errorf("received %q, want %q", got, want)
	}
}

func TestNoRunningClient(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe")
	for _, stale := range []bool{false, true} {
		if stale {
			if err := unix.Mkfifo(path, 0600); err != nil {
				t.Fatal(err)
			}
		}

		if sent, err := sendIPC(path, "demo"); sent || err != nil {
			t.Fatalf(
				"fallback for stale=%v: %v, %v",
				stale, sent, err,
			)
		}
	}
}

func TestUnsafePipe(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "regular")
	link := filepath.Join(dir, "linked")
	fifo := filepath.Join(dir, "fifo")
	if err := os.WriteFile(file, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fifo, link); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(fifo, 0644); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{file, link, fifo} {
		if sent, err := sendIPC(path, "demo"); sent || err == nil {
			t.Errorf("accepted unsafe pipe %s", path)
		}
	}

	if data, err := os.ReadFile(file); err != nil ||
		string(data) != "original" {
		t.Fatal("modified regular file")
	}
}
