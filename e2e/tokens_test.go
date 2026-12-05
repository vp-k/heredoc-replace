package e2e

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTokenSamples(t *testing.T) {
	dir := filepath.Join("..", "testdata", "tokens")
	var cases []struct {
		Name, Source, Path, Request, Expected string
		Lines                                 int
	}
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(dir, "cases.json"))), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 32 {
		t.Fatalf("got %d token cases, want 32", len(cases))
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			f := newFixture(t)
			source := filepath.Join(dir, tc.Source)
			lines := bytes.SplitAfter([]byte(readFile(t, source)), []byte{'\n'})
			path := filepath.Join(f.root, filepath.FromSlash(tc.Path))
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			put(t, path, string(bytes.Join(lines[:tc.Lines], nil)), 0600)
			req := readFile(t, filepath.Join(dir, tc.Request))
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			cmd := f.command(ctx, release, nil, req, nil)
			cmd.Args = []string{release, "patch", tc.Path}
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			if err != nil || stderr.Len() != 0 || !bytes.HasPrefix(out, []byte("ok patch ")) {
				t.Fatalf("patch: %v, stdout %q, stderr %q", err, out, &stderr)
			}
			expected := readFile(t, filepath.Join(dir, tc.Expected))
			sum := sha256.Sum256([]byte(readFile(t, path)))
			if want := sha256.Sum256([]byte(expected)); sum != want {
				t.Fatalf("SHA-256 %x, want %x", sum, want)
			}
			base := "cat > " + tc.Path + " <<'EOF'\n" + expected + "EOF\n"
			patch := "heredoc-replace patch " + tc.Path + " <<'MYEDIT_9F2C'\n" + req + "MYEDIT_9F2C\n"
			t.Logf("byte_ratio=%.6f result_sha256=%x", float64(len(patch)+len(out))/float64(len(base)), sum)
		})
	}
}
