package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func stateDirectory(base string) string { return filepath.Join(base, "myedit") }

func TestWindowsPathForms(t *testing.T) {
	f := newFixture(t)
	for _, bad := range []string{"C:foo", "/foo", "\\foo", "\\\\?\\C:\\x", "a.txt:s", "nul.txt", "src\\COM1.md", "x.", "x "} {
		t.Run(bad, func(t *testing.T) {
			r, exit := f.execute(t, release, nil, validWrite, "write", bad)
			requireCode(t, r, exit, "path-not-allowed", 21)
		})
	}
}

func TestWindowsReadOnly(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	filename := filepath.Join(f.root, "a.txt")
	if err := os.Chmod(filename, 0444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(filename, 0600) })
	r, exit := f.execute(t, release, nil, validReplace, "replace", "a.txt")
	requireCode(t, r, exit, "attr-unpreservable", 21)
}

func TestWindowsJunctions(t *testing.T) {
	f := newFixture(t)
	inner := filepath.Join(f.root, "inner")
	if err := os.Mkdir(inner, 0700); err != nil {
		t.Fatal(err)
	}
	outer := t.TempDir()
	for _, tc := range []struct{ name, place, code string }{
		{"inner-alias", inner, "target-not-found"},
		{"outer-alias", outer, "path-outside-root"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			link := filepath.Join(f.root, tc.name)
			c := exec.Command(os.Getenv("ComSpec"), "/d", "/c", "mklink", "/J", link, tc.place)
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("create junction: %v / %s", err, out)
			}
			t.Cleanup(func() { os.Remove(link) })
			r, exit := f.execute(t, release, nil, validReplace, "replace", filepath.Join(tc.name, "a.txt"))
			requireCode(t, r, exit, tc.code, 21)
		})
	}
}
