//go:build linux || darwin || freebsd

package launcher

import (
	"fmt"
	"io"
	"os"
	"os/user"
	"strings"

	"golang.org/x/sys/unix"
)

func clientFIFO() string {
	u, err := user.Current()
	if err != nil || u.Username == "" || strings.Contains(u.Username, "/") {
		return ""
	}
	return "/tmp/ezquake_fifo_" + u.Username
}

// ezQuake reads up to 1023 bytes from its private FIFO on each frame.
// A missing pipe or a stale pipe with no reader means we should launch it.
func sendIPC(path, command string) (bool, error) {
	if path == "" {
		return false, nil
	}
	payload := []byte(command + "\x00")
	if len(payload) > 1023 {
		return false, fmt.Errorf("ezQuake command too long")
	}

	fd, err := openClientFIFO(path)
	if err == unix.ENOENT || err == unix.ENXIO {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer unix.Close(fd)

	n, err := unix.Write(fd, payload)
	if err == unix.EPIPE {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("ezQuake IPC: %w", err)
	}
	if n != len(payload) {
		return false, io.ErrShortWrite
	}
	return true, nil
}

func privateFIFO(info *unix.Stat_t) bool {
	return info.Mode&unix.S_IFMT == unix.S_IFIFO &&
		int(info.Uid) == os.Geteuid() &&
		info.Mode&0077 == 0
}

func openClientFIFO(path string) (int, error) {
	var info unix.Stat_t
	if err := unix.Lstat(path, &info); err != nil {
		return -1, err
	}
	if !privateFIFO(&info) {
		return -1, fmt.Errorf("unsafe ezQuake pipe at %s", path)
	}

	fd, err := unix.Open(
		path,
		unix.O_WRONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC,
		0,
	)
	if err != nil {
		return -1, err
	}

	// Recheck the opened file in case the path was replaced during open.
	if err := unix.Fstat(fd, &info); err != nil {
		unix.Close(fd)
		return -1, err
	}
	if !privateFIFO(&info) {
		unix.Close(fd)
		return -1, fmt.Errorf("unsafe ezQuake pipe at %s", path)
	}

	return fd, nil
}
