package launcher

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCopyText(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("uses stand-in Linux clipboard commands")
	}

	const link = "https://hub.quakeworld.nu/games/?gameId=42"
	for _, tc := range []struct {
		tool, first, second string
	}{
		{"xclip", "-selection clipboard -in", "-selection primary -in"},
		{"xsel", "--clipboard --input", "--primary --input"},
		{"wl-copy", "", "--primary"},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			dir := t.TempDir()
			capture := filepath.Join(dir, "calls")
			t.Setenv("DISPLAY", ":test")
			t.Setenv("WAYLAND_DISPLAY", "test")
			t.Setenv("QWC_GAMES_KEY", "test-key")
			t.Setenv("PATH", dir)
			t.Setenv("CAPTURE", capture)

			if CopyText(t.Context(), link) {
				t.Fatal("unexpected copy success")
			}

			const script = `#!/bin/sh
test -z "$QWC_GAMES_KEY" || exit 1
printf '%s\n' "$*" >> "$CAPTURE"
/bin/cat >> "$CAPTURE"
`
			if err := os.WriteFile(
				filepath.Join(dir, tc.tool), []byte(script),
				0700,
			); err != nil {
				t.Fatal(err)
			}

			if !CopyText(t.Context(), link) {
				t.Fatal("copy failed")
			}

			data, err := os.ReadFile(capture)
			if err != nil {
				t.Fatal(err)
			}
			want := tc.first + "\n" + link + tc.second + "\n" + link
			if string(data) != want {
				t.Errorf(
					"clipboard writes = %q, want %q",
					data, want,
				)
			}
		})
	}
}
