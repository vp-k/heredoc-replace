package boundary

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkingTreeBoundaries(t *testing.T) {
	base := t.TempDir()
	outer := filepath.Join(base, "outer")
	inner := filepath.Join(outer, "inner")
	root := filepath.Join(inner, "root")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(outer, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inner, ".git"), []byte("not a valid gitdir\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ candidate, want string }{
		{root, root},
		{filepath.Join(root, "..notes"), root},
		{filepath.Join(inner, "cache"), inner},
		{filepath.Join(outer, "cache"), outer},
		{filepath.Join(base, "outside"), ""},
		{filepath.Join(base, "outer2", "cache"), ""},
	} {
		t.Run(filepath.Base(tt.candidate), func(t *testing.T) {
			got, err := Cover(root, tt.candidate)
			if err != nil || got != tt.want {
				t.Fatalf("cover %q / %v, want %q", got, err, tt.want)
			}
		})
	}
}
