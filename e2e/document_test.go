package e2e

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestDocumentedFileBytes(t *testing.T) {
	const end = "@@@ END 7c41 ✓\n"
	block := func(old, next string) string {
		return "@@@ OLD 7c41\n" + old + "@@@ NEW 7c41\n" + next + "@@@ DONE 7c41\n"
	}
	for _, tc := range []struct {
		name, before, request, after string
		overwrite                    bool
		removed, added               int
	}{
		{"02v1/E2/replace", "x = 1\nprint(x)", block("print(x)\n", "print(x + 1)\n"), "x = 1\nprint(x + 1)", false, 1, 1},
		{"02v1/E2/write-noeol", "x = 1\nprint(x)", "@@@ WRITE 7c41 noeol\nx = 1\nprint(x)\n@@@ DONE 7c41\n", "x = 1\nprint(x)", true, 0, 0},
		{"02v1/E2/write-eol", "x = 1\nprint(x)", "@@@ WRITE 7c41\nx = 1\nprint(x)\n@@@ DONE 7c41\n", "x = 1\nprint(x)\n", true, 0, 0},
		{"03v1/E3/korean", "제목: 회의록\r\n참석: 김, 이\r\n\r\n결정: 보류\r\n다음: 월요일\r\n",
			block("결정: 보류\n", "결정: 승인\n담당: 박\n") + block("참석: 김, 이\n", "참석: 김, 이, 최\n"),
			"제목: 회의록\r\n참석: 김, 이, 최\r\n\r\n결정: 승인\r\n담당: 박\r\n다음: 월요일\r\n", false, 2, 3},
		{"03v1/E7a", "a\r\nb\nc\r\nd\r\n", block("b\nc\n", "b\nx\nc\n"), "a\r\nb\nx\r\nc\r\nd\r\n", false, 0, 1},
		{"03v1/E7b", "a\r\nb\nc\r\nd\r\n", block("b\n", "B\n"), "a\r\nB\r\nc\r\nd\r\n", false, 1, 1},
		{"03v1/E7c", "a\r\nb\n", block("a\n", "a\nn\n"), "a\r\nn\nb\n", false, 0, 1},
		{"03v1/E7d", "only", block("only\n", "x\ny\n"), "x\ny", false, 1, 2},
		{"03v1/E7e", "a\nb\r\nc\n", block("b\n", "B\n"), "a\nB\nc\n", false, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			path := filepath.Join(f.root, "a.txt")
			put(t, path, tc.before, 0600)
			args := []string{"replace", "a.txt"}
			if tc.overwrite {
				args = []string{"write", "--overwrite", "a.txt"}
			}
			resp, exit := f.execute(t, release, nil, tc.request+end, args...)
			if tc.before == tc.after {
				if exit != 0 || resp.Status != "ok" || resp.Written != "no" || resp.Removed != nil || resp.Added != nil {
					t.Fatalf("identical bytes: got %+v / %d", resp, exit)
				}
			} else {
				expectWritten(t, resp, exit, "modified", tc.removed, tc.added)
			}
			expectFile(t, path, tc.after)
		})
	}
}

func TestClosedStdoutRetainsExitCode(t *testing.T) {
	for _, tc := range []struct {
		name, request string
		exit          int
	}{
		{"success", validWrite, 0},
		{"request-error", "", 21},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			cmd := f.command(ctx, release, nil, tc.request, []string{"write", "a.txt"})
			reader, writer, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer writer.Close()
			if err := reader.Close(); err != nil {
				t.Fatal(err)
			}
			var stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = writer, &stderr
			err = cmd.Run()
			exit := 0
			if e, ok := err.(*exec.ExitError); ok {
				exit = e.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if exit != tc.exit || stderr.Len() != 0 {
				t.Fatalf("exit=%d stderr=%q, want exit=%d and empty stderr", exit, &stderr, tc.exit)
			}
			if tc.exit == 0 {
				expectFile(t, filepath.Join(f.root, "a.txt"), "hello\n")
			}
		})
	}
}
