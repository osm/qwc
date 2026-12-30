package main

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Include all platforms, even files excluded from the current build.
func sourceFiles(t *testing.T) []string {
	t.Helper()
	root := os.DirFS(".")
	files, err := fs.Glob(root, "*.go")
	if err != nil {
		t.Fatal(err)
	}

	err = fs.WalkDir(root, "internal", func(
		name string, entry fs.DirEntry, err error,
	) error {
		if err == nil && !entry.IsDir() && path.Ext(name) == ".go" {
			files = append(files, name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return files
}

func TestLineWidth(t *testing.T) {
	for _, name := range append(sourceFiles(t), "README.md") {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}

		for i, line := range strings.Split(string(src), "\n") {
			if width := columns(line); width > 80 {
				t.Errorf("%s:%d %d columns", name, i+1, width)
			}
		}
	}
}

// Use terminal cell widths for wide glyphs and eight-column tab stops.
func columns(line string) int {
	width := 0
	for i, part := range strings.Split(line, "\t") {
		if i > 0 {
			width += 8 - width%8
		}
		width += ansi.StringWidth(part)
	}
	return width
}

// main wires the concrete implementations together. Check production
// imports under internal only.
func TestPackageBoundaries(t *testing.T) {
	for _, name := range sourceFiles(t) {
		if path.Dir(name) == "." ||
			strings.HasSuffix(name, "_test.go") {
			continue
		}
		checkImports(t, name)
	}
}

func checkImports(t *testing.T, name string) {
	t.Helper()
	file, err := parser.ParseFile(
		token.NewFileSet(), name, nil, parser.ImportsOnly,
	)
	if err != nil {
		t.Fatal(err)
	}

	pkg := strings.TrimPrefix(path.Dir(name), "internal/")
	for _, spec := range file.Imports {
		dep, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		if !allowedImport(pkg, dep) {
			t.Errorf("%s cannot import %s", name, dep)
		}
	}
}

// Restrict direct project dependencies and keep I/O and terminal libraries
// in the packages that use them. Ordinary standard library imports are free.
var projectImports = map[string][]string{
	"app":        {"quake"},
	"browser":    {"quake"},
	"demo":       {"demoinfo", "quake"},
	"demoinfo":   {"quake"},
	"hub":        {"quake", "qwurl"},
	"launcher":   {"quake", "qwurl"},
	"tui":        {"app", "browser", "quake", "tui/keys", "tui/render"},
	"tui/keys":   {"config"},
	"tui/render": {"quake"},
}

func allowedImport(pkg, dep string) bool {
	const internal = "github.com/osm/qwc/internal/"
	if name, ok := strings.CutPrefix(dep, internal); ok {
		return slices.Contains(projectImports[pkg], name)
	}

	root, _, _ := strings.Cut(dep, "/")
	switch root {
	case "net":
		return pkg == "hub" || pkg == "qwurl" && dep == "net/netip"
	case "os", "syscall":
		usesFiles := pkg == "demo" || pkg == "config"
		return pkg == "launcher" || dep == "os" && usesFiles
	}

	switch dep {
	case "charm.land/bubbletea/v2":
		return pkg == "tui" || pkg == "tui/keys"
	case "charm.land/lipgloss/v2", "github.com/charmbracelet/x/ansi":
		return pkg == "tui/render"
	case "golang.org/x/sys/unix":
		return pkg == "launcher"
	}
	if strings.HasPrefix(dep, "github.com/osm/quake/") {
		return pkg == "demoinfo"
	}
	return !strings.Contains(root, ".")
}
