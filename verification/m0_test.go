package verification

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestM0Smoke(t *testing.T) {}

func TestM0FixtureHashes(t *testing.T) {
	repo := filepath.Clean("..")
	manifest, err := os.Open(filepath.Join(repo, "testdata", "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	defer manifest.Close()

	expected := make(map[string][sha256.Size]byte)
	scanner := bufio.NewScanner(manifest)
	for scanner.Scan() {
		checksum, path, ok := strings.Cut(scanner.Text(), "  ")
		sum, err := hex.DecodeString(checksum)
		if !ok || err != nil || len(sum) != sha256.Size || !fs.ValidPath(path) {
			t.Fatalf("invalid checksum entry %q", scanner.Text())
		}
		if _, duplicate := expected[path]; duplicate {
			t.Fatalf("duplicate checksum entry %q", path)
		}
		expected[path] = [sha256.Size]byte(sum)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(expected) == 0 {
		t.Fatal("no fixtures listed")
	}
	for _, directory := range []string{"testdata", "tools/probe"} {
		err := fs.WalkDir(os.DirFS(repo), directory, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || path == "testdata/SHA256SUMS" {
				return err
			}
			t.Run(path, func(t *testing.T) {
				want, listed := expected[path]
				if !listed {
					t.Fatal("missing checksum")
				}
				delete(expected, path)
				data, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(path)))
				if err != nil {
					t.Fatal(err)
				}
				if got := sha256.Sum256(data); got != want {
					t.Errorf("SHA-256 = %x, want %x", got, want)
				}
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for path := range expected {
		t.Errorf("listed fixture missing: %s", path)
	}
}
