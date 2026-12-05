package e2e

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestReplaceUndoRetainsLastWrite(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	r, exit := f.execute(t, release, nil, validReplace, "replace", "a.txt")
	expectWritten(t, r, exit, "modified", 1, 1)
	expectFile(t, filepath.Join(f.root, "a.txt"), "there\n")
	record := filepath.Join(recordDir(f, "a.txt"), "record.json")
	saved := readFile(t, record)
	r, exit = f.execute(t, release, nil, strings.Replace(validWrite, "hello", "there", 1), "write", "a.txt", "--overwrite")
	if exit != 0 || r.Status != "ok" || r.Written != "no" || r.Change != "" || r.Check != "skipped" {
		t.Fatalf("unchanged overwrite: %+v / %d", r, exit)
	}
	expectFile(t, record, saved)
	r, exit = f.execute(t, release, nil, "", "undo", "a.txt")
	expectWritten(t, r, exit, "modified", 1, 1)
	expectFile(t, filepath.Join(f.root, "a.txt"), "hello\n")
	expectAbsent(t, record)
	r, exit = f.execute(t, release, nil, "", "undo", "a.txt")
	requireCode(t, r, exit, "undo-no-record", 21)
}

func TestCreatedFileUndo(t *testing.T) {
	for _, preserve := range []bool{false, true} {
		t.Run(fmt.Sprint(preserve), func(t *testing.T) {
			f := newFixture(t)
			path := filepath.Join("docs", "new", "a.txt")
			r, exit := f.execute(t, release, nil, validWrite, "write", path)
			expectWritten(t, r, exit, "created", 0, 1)
			expectFile(t, filepath.Join(f.root, path), "hello\n")
			extra := filepath.Join(f.root, "docs", "new", "keep.txt")
			if preserve {
				put(t, extra, "keep\n", 0600)
			}
			r, exit = f.execute(t, release, nil, "", "undo", path)
			expectWritten(t, r, exit, "deleted", 1, 0)
			expectAbsent(t, filepath.Join(f.root, path))
			if preserve {
				expectFile(t, extra, "keep\n")
			} else {
				expectAbsent(t, filepath.Join(f.root, "docs"))
			}
		})
	}
}

func TestReplacementFaultOutcomes(t *testing.T) {
	errCode := 5
	if runtime.GOOS == "windows" {
		errCode = 0xc0000022
	}
	for _, tc := range []struct {
		name, point, when, code string
		exit                    int
		replaced                bool
	}{
		{"snapshot", "s8.begin", "before", "snapshot-failed", 22, false},
		{"call-failure", "s9.call", "before", "apply-failed", 23, false},
		{"call-success-observed", "s9.call", "after", "", 0, true},
		{"commit", "s10.commit", "before", "post-write-failed", 12, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			makeTarget(t, f)
			plan := fmt.Sprintf("[{\"point\":%q,\"when\":%q,\"action\":\"fail\",\"value\":%d}]", tc.point, tc.when, errCode)
			exe := f.faultCopy(t, plan)
			r, exit := f.execute(t, exe, nil, validReplace, "replace", "a.txt")
			if r.Code != tc.code || exit != tc.exit {
				t.Fatalf("%+v / %d, want %s / %d", r, exit, tc.code, tc.exit)
			}
			want := "hello\n"
			dir := recordDir(f, "a.txt")
			if tc.replaced {
				want = "there\n"
				if r.Written != "yes" || r.Change != "modified" || r.Removed == nil || *r.Removed != 1 {
					t.Fatalf("invalid written result: %+v", r)
				}
			}
			if tc.exit == 12 {
				readFile(t, filepath.Join(dir, "pending.json"))
				r, exit := f.execute(t, release, nil, "", "undo", "a.txt")
				expectWritten(t, r, exit, "modified", 1, 1)
				want = "hello\n"
			}
			expectAbsent(t, filepath.Join(dir, "pending.json"))
			expectFile(t, filepath.Join(f.root, "a.txt"), want)
		})
	}
}

func TestRecoverInterruptedCreation(t *testing.T) {
	for _, tc := range []struct {
		point   string
		when    string
		created bool
	}{
		{"s9.2", "after", false},
		{"s9.5", "after", false},
		{"s9.call", "after", true},
	} {
		t.Run(tc.point, func(t *testing.T) {
			f := newFixture(t)
			path := filepath.Join("docs", "new", "a.txt")
			exe := f.faultCopy(t, fmt.Sprintf("[{\"point\":%q,\"when\":%q,\"action\":\"kill\"}]", tc.point, tc.when))
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			f.command(ctx, exe, nil, validWrite, []string{"write", path}).Run()
			if ctx.Err() != nil || !strings.Contains(faultTrace(t, exe), "kill") {
				t.Fatalf("call did not reach %s", tc.point)
			}
			pending := filepath.Join(recordDir(f, path), "pending.json")
			readFile(t, pending)
			r, exit := f.execute(t, release, nil, "", "undo", path)
			if tc.created {
				expectWritten(t, r, exit, "deleted", 1, 0)
			} else {
				requireCode(t, r, exit, "undo-no-record", 21)
			}
			expectAbsent(t, pending)
			expectAbsent(t, filepath.Join(f.root, path))
			if tc.point != "s9.2" {
				expectAbsent(t, filepath.Join(f.root, "docs"))
			}
		})
	}
}

func TestWindowsSharingRetries(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows sharings")
	}
	for _, misses := range []int{20, 21} {
		t.Run(fmt.Sprint(misses), func(t *testing.T) {
			f := newFixture(t)
			makeTarget(t, f)
			exe := f.faultCopy(t, fmt.Sprintf("[{\"point\":\"s9.call\",\"when\":\"before\",\"action\":\"fail\",\"count\":%d,\"value\":3221225539}]", misses))
			r, exit := f.execute(t, exe, nil, validReplace, "replace", "a.txt")
			if misses == 20 {
				expectWritten(t, r, exit, "modified", 1, 1)
			} else {
				requireCode(t, r, exit, "apply-failed", 23)
			}
			trace := faultTrace(t, exe)
			if strings.Count(trace, " s9.call before ") != 21 {
				t.Fatalf("expected 21 attempts:\n%s", trace)
			}
		})
	}
}

func TestCheckAfterUnlock(t *testing.T) {
	f := newFixture(t)
	f.emptyPATH = filepath.Join(runtime.GOROOT(), "bin")
	data := "package a\n"
	request := "@@@ WRITE abcd\n" + data + "@@@ DONE abcd\n@@@ END abcd ✓\n"
	exe := f.faultCopy(t, "[{\"point\":\"s10.commit\",\"when\":\"before\",\"action\":\"fail\",\"value\":5}]")
	r, exit := f.execute(t, exe, nil, request, "write", "a.go")
	if exit != 12 || r.Written != "yes" || r.Code != "post-write-failed" || r.Check != "pass" {
		t.Fatalf("result %+v / %d", r, exit)
	}
	trace := faultTrace(t, exe)
	unlock, check := strings.Index(trace, " s10.unlock "), strings.Index(trace, " check.begin ")
	if unlock < 0 || check <= unlock {
		t.Fatalf("check did not follow unlock:\n%s", trace)
	}
	if !strings.Contains(trace, fmt.Sprintf("check.bytes:%x", sha256.Sum256([]byte(data)))) {
		t.Fatalf("the checker did not receive edited bytes:\n%s", trace)
	}
}

func recordDir(f fixture, path string) string {
	hash := sha256.Sum256([]byte(f.root + "\x00" + path))
	return filepath.Join(stateDirectory(f.state), "records", fmt.Sprintf("%x", hash))
}

func expectWritten(t *testing.T, r response, exit int, change string, removed, added int) {
	t.Helper()
	if exit != 0 || r.Status != "ok" || r.Written != "yes" || r.Change != change ||
		r.Removed == nil || *r.Removed != removed || r.Added == nil || *r.Added != added {
		raw, _ := json.Marshal(r)
		t.Fatalf("%s / exit %d, want %s / %d removed / %d added", raw, exit, change, removed, added)
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func expectFile(t *testing.T, path, want string) {
	t.Helper()
	if got := readFile(t, path); got != want {
		t.Fatalf("%s contains %q, want %q", filepath.Base(path), got, want)
	}
}

func expectAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s should be absent: %v", path, err)
	}
}
