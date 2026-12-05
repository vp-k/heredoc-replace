package e2e

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestGitBashRootConversion(t *testing.T) {
	var bash string
	for _, d := range shellDeliveries(t) {
		if d.name == "git-bash-input" {
			bash = d.shell
			break
		}
	}
	if bash == "" {
		t.Fatal("Git Bash is unavailable")
	}
	f := newFixture(t)
	bridge := filepath.Join(t.TempDir(), "capture.exe")
	put(t, bridge, readFile(t, os.Args[0]), 0700)
	put(t, f.input, validReplace, 0600)
	volume := filepath.VolumeName(f.root)
	if len(volume) != 2 || volume[1] != ':' {
		t.Fatalf("fixture is not on a drive-letter path: %q", f.root)
	}
	posix := "/" + strings.ToLower(volume[:1]) + filepath.ToSlash(strings.TrimPrefix(f.root, volume))
	dir := t.TempDir()
	receivedRoot := filepath.Join(dir, "root.txt")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := f.command(ctx, bash, nil, "", nil)
	cmd.Args = []string{bash, "-c", "MYEDIT_ROOT=" + shellQuote(posix) + " \"$" + captureBridge + "\" replace ../target.txt --json --input " + shellQuote(filepath.ToSlash(f.input))}
	cmd.Env = append(cmd.Env, capturePath+"="+filepath.Join(dir, "capture.bin"), captureBinary+"="+release, captureRoot+"="+receivedRoot, captureBridge+"="+filepath.ToSlash(bridge))
	out, err := cmd.Output()
	e, ok := err.(*exec.ExitError)
	if !ok || e.ExitCode() != 21 {
		t.Fatalf("%v / %q, want exit 21", err, out)
	}
	var result response
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatal(err)
	}
	wire := readFile(t, receivedRoot)
	t.Logf("env=%q bytes=%x root=%q root_from=%q code=%s", wire, wire, result.Root, result.RootFrom, result.Code)
	if result.Code == "path-outside-root" {
		if result.RootFrom != "env" || !strings.EqualFold(filepath.Clean(result.Root), f.root) {
			t.Fatalf("unexpected root resolution: %+v", result)
		}
	} else if result.Code != "root-invalid" {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func configureShellExit(cmd *exec.Cmd, variant string) {
	if variant == "cmd-line" {
		cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `"` + cmd.Path + `" /d /v:on /s /c "` + cmd.Args[len(cmd.Args)-1] + `"`}
	}
}

func shellDeliveries(t *testing.T) []delivery {
	t.Helper()
	if os.Getenv("CI") != "" && os.Getenv("MYEDIT_TEST_SHELLS") == "" {
		t.Skip("shell matrix runs on the primary CI runners")
	}
	ps51, _ := exec.LookPath("powershell.exe")
	ps7, _ := exec.LookPath("pwsh.exe")
	git, _ := exec.LookPath("git.exe")
	bash := filepath.Join(filepath.Dir(filepath.Dir(git)), "usr", "bin", "bash.exe")
	if ps51 == "" || ps7 == "" || git == "" {
		t.Fatalf("required Windows shells unavailable (powershell=%v pwsh=%v git=%v)", ps51 != "", ps7 != "", git != "")
	}
	return []delivery{
		{"cmd-input", os.Getenv("ComSpec"), "input", "opaque"},
		{"cmd-redirect", os.Getenv("ComSpec"), "redirect", "opaque"},
		{"git-bash-input", bash, "input", "opaque"},
		{"git-bash-redirect", bash, "redirect", "opaque"},
		{"git-bash-heredoc", bash, "heredoc", "ending"},
		{"powershell-51-input", ps51, "input", "opaque"},
		{"powershell-51-here", ps51, "here", "ascii"},
		{"powershell-51-utf8", ps51, "utf8", "observe"},
		{"powershell-7-input", ps7, "input", "opaque"},
		{"powershell-7-raw", ps7, "raw", "ending"},
		{"powershell-7-here", ps7, "here", "ending"},
	}
}

func shellArgs(t *testing.T, shell delivery, tc deliveredCase, input string) []string {
	t.Helper()
	switch shell.name {
	case "cmd-input":
		return []string{"/d", "/v:off", "/c", "%" + captureBridge + "%", tc.command, "a.txt", "--json", "--input", input}
	case "cmd-redirect":
		return []string{"/d", "/v:off", "/c", "%" + captureBridge + "%", tc.command, "a.txt", "--json", "<", input}
	case "git-bash-input", "git-bash-redirect", "git-bash-heredoc":
		return bashDelivery(tc, input, shell.form)
	default:
		return powerShellDelivery(t, tc, input, shell.form)
	}
}
