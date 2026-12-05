package check

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"myedit/internal/fault"
)

func TestCheckerVersionFixtures(t *testing.T) {
	if os.Getenv("CI") == "" && os.Getenv("MYEDIT_CI_TS5") == "" {
		t.Skip("isolated checker version directories are unavailable")
	}
	injector, err := fault.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer injector.Close()
	for _, tc := range []struct {
		name, group, tool, fixture, status string
		line                               int
	}{
		{"ts7-pass", "TS7", "tsc", "ts_good.ts", "pass", 0},
		{"ts7-syntax", "TS7", "tsc", "ts_bad.ts", "syntax-error", 2},
		{"ts-old-option", "TS_OLD", "tsc", "ts_good.ts", "tool-error", 0},
		{"node-old-esm", "NODE_OLD", "node", "js_esm.js", "syntax-error", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := os.Getenv("MYEDIT_CI_" + tc.group)
			if dir == "" {
				t.Fatalf("missing isolated tool directory for %s", tc.group)
			}
			var tool string
			switch {
			case runtime.GOOS != "windows":
				tool = tc.tool
			case tc.tool == "tsc":
				tool = "tsc.cmd"
			default:
				tool = "node.exe"
			}
			t.Setenv("PATH", dir)
			root := t.TempDir()
			path := filepath.Join(dir, tool)
			versionCmd, err := checkerCommand(path, []string{"--version"}, root)
			if err != nil {
				t.Fatal(err)
			}
			version, err := versionCmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s: %v / %q", tool, err, version)
			}
			t.Logf("%s: %s", path, version)
			data, err := os.ReadFile(filepath.Join("..", "..", "tools", "probe", "05", "samples", tc.fixture))
			if err != nil {
				t.Fatal(err)
			}
			path = filepath.Join(root, tc.fixture)
			got := Run(root, path, path, data, injector)
			if got.Status != tc.status || got.Line != tc.line {
				t.Fatalf("got %+v, want %s line %d", got, tc.status, tc.line)
			}
		})
	}
}
