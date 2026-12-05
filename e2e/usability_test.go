package e2e

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPatchAndReplaceAlias(t *testing.T) {
	for _, verb := range []string{"patch", "replace"} {
		t.Run(verb, func(t *testing.T) {
			f := newFixture(t)
			target := filepath.Join(f.root, "a.txt")
			put(t, target, "hello\n", 0600)
			put(t, f.input, validReplace, 0600)
			r, exit := f.execute(t, release, nil, "", verb, "a.txt", "--input="+f.input, "--agent")
			expectWritten(t, r, exit, "modified", 1, 1)
			if r.Command == nil || *r.Command != verb || r.NextAction != "done" {
				t.Fatalf("wrong command result: %+v", r)
			}
			expectFile(t, target, "there\n")
			r, exit = f.execute(t, release, nil, "", "undo", "a.txt")
			expectWritten(t, r, exit, "modified", 1, 1)
			expectFile(t, target, "hello\n")
		})
	}
}

func TestAgentModeActionableResults(t *testing.T) {
	for _, tc := range []struct {
		name, path, request, action, written string
		exit                                 int
		checker                              bool
	}{
		{"created", "a.txt", validWrite, "done", "yes", 0, false},
		{"syntax-error", "a.go", writeRequest("package p\nfunc (\n"), "fix-syntax", "yes", 10, true},
		{"missing-checker", "a.go", writeRequest("package p\n"), "verify-syntax", "yes", 0, false},
		{"bad-confirmation", "a.txt", strings.Replace(validWrite, "✓", "✔", 1), "fix-request", "no", 21, false},
		{"truncated", "a.txt", strings.TrimSuffix(validWrite, "@@@ END abcd ✓\n"), "resend-file", "no", 21, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if tc.checker {
				f.emptyPATH = filepath.Join(runtime.GOROOT(), "bin")
			}
			r, exit := f.execute(t, release, nil, tc.request, "write", tc.path, "--agent")
			if exit != tc.exit || r.ExitCode == nil || *r.ExitCode != exit || r.NextAction != tc.action || r.Written != tc.written {
				t.Fatalf("wrong next action/write state: %+v / %d", r, exit)
			}
			if tc.written == "yes" {
				readFile(t, filepath.Join(f.root, tc.path))
			} else {
				expectAbsent(t, filepath.Join(f.root, tc.path))
			}
			if tc.name == "bad-confirmation" && (r.ReqLine != 4 || !strings.Contains(r.Detail, "U+2713") || !strings.Contains(r.Detail, "U+2714")) {
				t.Fatalf("missing precise confirmation error: %+v", r)
			}
		})
	}
}

func TestAgentModeCommandErrorAndPostWriteFailure(t *testing.T) {
	f := newFixture(t)
	r, exit := f.execute(t, release, nil, "", "unknown", "a.txt", "--agent")
	if exit != 20 || r.NextAction != "fix-command" || r.ExitCode == nil || *r.ExitCode != 20 {
		t.Fatalf("command error did not use agent output: %+v / %d", r, exit)
	}
	exe := f.faultCopy(t, `[{"point":"s10.commit","when":"before","action":"fail","value":5}]`)
	r, exit = f.execute(t, exe, nil, validWrite, "write", "a.txt", "--agent")
	if exit != 12 || r.NextAction != "inspect-file" || r.ExitCode == nil || *r.ExitCode != 12 || r.Written != "yes" {
		t.Fatalf("post-write failure encouraged an unsafe action: %+v / %d", r, exit)
	}
	expectFile(t, filepath.Join(f.root, "a.txt"), "hello\n")
}

func TestNormalModeOmitsAgentMetadata(t *testing.T) {
	f := newFixture(t)
	r, exit := f.execute(t, release, nil, validWrite, "write", "a.txt")
	if exit != 0 || r.NextAction != "" || r.ExitCode != nil {
		t.Fatalf("normal output contract changed: %+v / %d", r, exit)
	}
}
