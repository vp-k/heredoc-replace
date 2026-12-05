package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func pausedCall(t *testing.T, f fixture, point, extra, req string, args []string, during func(), maxWait ...time.Duration) (response, int) {
	t.Helper()
	dir := t.TempDir()
	ready, release := filepath.Join(dir, "ready"), filepath.Join(dir, "release")
	hold := 10 * time.Second
	if len(maxWait) > 0 {
		hold = maxWait[0]
	}
	plan := fmt.Sprintf("[{\"point\":%q,\"when\":\"before\",\"action\":\"pause\",\"ready\":%q,\"release\":%q,\"maxwait\":%d}%s]", point, ready, release, hold.Milliseconds(), extra)
	exe := f.faultCopy(t, plan)
	ctx, cancel := context.WithTimeout(context.Background(), hold+5*time.Second)
	defer cancel()
	cmd := f.command(ctx, exe, nil, req, args)
	var output, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited {
			cancel()
			cmd.Wait()
		}
	}()
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("call did not reach %s", point)
		}
		time.Sleep(10 * time.Millisecond)
	}
	during()
	put(t, release, "", 0600)
	err := cmd.Wait()
	waited = true
	exit := 0
	if e, ok := err.(*exec.ExitError); ok {
		exit = e.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	var result response
	if err := json.Unmarshal(output.Bytes(), &result); err != nil || stderr.Len() != 0 {
		t.Fatalf("exit %d, stdout %q, stderr %q: %v", exit, &output, &stderr, err)
	}
	return result, exit
}

func TestConcurrentTargetUpdates(t *testing.T) {
	for _, tc := range []struct {
		name, point, code string
		expected          int
	}{
		{"before-original-read", "s5.begin", "", 0},
		{"before-confirmation", "s8.begin", "conflict", 21},
		{"after-confirmation", "s9.call", "", 0},
		{"unrelated-result", "s9.judge.open", "apply-unknown", 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			makeTarget(t, f)
			extra := ""
			if tc.name == "unrelated-result" {
				extra = ",{\"point\":\"s9.call\",\"when\":\"after\",\"action\":\"fail\",\"value\":5}"
			}
			target := filepath.Join(f.root, "a.txt")
			req := validReplace
			if tc.name == "before-original-read" {
				req = strings.Replace(validReplace, "hello", "external", 1)
			}
			r, exit := pausedCall(t, f, tc.point, extra, req, []string{"replace", "a.txt"}, func() { put(t, target, "external\n", 0600) })
			if exit != tc.expected || r.Code != tc.code {
				t.Fatalf("got %+v / %d, want %s / %d", r, exit, tc.code, tc.expected)
			}
			expected := "external\n"
			if exit == 0 {
				expected = "there\n"
			}
			expectFile(t, target, expected)
		})
	}
}

func TestCreateCollisionPreservesOtherObject(t *testing.T) {
	for _, isDir := range []bool{false, true} {
		t.Run(fmt.Sprint(isDir), func(t *testing.T) {
			f := newFixture(t)
			target := filepath.Join(f.root, "a.txt")
			r, exit := pausedCall(t, f, "s9.call", "", validWrite, []string{"write", "a.txt"}, func() {
				if isDir {
					if err := os.Mkdir(target, 0700); err != nil {
						t.Fatal(err)
					}
				} else {
					put(t, target, "external\n", 0600)
				}
			})
			requireCode(t, r, exit, "target-exists", 21)
			if isDir {
				info, err := os.Lstat(target)
				if err != nil || !info.IsDir() {
					t.Fatalf("existing directory changed: %v", err)
				}
			} else {
				expectFile(t, target, "external\n")
			}
		})
	}
}

func TestUndoFailureClassification(t *testing.T) {
	for _, after := range []bool{false, true} {
		t.Run(fmt.Sprint(after), func(t *testing.T) {
			f := newFixture(t)
			r, exit := f.execute(t, release, nil, validWrite, "write", "a.txt")
			expectWritten(t, r, exit, "created", 0, 1)
			when, code, expected, written := "before", "apply-failed", 23, "no"
			if after {
				when, code, expected, written = "after", "apply-unknown", 30, "unknown"
			}
			exe := f.faultCopy(t, fmt.Sprintf("[{\"point\":\"s9.call\",\"when\":%q,\"action\":\"fail\",\"value\":5}]", when))
			r, exit = f.execute(t, exe, nil, "", "undo", "a.txt")
			if r.Code != code || r.Written != written || exit != expected {
				t.Fatalf("%+v / %d, want %s / %d", r, exit, code, expected)
			}
			if after {
				expectAbsent(t, filepath.Join(f.root, "a.txt"))
				r, exit := f.execute(t, release, nil, "", "undo", "a.txt")
				requireCode(t, r, exit, "undo-no-record", 21)
				expectAbsent(t, filepath.Join(recordDir(f, "a.txt"), "record.json"))
			}
		})
	}
}

func TestPanicOutcome(t *testing.T) {
	for _, tc := range []struct {
		name, plans, code, written string
		codeNum                    int
		cleanup                    bool
	}{
		{"before", "{\"point\":\"s9.call\",\"action\":\"panic\"}", "internal-error", "no", 22, false},
		{"after", "{\"point\":\"s9.call\",\"when\":\"after\",\"action\":\"panic\"}", "apply-unknown", "unknown", 30, false},
		{"confirmed", "{\"point\":\"s10.commit\",\"action\":\"panic\"}", "post-write-failed", "yes", 12, false},
		{"cleanup", "{\"point\":\"s9.call\",\"action\":\"fail\",\"value\":5},{\"point\":\"s10.cleanup\",\"action\":\"panic\"}", "apply-failed", "no", 23, true},
		{"retry", "{\"point\":\"s9.call\",\"action\":\"fail\",\"value\":3221225539},{\"point\":\"s9.retry.wait\",\"action\":\"panic\"}", "apply-failed", "no", 23, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "retry" && runtime.GOOS != "windows" {
				t.Skip("Windows retry")
			}
			f := newFixture(t)
			makeTarget(t, f)
			exe := f.faultCopy(t, "["+tc.plans+"]")
			r, exit := f.execute(t, exe, nil, validReplace, "replace", "a.txt")
			if r.Code != tc.code || r.Written != tc.written || r.Check != "skipped" || exit != tc.codeNum ||
				(r.Cleanup == "failed") != tc.cleanup || !strings.Contains(r.Detail, "injected panic") && !tc.cleanup {
				t.Fatalf("%+v / %d, want %s / %d", r, exit, tc.code, tc.codeNum)
			}
		})
	}
}
