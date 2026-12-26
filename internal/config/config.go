// Package config resolves flags, environment variables and file settings.
package config

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Binding records a shortcut as written in the file. The keyboard layer
// resolves the action and checks for conflicts on each screen.
type Binding struct {
	Key, Action string
	Line        int
}

type Config struct {
	Bindings   []Binding
	Refresh    time.Duration
	StartDemos bool
	Client     string
	DemoDir    string
	GamesKey   string
}

func Parse(
	flags *flag.FlagSet, args []string, defaults string,
) (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("locate qwc config: %w", err)
	}
	path := filepath.Join(home, ".config", "qwc", "qwc.conf")
	file, exists, err := readSettings(path, defaults)
	if err != nil {
		return Config{}, err
	}

	cfg, err := file.withFlags(flags, args)
	if err != nil {
		return Config{}, err
	}
	cfg.DemoDir = expandHome(cfg.DemoDir, home)
	cfg.Client = expandHome(cfg.Client, home)

	if !exists {
		if err := writeDefaults(path, defaults); err != nil {
			return Config{}, err
		}
	}
	return cfg, nil
}

func (file Config) withFlags(
	flags *flag.FlagSet, args []string,
) (Config, error) {
	cfg := Config{Bindings: file.Bindings}
	flags.DurationVar(
		&cfg.Refresh, "refresh", file.Refresh,
		"server refresh (0 = off)",
	)
	flags.BoolVar(&cfg.StartDemos, "demos", false, "start on the Demos tab")
	flags.StringVar(
		&cfg.Client, "client", "",
		"ezQuake client executable for playback and qw:// links",
	)
	flags.StringVar(
		&cfg.DemoDir, "demo-dir", "", "directory for downloaded demos",
	)

	cfg.applyEnvironment(file)
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	if !validRefresh(cfg.Refresh) {
		return Config{}, fmt.Errorf("refresh must be 0 or at least 1s")
	}
	return cfg, nil
}

// Keep personal paths out of -help by applying them after flag registration.
func (cfg *Config) applyEnvironment(file Config) {
	cfg.Client = cmp.Or(os.Getenv("QWC_CLIENT"), file.Client)
	cfg.DemoDir = cmp.Or(os.Getenv("QWC_DEMO_DIR"), file.DemoDir)
	cfg.GamesKey = cmp.Or(os.Getenv("QWC_GAMES_KEY"), file.GamesKey)
}

func validRefresh(interval time.Duration) bool {
	return interval == 0 || interval >= time.Second
}
