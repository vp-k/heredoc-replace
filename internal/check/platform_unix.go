//go:build unix

package check

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

func platformEnvironment() []string   { return nil }
func equivalentPath(a, b string) bool { return filepath.Clean(a) == filepath.Clean(b) }
func extensions() []string            { return []string{""} }

func checkerPath(path, _ string) (string, bool) {
	actual, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", false
	}
	i, err := os.Stat(actual)
	if err != nil || !i.Mode().IsRegular() || i.Mode().Perm()&0111 == 0 {
		return "", false
	}
	if runtime.GOOS == "darwin" && path == "/usr/bin/python3" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "/usr/bin/xcode-select", "-p")
		cmd.Env = []string{"LC_ALL=C"}
		if err := cmd.Run(); err != nil {
			return "", false
		}
	}
	return actual, true
}

func createIsolation(base string) (string, error) { return os.MkdirTemp(base, "myedit-check-") }

func checkerCommand(path string, args []string, dir string) (*exec.Cmd, error) {
	return directCommand(path, args, dir), nil
}

func abnormalExit(state *os.ProcessState) bool {
	if raw, ok := state.Sys().(syscall.WaitStatus); ok {
		return raw.Signaled()
	}
	return true
}
