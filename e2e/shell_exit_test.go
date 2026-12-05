package e2e

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestShellExitCode(t *testing.T) {
	run := make(map[string]delivery)
	for _, d := range shellDeliveries(t) {
		if d.form == "input" {
			run[d.name] = d
		}
	}
	selected := []struct{ name, variant string }{
		{"git-bash-input", "bash"}, {"git-bash-input", "errexit"},
		{"bash-input", "bash"}, {"bash-input", "errexit"}, {"zsh-input", "bash"},
		{"powershell-51-input", "stop"}, {"powershell-7-input", "stop"},
		{"powershell-7-input", "native-stop"}, {"pwsh-input", "stop"},
		{"cmd-input", "cmd-line"}, {"cmd-input", "cmd-batch"},
	}
	for _, tc := range selected {
		shell, exists := run[tc.name]
		if !exists {
			continue
		}
		t.Run(tc.name+"/"+tc.variant, func(t *testing.T) {
			for _, want := range []int{0, 21, 30} {
				t.Run(fmt.Sprint(want), func(t *testing.T) {
					f := newFixture(t)
					f.emptyPATH = strings.Join([]string{filepath.Dir(shell.shell), os.Getenv("PATH")}, string(os.PathListSeparator))
					put(t, filepath.Join(f.root, "a.txt"), "hello\n", 0600)
					binary, verb, request := release, "replace", validReplace
					if want == 21 {
						verb, request = "write", validWrite
					} else if want == 30 {
						binary = f.faultCopy(t, `[{"point":"s9.call","when":"after","action":"panic"}]`)
					}
					put(t, f.input, request, 0600)
					ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					cmd := f.command(ctx, shell.shell, nil, "", nil)
					cmd.Args = append([]string{shell.shell}, exitWrapper(t, tc.variant, f.input, verb)...)
					cmd.Env = append(cmd.Env, "MYEDIT_TEST_BINARY="+binary)
					cmd.Env = slices.DeleteFunc(cmd.Env, func(entry string) bool {
						name, _, _ := strings.Cut(entry, "=")
						return strings.EqualFold(name, "PSModulePath")
					})
					configureShellExit(cmd, tc.variant)
					var stderr bytes.Buffer
					cmd.Stderr = &stderr
					out, err := cmd.Output()
					exit := 0
					if e, ok := err.(*exec.ExitError); ok {
						exit = e.ExitCode()
					} else if err != nil {
						t.Fatal(err)
					}
					hash := fmt.Sprintf("%x", sha256.Sum256([]byte("hello\n")))
					stdout := strings.ReplaceAll(string(out), "\r\n", "\n")
					if exit != want || !strings.HasSuffix(strings.TrimSpace(stdout), fmt.Sprintf("\nexit=%d", want)) ||
						!strings.Contains(strings.ToLower(stdout), hash) || stderr.Len() != 0 {
						t.Fatalf("exit %d / stdout %q / stderr %q; want exit=%d and pre-hash %s", exit, stdout, &stderr, want, hash)
					}
				})
			}
		})
	}
}

func exitWrapper(t *testing.T, variant, input, verb string) []string {
	t.Helper()
	switch variant {
	case "bash", "errexit":
		hash := "sha256sum"
		if runtime.GOOS == "darwin" {
			hash = "shasum -a 256"
		}
		script := "if [ -e a.txt ]; then " + hash + " a.txt || :; elif [ -x . ] && ls -A . >/dev/null 2>&1; then echo pre=absent; fi\n" +
			"rc=0; \"$MYEDIT_TEST_BINARY\" " + verb + " a.txt --input=" + shellQuote(filepath.ToSlash(input)) + " || rc=$?\n" +
			"echo \"exit=$rc\"; (exit $rc)\n"
		if variant == "errexit" {
			return []string{"-e", "-c", script}
		}
		return []string{"-c", script}
	case "cmd-line", "cmd-batch":
		hash := "if exist a.txt (certutil -hashfile a.txt SHA256) else if exist .\\* (echo pre=absent)"
		call := "\"%MYEDIT_TEST_BINARY%\" " + verb + " a.txt --input=\"" + input + "\""
		if variant == "cmd-line" {
			return []string{"/d", "/v:on", "/c", "(" + hash + ") & " + call + " & echo exit=!errorlevel! & exit !errorlevel!"}
		}
		file := filepath.Join(t.TempDir(), "invoke.bat")
		put(t, file, "@echo off\r\n"+hash+"\r\n"+call+"\r\necho exit=%errorlevel%\r\nexit /b %errorlevel%\r\n", 0600)
		return []string{"/d", "/v:off", "/c", file}
	default:
		start := "$ErrorActionPreference = 'Stop'\n"
		if variant == "native-stop" {
			start += "$PSNativeCommandUseErrorActionPreference = $true\n"
		}
		script := start + "& {\n$ErrorActionPreference = 'Continue'\n$PSNativeCommandUseErrorActionPreference = $false\n" +
			"if (Test-Path -LiteralPath 'a.txt') { (Get-FileHash -LiteralPath 'a.txt' -EA Continue).Hash } else { try { $null = Get-ChildItem -LiteralPath '.' -Force -EA Stop; 'pre=absent' } catch {} }\n" +
			"$global:LASTEXITCODE = -1\n& $env:MYEDIT_TEST_BINARY " + verb + " 'a.txt' '--input=" + strings.ReplaceAll(input, "'", "''") + "'\n}\n" +
			"$rc = $LASTEXITCODE; \"exit=$rc\"; exit $rc\n"
		file := filepath.Join(t.TempDir(), "invoke.ps1")
		put(t, file, "\xef\xbb\xbf"+script, 0600)
		return []string{"-NoProfile", "-NonInteractive", "-File", file}
	}
}
