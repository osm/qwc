package config

import (
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFirstRun(t *testing.T) {
	home := testHome(t)
	dir := filepath.Join(home, ".config", "qwc")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}

	// An unrelated file called config must not suppress first-run setup.
	if err := os.WriteFile(
		filepath.Join(dir, "config"), []byte("unrelated file"), 0600,
	); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "qwc.conf")
	t.Setenv("QWC_GAMES_KEY", "from-env")
	parse(t, "-demo-dir", "temporary", "-demos")

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != testDefaults(t) {
		t.Errorf("starter file should contain only defaults: %s", got)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Errorf("settings file is not private: %v", info.Mode())
	}
}

func writeSettings(t *testing.T, home, settings string) string {
	t.Helper()
	path := filepath.Join(home, ".config", "qwc", "qwc.conf")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(settings), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSettingsPrecedence(t *testing.T) {
	home := testHome(t)
	const settings = `  # Set paths without quotes
demo_dir    ~/recorded  games #1
client	~/bin/ezq

refresh     30s
games_key   a=b
`
	path := writeSettings(t, home, settings)

	want := Config{
		DemoDir:  filepath.Join(home, "recorded  games #1"),
		Client:   filepath.Join(home, "bin", "ezq"),
		Refresh:  30 * time.Second,
		GamesKey: "a=b",
	}
	flags := flag.NewFlagSet("qwc", flag.ContinueOnError)
	if got, err := Parse(flags, nil, testDefaults(t)); err != nil ||
		!reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v, err=%v", got, want, err)
	}
	checkPathFlags(t, flags)

	t.Setenv("QWC_CLIENT", "from-env")
	t.Setenv("QWC_DEMO_DIR", "env-dir")
	t.Setenv("QWC_GAMES_KEY", "env-key")
	want.Client, want.DemoDir = "from-env", "env-dir"
	want.GamesKey = "env-key"
	if got := parse(t); !reflect.DeepEqual(got, want) {
		t.Errorf("env did not override file: %+v", got)
	}

	want.StartDemos, want.Refresh, want.DemoDir = true, 0, "cli-dir"
	if got := parse(
		t, "-demos", "-refresh=0", "-demo-dir=cli-dir",
	); !reflect.DeepEqual(got, want) {
		t.Errorf("flags did not override settings: %+v", got)
	}

	if got, err := os.ReadFile(path); err != nil ||
		string(got) != settings {
		t.Errorf("user config changed: %s %v", got, err)
	}
}

func TestPartialConfigInheritsGamesKey(t *testing.T) {
	home := testHome(t)
	want := parse(t).GamesKey
	writeSettings(t, home, "refresh 30s\n# games_key your-public-key\n")

	if got := parse(t); got.GamesKey == "" ||
		got.GamesKey != want ||
		got.Refresh != 30*time.Second {
		t.Fatal("partial config lost refresh or games key")
	}
}

func TestExcludedDemoServers(t *testing.T) {
	home := testHome(t)
	writeSettings(t, home, `# exclude_demo_server disabled
exclude_demo_server shaker
exclude_demo_server   NAQW
exclude_demo_server Arena #1
`)
	got := parse(t, "-demos", "-refresh=0").ExcludedDemoServers
	want := []string{"shaker", "NAQW", "Arena #1"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("excluded demo servers = %q, want %q", got, want)
	}
}

func checkPathFlags(t *testing.T, flags *flag.FlagSet) {
	t.Helper()
	for _, name := range []string{"client", "demo-dir"} {
		if got := flags.Lookup(name).DefValue; got != "" {
			t.Errorf(
				"-%s leaks personal path %q",
				name, got,
			)
		}
	}

	if got := parse(t, "-client=", "-demo-dir="); got.Client != "" ||
		got.DemoDir != "" {
		t.Errorf("could not clear the configured paths: %+v", got)
	}
}

func TestInvalidSettings(t *testing.T) {
	home := testHome(t)
	path := filepath.Join(home, ".config", "qwc", "qwc.conf")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}

	for _, line := range []string{
		"[qwc]", "client", "demo_dir = ~/demos", "typo here",
		"refresh later", "refresh 999ms", "exclude_demo_server",
	} {
		if err := os.WriteFile(
			path, []byte("# settings\n"+line), 0600,
		); err != nil {
			t.Fatal(err)
		}

		_, err := Parse(
			flag.NewFlagSet("qwc", flag.ContinueOnError), nil,
			testDefaults(t),
		)
		if err == nil ||
			!strings.Contains(err.Error(), path+": line 2:") {
			t.Errorf(
				"missing location for %q: %v",
				line, err,
			)
		}
	}
}

func TestShortcutSettings(t *testing.T) {
	home := testHome(t)
	writeSettings(t, home, "# keys\nbind   T   spectate\nbind\ty\tcopy\n")

	want := []Binding{
		{Key: "T", Action: "spectate", Line: 2},
		{Key: "y", Action: "copy", Line: 3},
	}
	if got := parse(t).Bindings; !reflect.DeepEqual(got, want) {
		t.Fatalf("bindings: %+v", got)
	}

	for _, line := range []string{"bind t", "bind q qtv extra"} {
		writeSettings(t, home, line)
		if _, err := Parse(
			flag.NewFlagSet("qwc", flag.ContinueOnError), nil,
			testDefaults(t),
		); err == nil ||
			!strings.Contains(err.Error(), "line 1:") {
			t.Fatalf("%q: %v", line, err)
		}
	}
}
