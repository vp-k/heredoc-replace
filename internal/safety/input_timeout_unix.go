//go:build unix

package safety

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// Poll before each read: inherited stdin pipes need not support Go deadlines.
func (r *inputDeadlineReader) Read(p []byte) (int, error) {
	for {
		remaining := time.Until(r.deadline)
		if remaining <= 0 {
			return 0, os.ErrDeadlineExceeded
		}
		milliseconds := min(int64(1<<31-1), int64(remaining/time.Millisecond)+1)
		fds := []unix.PollFd{{Fd: int32(fd(r.file)), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, int(milliseconds))
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if n != 0 {
			return r.file.Read(p)
		}
	}
}
