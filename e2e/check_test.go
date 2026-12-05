package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func writeRequest(content string) string {
	return "@@@ WRITE abcd\n" + content + "@@@ DONE abcd\n@@@ END abcd ✓\n"
}

func TestGofmtResultCodes(t *testing.T) {
	for _, tc := range []struct {
		name, content, check, tool string
		exit                       int
		path                       bool
	}{
		{"pass", "package p\nvar x=1\n", "pass", "", 0, true},
		{"syntax", "package p\nfunc (\n", "syntax-error", "gofmt", 10, true},
		{"missing", "package p\n", "skipped", "gofmt", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if tc.path {
				f.emptyPATH = filepath.Join(runtime.GOROOT(), "bin")
			}
			r, exit := f.execute(t, release, nil, writeRequest(tc.content), "write", "a.go")
			if exit != tc.exit || r.Check != tc.check || r.CheckTool != tc.tool || r.Written != "yes" {
				t.Fatalf("%+v / %d, want %s / %s / %d", r, exit, tc.check, tc.tool, tc.exit)
			}
			if tc.exit == 10 && (r.CheckLine < 1 || !strings.Contains(r.CheckMsg, "input.go:")) {
				t.Fatalf("syntax diagnostic: %+v", r)
			}
			expectFile(t, filepath.Join(f.root, "a.go"), tc.content)
		})
	}
}

func TestCheckerUsesPublishedBytes(t *testing.T) {
	f := newFixture(t)
	f.emptyPATH = filepath.Join(runtime.GOROOT(), "bin")
	r, exit := pausedCall(t, f, "check.begin", "", writeRequest("package p\n"),
		[]string{"write", "a.go"}, func() {
			put(t, filepath.Join(f.root, "a.go"), "package\n", 0600)
		})
	if exit != 0 || r.Check != "pass" || r.Written != "yes" {
		t.Fatalf("checker read the later file: %+v / %d", r, exit)
	}
	expectFile(t, filepath.Join(f.root, "a.go"), "package\n")
}

func TestCheckerTimeoutAndToolFailure(t *testing.T) {
	for _, tc := range []struct{ name, content, check string }{
		{"timeout", "// test-timeout\n", "timeout"},
		{"tool", "// test-tool-error\n", "tool-error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			path := filepath.Join(f.emptyPATH, filepath.Base(release))
			if runtime.GOOS == "windows" {
				path = filepath.Join(f.emptyPATH, "gofmt.exe")
			} else {
				path = filepath.Join(f.emptyPATH, "gofmt")
			}
			copyExe := readFile(t, os.Args[0])
			put(t, path, copyExe, 0700)
			exe := release
			if tc.check == "timeout" {
				exe = f.faultCopy(t, "[{\"point\":\"check.begin\",\"action\":\"checklimit\",\"value\":200}]")
			}
			r, exit := f.execute(t, exe, nil, writeRequest(tc.content), "write", "a.go")
			if exit != 11 || r.Check != tc.check || r.CheckTool != "gofmt" || r.Written != "yes" {
				t.Fatalf("%+v / %d, want %s / 11", r, exit, tc.check)
			}
		})
	}
}

func testGofmtMain() {
	content, err := os.ReadFile("input.go")
	if err != nil {
		os.Exit(7)
	}
	if string(content) == "// test-timeout\n" {
		fmt.Fprintln(os.Stderr, "test-checker-started")
		time.Sleep(time.Minute)
	}
	fmt.Fprintln(os.Stderr, "test-checker-tool-error")
	os.Exit(7)
}
