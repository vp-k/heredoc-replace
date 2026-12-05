package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	capturePath   = "TEST_MYEDIT_CAPTURE_PATH"
	captureRoot   = "TEST_MYEDIT_CAPTURE_ROOT"
	captureBinary = "TEST_MYEDIT_CAPTURE_BINARY"
	captureBridge = "TEST_MYEDIT_CAPTURE_BRIDGE"
)

type delivery struct {
	name  string
	shell string
	form  string
	wire  string
}

type deliveredCase struct {
	name, command, request, original, want, code string
	line, block                                  int
}

func deliveryCases() []deliveredCase {
	const w = "@@@ WRITE 9f2c\n"
	const d = "@@@ DONE 9f2c\n"
	const e = "@@@ END 9f2c ✓"
	const old = "@@@ OLD 9f2c\n"
	const replace = "@@@ NEW 9f2c\n"
	return []deliveredCase{
		{"write", "write", w + "hello\n" + d + e, "", "hello\n", "", 4, 0},
		{"replace", "replace", old + "한a\n" + replace + "한b\n" + d + e, "한a\n", "한b\n", "", 6, 0},
		{"e1-plain", "write", w + "=======\n<<<<<<< HEAD\n>>>>>>> b\n@@END ✓\n" + d + e, "", "=======\n<<<<<<< HEAD\n>>>>>>> b\n@@END ✓\n", "", 7, 0},
		{"e1-other-tag", "write", w + "@@@ OLD abcd\n@@@ END abcd ✓\n  @@@ DONE 9f2c\n" + d + e, "", "@@@ OLD abcd\n@@@ END abcd ✓\n  @@@ DONE 9f2c\n", "", 6, 0},
		{"e1-old-inside", "write", w + "a\n@@@ OLD 9f2c\nb\n" + d + e, "", "", "request-syntax", 3, 1},
		{"e1-end-before-done", "write", w + "a\n" + e + "\nb\n" + d + e, "", "", "request-syntax", 3, 1},
		{"e1-end-before-cut", "write", w + "a\n" + e + "\nmore", "", "", "request-syntax", 3, 1},
		{"e1-confirmation-absent-in-body", "write", w + "@@@ END 9f2c\nb\n" + d + e, "", "", "request-syntax", 2, 1},
		{"e1-done-ends-body", "write", w + "a\n" + d + "b\n" + e, "", "", "request-syntax", 4, 0},
		{"e1-data-after-end", "write", w + "a\n" + d + e + "\n" + d + e, "", "", "request-trailing-data", 5, 0},
		{"e1-end-after-done", "write", w + "a\n" + d + e, "", "a\n", "", 4, 0},
		{"e1-split-replace", "replace", old + "a\n" + replace + "b\n" + d + old + "x\n" + replace + "y\n" + d + e, "a\nx\n", "b\ny\n", "", 11, 0},
		{"e5-before-confirmation", "write", w + "hello\n" + d + "@@@ END 9f2c ", "", "", "request-truncated", 4, 0},
		{"e5-in-body", "write", w + "hello\nwor", "", "", "request-truncated", 0, 0},
	}
}

func TestShellDelivery(t *testing.T) {
	bridgeDir := t.TempDir()
	bridge := filepath.Join(bridgeDir, filepath.Base(release))
	put(t, bridge, readFile(t, os.Args[0]), 0700)
	for _, shell := range shellDeliveries(t) {
		t.Run(shell.name, func(t *testing.T) {
			for _, tc := range deliveryCases() {
				t.Run(tc.name, func(t *testing.T) {
					f := newFixture(t)
					put(t, f.input, tc.request, 0600)
					target := filepath.Join(f.root, "a.txt")
					if tc.command == "replace" {
						put(t, target, tc.original, 0600)
					}
					capture := filepath.Join(filepath.Dir(f.input), "capture.bin")
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					cmd := f.command(ctx, shell.shell, nil, "", nil)
					cmd.Args = append([]string{shell.shell}, shellArgs(t, shell, tc, f.input)...)
					cmd.Env = append(cmd.Env, capturePath+"="+capture, captureBinary+"="+release, captureBridge+"="+filepath.ToSlash(bridge))
					var stderr bytes.Buffer
					cmd.Stderr = &stderr
					output, err := cmd.Output()
					exit := 0
					if e, ok := err.(*exec.ExitError); ok {
						exit = e.ExitCode()
					} else if err != nil {
						t.Fatal(err)
					}
					var result response
					if err := json.Unmarshal(output, &result); err != nil || stderr.Len() != 0 {
						t.Fatalf("exit %d stdout %q stderr %q / %v", exit, output, &stderr, err)
					}
					received := readFile(t, capture)
					expectedCode, expectedLine, expectedBlock := tc.code, tc.line, tc.block
					switch shell.wire {
					case "opaque":
						if received != tc.request {
							t.Errorf("request bytes %x, want %x", received, tc.request)
						}
					case "ending":
						if received != tc.request+"\n" && received != tc.request+"\r\n" {
							t.Errorf("unexpected appended bytes: %x", received)
						}
					case "ascii":
						translated := strings.Map(func(r rune) rune {
							if r > 127 {
								return '?'
							}
							return r
						}, tc.request)
						if received != "\xef\xbb\xbf"+translated+"\r\n" {
							t.Errorf("unexpected 5.1 bytes: %x", received)
						}
						if tc.code == "" || tc.code == "request-trailing-data" {
							expectedCode = "request-encoding"
							expectedLine = strings.Count(tc.request[:strings.Index(tc.request, "@@@ END 9f2c ✓")], "\n") + 1
						}
					case "observe":
						t.Logf("capture=%x code=%s req_line=%d exit=%d", received, result.Code, result.ReqLine, exit)
						return
					}
					t.Logf("capture=%x code=%s req_line=%d exit=%d", received, result.Code, result.ReqLine, exit)
					if expectedCode != "" {
						requireCode(t, result, exit, expectedCode, 21)
						if result.ReqLine != expectedLine || result.Block != expectedBlock {
							t.Fatalf("line/block %d/%d, want %d/%d", result.ReqLine, result.Block, expectedLine, expectedBlock)
						}
						if tc.command == "replace" {
							expectFile(t, target, tc.original)
						} else {
							expectAbsent(t, target)
						}
						return
					}
					if result.Status != "ok" || result.Written != "yes" || exit != 0 {
						t.Fatalf("result %+v / %d", result, exit)
					}
					expectFile(t, target, tc.want)
				})
			}
		})
	}
}

func bashDelivery(tc deliveredCase, input, form string) []string {
	command := "\"$" + captureBridge + "\" " + tc.command + " a.txt --json"
	switch form {
	case "input":
		command += " --input " + shellQuote(filepath.ToSlash(input))
	case "redirect":
		command += " < " + shellQuote(filepath.ToSlash(input))
	case "heredoc":
		command += " <<'MYEDIT_9F2C'\n" + tc.request + "\nMYEDIT_9F2C\n"
	}
	return []string{"-c", command}
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func powerShellDelivery(t *testing.T, tc deliveredCase, input, form string) []string {
	t.Helper()
	call := "& $env:" + captureBridge + " " + tc.command + " a.txt --json"
	path := "'" + strings.ReplaceAll(input, "'", "''") + "'"
	var script string
	switch form {
	case "input":
		script = call + " --input " + path
	case "raw":
		script = "Get-Content -Raw -Encoding UTF8 -LiteralPath " + path + " | " + call
	case "here", "utf8":
		script = "$body = @'\n" + tc.request + "\n'@\n$body | " + call
		if form == "utf8" {
			script = "$OutputEncoding = New-Object System.Text.UTF8Encoding $false\n" + script
		}
	}
	file := filepath.Join(t.TempDir(), "invoke.ps1")
	put(t, file, "\xef\xbb\xbf"+script+"\nexit $LASTEXITCODE\n", 0600)
	return []string{"-NoProfile", "-NonInteractive", "-File", file}
}

func captureAndRun() int {
	if path := os.Getenv(captureRoot); path != "" {
		if err := os.WriteFile(path, []byte(os.Getenv("MYEDIT_ROOT")), 0600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	args := os.Args[1:]
	var data []byte
	var err error
	for i, arg := range args {
		if arg == "--input" && i+1 < len(args) {
			data, err = os.ReadFile(args[i+1])
			break
		}
		if path, ok := strings.CutPrefix(arg, "--input="); ok {
			data, err = os.ReadFile(path)
			break
		}
	}
	if data == nil && err == nil {
		data, err = io.ReadAll(os.Stdin)
	}
	if err == nil {
		err = os.WriteFile(os.Getenv(capturePath), data, 0600)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cmd := exec.Command(os.Getenv(captureBinary), args...)
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			return e.ExitCode()
		}
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
