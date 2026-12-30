package config

import (
	"flag"
	"os"
	"reflect"
	"testing"
	"time"
)

func testDefaults(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../qwc.conf")
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func testHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	for _, name := range []string{
		"QWC_CLIENT", "QWC_DEMO_DIR", "QWC_GAMES_KEY",
		"QWC_LOCAL_DEMO_DIR",
	} {
		t.Setenv(name, "")
	}
	return home
}

func parse(t *testing.T, args ...string) Config {
	t.Helper()
	cfg, err := Parse(
		flag.NewFlagSet("qwc", flag.ContinueOnError), args,
		testDefaults(t),
	)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestDefaultsAndOverrides(t *testing.T) {
	testHome(t)
	first := parse(t)
	if first.GamesKey == "" {
		t.Fatal("starter config must enable the public games key")
	}
	want := Config{Refresh: 10 * time.Second, GamesKey: first.GamesKey}
	if !reflect.DeepEqual(first, want) {
		t.Errorf("defaults: got %+v, want %+v", first, want)
	}

	t.Setenv("QWC_CLIENT", "env-client")
	t.Setenv("QWC_DEMO_DIR", "env-demos")
	t.Setenv("QWC_GAMES_KEY", "env-key")
	want.Client, want.DemoDir = "env-client", "env-demos"
	want.GamesKey = "env-key"
	if got := parse(t); !reflect.DeepEqual(got, want) {
		t.Errorf("environment: got %+v, want %+v", got, want)
	}

	want.Client, want.DemoDir = "my-client", "my-demos"
	want.Refresh, want.StartDemos = 0, true
	got := parse(
		t, "-demos", "-refresh", "0", "-client", want.Client,
		"-demo-dir", want.DemoDir,
	)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("flags: got %+v, want %+v", got, want)
	}

	for _, refresh := range []string{"-1s", "999ms"} {
		if _, err := Parse(
			flag.NewFlagSet("qwc", flag.ContinueOnError),
			[]string{"-refresh", refresh}, testDefaults(t),
		); err == nil {
			t.Errorf(
				"accepted invalid refresh interval %s",
				refresh,
			)
		}
	}
}

func TestLocalDemoSettings(t *testing.T) {
	home := testHome(t)
	writeSettings(t, home, "demo_dir dl\nlocal_demo_dir ~/old demos\n")
	cfg := parse(t, "-local-demos")
	if !cfg.StartLocal || cfg.StartDemos || cfg.DemoDir != "dl" ||
		cfg.LocalDemoDir != expandHome("~/old demos", home) {
		t.Fatal("local and download folders should be independent")
	}
	t.Setenv("QWC_LOCAL_DEMO_DIR", "env")
	if parse(t).LocalDemoDir != "env" ||
		parse(t, "-local-demo-dir=cli").LocalDemoDir != "cli" {
		t.Fatal("expected environment and flag overrides")
	}
}
