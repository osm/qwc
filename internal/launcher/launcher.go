// Package launcher opens Hub pages and native QuakeWorld URLs.
package launcher

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/osm/qwc/internal/qwurl"
)

// Launcher opens web pages with the desktop and demos with ezQuake.
type Launcher struct {
	Client string
	fifo   string
}

func New(client string) Launcher {
	return Launcher{Client: client, fifo: clientFIFO()}
}

func (l Launcher) startClient(files []*os.File, args ...string) error {
	path, err := exec.LookPath(l.Client)
	if err != nil {
		return fmt.Errorf("cannot find ezQuake executable: %w", err)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return err
	}

	cmd := exec.Command(path, args...)
	cmd.ExtraFiles = files
	// Clients often look for their game data in the working directory.
	cmd.Dir = filepath.Dir(path)
	cmd.Env = childEnvironment(cmd)

	if err := cmd.Start(); err != nil {
		return err
	}

	// The client can outlive QW Commander.
	go cmd.Wait()
	return nil
}

func (l Launcher) Open(ctx context.Context, target string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	switch {
	case qwurl.Valid(target):
		sent, err := sendIPC(l.fifo, target)
		if sent || err != nil {
			return err
		}
		if l.Client != "" {
			return l.startClient(nil, "+qwurl", target)
		}
	case !strings.HasPrefix(target, "https://"):
		return fmt.Errorf("unsupported link")
	}

	return openDesktop(ctx, target)
}

func openDesktop(ctx context.Context, target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(ctx, "open", target)
	case "windows":
		cmd = exec.CommandContext(
			ctx, "rundll32", "url.dll,FileProtocolHandler", target,
		)
	default:
		cmd = exec.CommandContext(ctx, "xdg-open", target)
	}

	cmd.Env = childEnvironment(cmd)
	return cmd.Run()
}

// Keep qwc settings local, including any key supplied by the environment.
// Read the environment after setting Dir so the client gets the right PWD.
func childEnvironment(cmd *exec.Cmd) []string {
	return slices.DeleteFunc(cmd.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return strings.HasPrefix(strings.ToUpper(name), "QWC_")
	})
}
