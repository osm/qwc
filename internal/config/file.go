package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A partial config should inherit the same defaults as a fresh installation.
func readSettings(path, defaults string) (Config, bool, error) {
	var cfg Config
	if err := cfg.read(strings.NewReader(defaults)); err != nil {
		return cfg, false, fmt.Errorf("built-in config: %w", err)
	}

	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return cfg, false, nil
	}
	if err != nil {
		return cfg, false, err
	}
	defer f.Close()

	if err := cfg.read(f); err != nil {
		return cfg, true, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, true, nil
}

// Split only once so paths can contain spaces and literal # characters
// without shell quoting.
func (cfg *Config) read(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}

		i := strings.IndexAny(text, " \t")
		if i < 0 {
			return fmt.Errorf(
				"line %d: expected a setting and a value",
				line,
			)
		}
		key, value := text[:i], strings.TrimSpace(text[i:])
		if key != "bind" && strings.HasPrefix(value, "=") {
			return fmt.Errorf(
				"line %d: use whitespace after %s",
				line, key,
			)
		}

		if err := cfg.applySetting(key, value, line); err != nil {
			return err
		}
	}

	return scanner.Err()
}

func (cfg *Config) applySetting(key, value string, line int) error {
	switch key {
	case "bind":
		return cfg.addBinding(value, line)
	case "demo_dir":
		cfg.DemoDir = value
	case "local_demo_dir":
		cfg.LocalDemoDir = value
	case "exclude_demo_server":
		cfg.ExcludedDemoServers = append(cfg.ExcludedDemoServers, value)
	case "client":
		cfg.Client = value
	case "games_key":
		cfg.GamesKey = value
	case "refresh":
		interval, err := time.ParseDuration(value)
		if err != nil || !validRefresh(interval) {
			return fmt.Errorf(
				"line %d: refresh must be 0 or at least 1s",
				line,
			)
		}
		cfg.Refresh = interval
	default:
		return fmt.Errorf("line %d: unknown setting %q", line, key)
	}
	return nil
}

func (cfg *Config) addBinding(value string, line int) error {
	fields := strings.Fields(value)
	if len(fields) != 2 {
		return fmt.Errorf("line %d: expected bind <key> <action>", line)
	}

	cfg.Bindings = append(cfg.Bindings, Binding{
		Key: fields[0], Action: fields[1], Line: line,
	})
	return nil
}

// Use the original template so one-off overrides never become permanent.
// Exclusive creation protects edits if two instances start together.
func writeDefaults(path, defaults string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if os.IsExist(err) {
		return nil
	}
	if err != nil {
		return err
	}

	if _, err := f.WriteString(defaults); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func expandHome(path, home string) string {
	if path == "~" {
		return home
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return path
}
