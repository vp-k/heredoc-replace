package e2e

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestAdvisoryDiagnosticsPreserveFileAndUndo(t *testing.T) {
	for _, tc := range []struct {
		name, before, anchor, reason string
		hint, first, count           int
	}{
		{"indentation", "\tvalue = 1\n", "    value = 1", "indentation", 0, 1, 1},
		{"long-trailing-space", strings.Repeat("a", 100) + "  \n", strings.Repeat("a", 100), "trailing-whitespace", 0, 1, 1},
		{"line-hint", strings.Repeat("\tvalue = 1\n", 10), "    value = 1", "indentation", 8, 8, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			lines := strings.Count(tc.before, "\n")
			r, exit := f.execute(t, release, nil, writeRequest(tc.before), "write", "a.txt")
			expectWritten(t, r, exit, "created", 0, lines)
			record := filepath.Join(recordDir(f, "a.txt"), "record.json")
			saved := readFile(t, record)
			header := "@@@ OLD abcd"
			if tc.hint > 0 {
				header += fmt.Sprintf(" line=%d", tc.hint)
			}
			request := header + "\n" + tc.anchor + "\n@@@ NEW abcd\nchanged\n@@@ DONE abcd\n@@@ END abcd ✓\n"
			r, exit = f.execute(t, release, nil, request, "replace", "a.txt", "--agent")
			requireCode(t, r, exit, "anchor-not-found", 21)
			if len(r.Candidates) != tc.count || r.Candidates[0].Line != tc.first || r.Candidates[0].Reason != tc.reason || r.NextAction != "inspect-file" {
				t.Fatalf("missing advisory match: %+v", r)
			}
			candidate := r.Candidates[0]
			if candidate.Expected == candidate.Actual || utf8.RuneCountInString(candidate.Expected) > 80 || utf8.RuneCountInString(candidate.Actual) > 80 {
				t.Fatalf("hidden or oversized difference: %+v", candidate)
			}
			if tc.name == "long-trailing-space" && !strings.HasSuffix(candidate.Actual, "a  ") {
				t.Fatalf("trailing spaces were hidden: %+v", candidate)
			}
			expectFile(t, filepath.Join(f.root, "a.txt"), tc.before)
			expectFile(t, record, saved)
			r, exit = f.execute(t, release, nil, "", "undo", "a.txt")
			expectWritten(t, r, exit, "deleted", lines, 0)
		})
	}
}

func TestSHA256ConditionRejectsStaleWholeWrites(t *testing.T) {
	f := newFixture(t)
	path := filepath.Join(f.root, "settings.txt")
	old := "port = 8000\ntimeout = 10\n"
	newer := "port = 9000\ntimeout = 10\n"
	put(t, path, old, 0600)
	expected := fmt.Sprintf("%x", sha256.Sum256([]byte(old)))
	put(t, path, newer, 0600)
	r, exit := f.execute(t, release, nil, writeRequest("port = 8000\ntimeout = 20\n"), "write", "settings.txt", "--overwrite", "--expect-sha256", expected, "--agent")
	requireCode(t, r, exit, "conflict", 21)
	actual := fmt.Sprintf("%x", sha256.Sum256([]byte(newer)))
	if !strings.Contains(r.Detail, "expected_sha256="+expected) || !strings.Contains(r.Detail, "actual_sha256="+actual) || r.NextAction != "inspect-file" {
		t.Fatal(r)
	}
	expectFile(t, path, newer)
	request := "@@@ OLD abcd\ntimeout = 10\n@@@ NEW abcd\ntimeout = 20\n@@@ DONE abcd\n@@@ END abcd ✓\n"
	r, exit = f.execute(t, release, nil, request, "replace", "settings.txt", "--expect-sha256", expected)
	requireCode(t, r, exit, "conflict", 21)
	r, exit = f.execute(t, release, nil, request, "replace", "settings.txt")
	expectWritten(t, r, exit, "modified", 1, 1)
	expectFile(t, path, "port = 9000\ntimeout = 20\n")
}

func TestSHA256ConditionUsesRawBytesAndPreservesUndo(t *testing.T) {
	f := newFixture(t)
	r, exit := f.execute(t, release, nil, validWrite, "write", "a.txt")
	expectWritten(t, r, exit, "created", 0, 1)
	record := filepath.Join(recordDir(f, "a.txt"), "record.json")
	saved := readFile(t, record)
	r, exit = f.execute(t, release, nil, validReplace, "replace", "a.txt", "--expect-sha256", strings.Repeat("0", 64))
	requireCode(t, r, exit, "conflict", 21)
	expectFile(t, record, saved)
	r, exit = f.execute(t, release, nil, "", "undo", "a.txt")
	expectWritten(t, r, exit, "deleted", 1, 0)
	for _, before := range []string{"", "\xef\xbb\xbfhello\r\n"} {
		put(t, filepath.Join(f.root, "raw.txt"), before, 0640)
		hash := strings.ToUpper(fmt.Sprintf("%x", sha256.Sum256([]byte(before))))
		if err := os.Chtimes(filepath.Join(f.root, "raw.txt"), time.Now().Add(-time.Hour), time.Now().Add(-time.Hour)); err != nil {
			t.Fatal(err)
		}
		r, exit = f.execute(t, release, nil, writeRequest("updated\n"), "write", "raw.txt", "--overwrite", "--expect-sha256", hash)
		if exit != 0 || r.Written != "yes" {
			t.Fatalf("raw hash/mtime guard: %+v / %d", r, exit)
		}
		want := "updated\n"
		if before != "" {
			want = "\xef\xbb\xbfupdated\r\n"
		}
		expectFile(t, filepath.Join(f.root, "raw.txt"), want)
	}
}

func TestInputTimeoutIsBeforeWritesAndPreservesUndo(t *testing.T) {
	for _, request := range []string{"", validReplace, strings.TrimSuffix(validReplace, "@@@ END abcd ✓\n")} {
		f := newFixture(t)
		r, exit := f.execute(t, release, nil, validWrite, "write", "a.txt")
		expectWritten(t, r, exit, "created", 0, 1)
		record := filepath.Join(recordDir(f, "a.txt"), "record.json")
		saved := readFile(t, record)
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		cmd := f.command(ctx, release, reader, "", []string{"replace", "a.txt", "--input-timeout=150ms", "--agent"})
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if _, err = writer.WriteString(request); err != nil {
			t.Fatal(err)
		}
		output, err := cmd.Output()
		reader.Close()
		writer.Close()
		cancel()
		failure, ok := err.(*exec.ExitError)
		if !ok || failure.ExitCode() != 21 || stderr.Len() != 0 {
			t.Fatalf("input timeout: %v / %s / %s", err, output, &stderr)
		}
		if err = json.Unmarshal(output, &r); err != nil {
			t.Fatal(err)
		}
		if r.Code != "input-timeout" || r.Written != "no" || r.NextAction != "resend-file" || !strings.Contains(r.Detail, fmt.Sprintf("received_bytes=%d", len(request))) {
			t.Fatalf("wrong input outcome: %+v", r)
		}
		expectFile(t, filepath.Join(f.root, "a.txt"), "hello\n")
		expectFile(t, record, saved)
		r, exit = f.execute(t, release, nil, "", "undo", "a.txt")
		expectWritten(t, r, exit, "deleted", 1, 0)
	}
}

func TestInputTimeoutStillRequiresCompleteValidRequest(t *testing.T) {
	for _, tc := range []struct {
		name, request, code string
		exit                int
	}{
		{"complete", validWrite, "", 0},
		{"EOF-truncated", strings.TrimSuffix(validWrite, "@@@ END abcd ✓\n"), "request-truncated", 21},
		{"trailing-data", validWrite + "not allowed\n", "request-trailing-data", 21},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			r, exit := f.execute(t, release, nil, tc.request, "write", "a.txt", "--input-timeout=2s")
			if exit != tc.exit || r.Code != tc.code {
				t.Fatalf("unexpected framing result: %+v / %d", r, exit)
			}
			if tc.exit != 0 {
				expectAbsent(t, filepath.Join(f.root, "a.txt"))
			}
		})
	}
	f := newFixture(t)
	put(t, f.input, validWrite, 0600)
	input, err := os.Open(f.input)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	r, exit := f.execute(t, release, input, "", "write", "a.txt", "--input-timeout=1s")
	requireCode(t, r, exit, "input-read-failed", 21)
	if !strings.Contains(r.Detail, "pipe or stream socket") {
		t.Fatal(r)
	}
	expectAbsent(t, filepath.Join(f.root, "a.txt"))
}
