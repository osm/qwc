package launcher

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/osm/qwc/internal/quake"
)

func (l Launcher) PlayDemo(path string) error {
	if quake.DemoFormat(path) == "" {
		return fmt.Errorf("unsupported demo format")
	}
	if !filepath.IsAbs(path) || strings.ContainsAny(path, "\";$") ||
		strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return fmt.Errorf("invalid local demo path")
	}

	sent, err := sendIPC(l.fifo, "playdemo \""+path+"\"\n")
	if sent || err != nil {
		return err
	}

	if l.Client == "" {
		l.Client = "ezquake"
	}
	if splitsCommand(filepath.Base(path)) {
		return fmt.Errorf("start ezQuake first for this filename")
	}
	if splitsCommand(path) {
		return l.playFromDirectory(path)
	}
	return l.startClient(nil, "+playdemo", demoArgument(path))
}

func demoArgument(path string) string {
	if strings.Contains(path, " ") {
		return `"` + path + `"`
	}
	return path
}

// ezQuake's startup parser splits on these sequences even within quotes.
func splitsCommand(path string) bool {
	return strings.Contains(path, " +") || strings.Contains(path, " -")
}

// Pass the directory as the first inherited file (fd 3). The client can
// open the original recording without a temporary link or a second copy.
func (l Launcher) playFromDirectory(path string) error {
	if runtime.GOOS != "linux" {
		return fmt.Errorf("ezQuake cannot parse this demo directory")
	}

	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()

	name := filepath.Join("/proc/self/fd/3", filepath.Base(path))
	return l.startClient([]*os.File{dir}, "+playdemo", demoArgument(name))
}
