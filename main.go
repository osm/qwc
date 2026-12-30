package main

import (
	"cmp"
	"context"
	_ "embed"
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/osm/qwc/internal/app"
	"github.com/osm/qwc/internal/config"
	"github.com/osm/qwc/internal/demo"
	"github.com/osm/qwc/internal/hub"
	"github.com/osm/qwc/internal/launcher"
	"github.com/osm/qwc/internal/tui"
	"github.com/osm/qwc/internal/tui/keys"
)

//go:embed qwc.conf
var defaultConfig string

func main() {
	cfg, err := config.Parse(flag.CommandLine, os.Args[1:], defaultConfig)
	if err != nil {
		fmt.Fprintln(os.Stderr, "qwc:", err)
		os.Exit(2)
	}

	if err := run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "qwc:", err)
		os.Exit(1)
	}
}

func run(cfg config.Config, options ...tea.ProgramOption) error {
	bindings, err := keys.New(cfg.Bindings)
	if err != nil {
		return err
	}

	client := hub.New(cfg.GamesKey, cfg.ExcludedDemoServers...)
	links := launcher.New(cfg.Client)
	demos := demo.Store{Dir: cfg.DemoDir, Download: client.DownloadDemo}
	library := demo.Library{Dir: cmp.Or(cfg.LocalDemoDir, cfg.DemoDir)}
	home, _ := os.UserHomeDir()

	model := tui.New(context.Background(), client, tui.Options{
		Home:       home,
		Bindings:   bindings,
		Refresh:    cfg.Refresh,
		StartDemos: cfg.StartDemos,
		StartLocal: cfg.StartLocal,
		ScanLocal:  library.Scan,
		OpenURL:    links.Open,
		CopyText:   launcher.CopyText,
		Demos:      app.NewDemos(demos.Save, links.PlayDemo),
	})
	defer model.Shutdown()

	_, err = tea.NewProgram(model, options...).Run()
	return err
}
