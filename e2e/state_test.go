package e2e

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRootSources(t *testing.T) {
	for _, kind := range []string{"option", "env", "git-dir", "git-file", "cwd", "broken-git"} {
		t.Run(kind, func(t *testing.T) {
			f := newFixture(t)
			wantFrom, wantRoot := kind, f.root
			args := []string{"replace", "../target.txt"}
			switch kind {
			case "option":
				args = append(args, "--root", f.root)
			case "env":
				f.envRoot = f.root
			case "git-dir":
				wantFrom = "git"
				markGit(t, filepath.Join(f.root, ".git"), false)
			case "git-file":
				wantFrom = "git"
				gitDir := filepath.Join(t.TempDir(), "git")
				markGit(t, gitDir, true)
				put(t, filepath.Join(f.root, ".git"), "gitdir: "+gitDir+"\n", 0600)
			case "broken-git":
				wantFrom = "cwd"
				markGit(t, filepath.Join(f.root, ".git"), false)
				f.root = filepath.Join(f.root, "child")
				if err := os.MkdirAll(filepath.Join(f.root, ".git"), 0700); err != nil {
					t.Fatal(err)
				}
				wantRoot = f.root
			}
			result, exit := f.execute(t, release, nil, validReplace, args...)
			requireCode(t, result, exit, "path-outside-root", 21)
			if result.RootFrom != wantFrom || result.Root != wantRoot {
				t.Errorf("root = %q / %q, want %q / %q", result.Root, result.RootFrom, wantRoot, wantFrom)
			}
		})
	}
}

func markGit(t *testing.T, dir string, common bool) {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(dir, "HEAD"), "ref: refs/heads/main\n", 0600)
	if common {
		put(t, filepath.Join(dir, "commondir"), "../common\n", 0600)
	} else if err := os.Mkdir(filepath.Join(dir, "objects"), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestStdinFileIdentity(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	input, err := os.Open(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	exe := f.faultCopy(t, "[]")
	r, exit := f.execute(t, exe, input, "", "replace", "a.txt", "--root", f.root)
	requireCode(t, r, exit, "input-is-target", 21)
	trace := faultTrace(t, exe)
	if strings.Contains(trace, "req.read") || !strings.Contains(trace, " failure 4 input-is-target") {
		t.Fatalf("unexpected trace:\n%s", trace)
	}
}

func faultTrace(t *testing.T, exe string) string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(filepath.Dir(exe), "myedit-trace-*.txt"))
	if err != nil || len(files) != 1 {
		t.Fatalf("trace files %v / %v", files, err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestStateGitBoundary(t *testing.T) {
	f := newFixture(t)
	put(t, filepath.Join(f.state, ".git"), "malformed\n", 0600)
	r, exit := f.execute(t, release, nil, validWrite, "write", "a.txt")
	requireCode(t, r, exit, "io-error", 22)
	if !strings.Contains(r.Detail, f.state) || !strings.Contains(r.Detail, "move with ") {
		t.Fatalf("state diagnostic = %q", r.Detail)
	}
	if _, err := os.Stat(filepath.Join(f.state, "myedit")); !os.IsNotExist(err) {
		t.Fatalf("state created before boundary check: %v", err)
	}
}

func TestBadRecordOrUndoMismatch(t *testing.T) {
	for _, sub := range []struct {
		name, code string
		exit       int
	}{
		{"bad-json", "io-error", 22},
		{"different-file", "undo-changed", 21},
		{"recorded-hardlink", "target-hardlink", 21},
	} {
		t.Run(sub.name, func(t *testing.T) {
			f := newFixture(t)
			if sub.name == "recorded-hardlink" {
				makeHardLink(t, f)
			} else {
				makeTarget(t, f)
			}
			key := sha256.Sum256([]byte(f.root + "\x00a.txt"))
			dir := filepath.Join(stateDirectory(f.state), "records", fmt.Sprintf("%x", key))
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			record := "{"
			if sub.name != "bad-json" {
				record = fmt.Sprintf("{\"version\":1,\"op_id\":\"%032x\",\"phase\":\"prepared\",\"root\":%q,\"path\":\"a.txt\",\"command\":\"write\",\"time\":%q,\"pre\":{\"exists\":false},\"snapshot\":\"\",\"post\":{\"id\":\"0:0\",\"sha256\":\"%064x\"}}",
					1, f.root, time.Now().UTC().Format(time.RFC3339), 0)
			}
			put(t, filepath.Join(dir, "record.json"), record, 0600)
			r, exit := f.execute(t, release, nil, "", "undo", "a.txt", "--root", f.root)
			requireCode(t, r, exit, sub.code, sub.exit)
		})
	}
}

func TestNoChangeResult(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	exe := f.faultCopy(t, "[]")
	r, exit := f.execute(t, exe, nil, validWrite, "write", "a.txt", "--overwrite")
	if r.Status != "ok" || r.Written != "no" || r.Check != "skipped" || exit != 0 {
		t.Fatalf("no change: %+v / %d", r, exit)
	}
	if trace := faultTrace(t, exe); strings.Contains(trace, "s8.begin") {
		t.Fatalf("no-change call proceeded to stage 8:\n%s", trace)
	}
	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil || string(content) != "hello\n" {
		t.Fatalf("unexpected target content %q / %v", content, err)
	}
}
