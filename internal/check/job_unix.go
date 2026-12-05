//go:build unix

package check

import (
	"errors"
	"os/exec"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

type processGroup struct{ pgid int }

func startGroup(cmd *exec.Cmd) (processGroup, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		return processGroup{}, err
	}
	return processGroup{cmd.Process.Pid}, nil
}

func (g processGroup) terminate() { unix.Kill(-g.pgid, unix.SIGKILL) }

func (g processGroup) close() {
	deadline := time.Now().Add(2 * time.Second)
	for {
		if err := unix.Kill(-g.pgid, 0); errors.Is(err, unix.ESRCH) || time.Now().After(deadline) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
