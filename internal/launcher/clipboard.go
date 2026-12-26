package launcher

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// CopyText writes both the desktop clipboard and the primary selection used
// by Shift+Insert. Return false to let the terminal handle copying instead.
func CopyText(ctx context.Context, text string) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	write := func(name string, args ...string) bool {
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Env = childEnvironment(cmd)
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run() == nil
	}

	if os.Getenv("WAYLAND_DISPLAY") != "" &&
		write("wl-copy") && write("wl-copy", "--primary") {
		return true
	}

	if os.Getenv("DISPLAY") == "" {
		return false
	}
	if write("xclip", "-selection", "clipboard", "-in") &&
		write("xclip", "-selection", "primary", "-in") {
		return true
	}
	return write("xsel", "--clipboard", "--input") &&
		write("xsel", "--primary", "--input")
}
