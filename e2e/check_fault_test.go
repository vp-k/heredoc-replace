package e2e

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCheckPanicAndCleanupStatus(t *testing.T) {
	for _, tt := range []struct {
		name, point, plan, code, check, cleanup string
		exit                                    int
	}{
		{"reader-panic", "check.reader", "{\"action\":\"panic\"}", "post-write-failed", "skipped", "", 12},
		{"cleanup-ok", "quarantine.remove", "{\"action\":\"fail\",\"value\":5}", "", "pass", "", 0},
		{"cleanup-fail", "quarantine.remove", "{\"action\":\"fail\",\"value\":5},{\"point\":\"s10.commit\",\"action\":\"fail\",\"value\":5}", "post-write-failed", "pass", "failed", 12},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			f.emptyPATH = filepath.Join(runtime.GOROOT(), "bin")
			dir := t.TempDir()
			f.temp = dir
			exe := f.faultCopy(t, "[{\"point\":\""+tt.point+"\","+strings.TrimPrefix(tt.plan, "{")+"]")
			r, exit := f.execute(t, exe, nil, writeRequest("package p\n"), "write", "a.go")
			if exit != tt.exit || r.Code != tt.code || r.Check != tt.check || r.Cleanup != tt.cleanup ||
				r.Written != "yes" {
				t.Fatalf("got %+v / %d, want %s / %s / %s / %d", r, exit, tt.code, tt.check, tt.cleanup, tt.exit)
			}
			entries, err := filepath.Glob(filepath.Join(dir, "myedit-check-*"))
			if err != nil || tt.point != "quarantine.remove" && len(entries) != 0 {
				t.Fatalf("temporary directories: %v / %v", entries, err)
			}
		})
	}
}

func TestCheckerRejectsWorkingTreeTempAndPath(t *testing.T) {
	t.Run("temp", func(t *testing.T) {
		f := newFixture(t)
		f.temp = f.root
		f.emptyPATH = filepath.Join(runtime.GOROOT(), "bin")
		r, exit := f.execute(t, release, nil, writeRequest("package p\n"), "write", "a.go")
		if exit != 11 || r.Check != "tool-error" || r.Written != "yes" || r.CheckTool != "gofmt" {
			t.Fatalf("got %+v / %d", r, exit)
		}
	})
	t.Run("path", func(t *testing.T) {
		f := newFixture(t)
		f.emptyPATH = f.root
		name := "gofmt"
		if runtime.GOOS == "windows" {
			name = "gofmt.exe"
		}
		put(t, filepath.Join(f.root, name), "an invalid executable", 0700)
		r, exit := f.execute(t, release, nil, writeRequest("package p\n"), "write", "a.go")
		if exit != 0 || r.Check != "skipped" || r.Written != "yes" || r.CheckTool != "gofmt" {
			t.Fatalf("got %+v / %d", r, exit)
		}
	})
}

func TestUndoCheckerUsesRestoredBytes(t *testing.T) {
	f := newFixture(t)
	f.emptyPATH = filepath.Join(runtime.GOROOT(), "bin")
	put(t, filepath.Join(f.root, "a.go"), "package p\nfunc (\n", 0600)
	r, exit := f.execute(t, release, nil, writeRequest("package p\n"), "write", "a.go", "--overwrite")
	if exit != 0 || r.Check != "pass" {
		t.Fatalf("overwrite %+v / %d", r, exit)
	}
	r, exit = f.execute(t, release, nil, "", "undo", "a.go")
	if exit != 10 || r.Check != "syntax-error" || r.Written != "yes" {
		t.Fatalf("undo %+v / %d", r, exit)
	}
	expectFile(t, filepath.Join(f.root, "a.go"), "package p\nfunc (\n")
}
