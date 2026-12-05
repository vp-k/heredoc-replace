package safety

import (
	"io"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var peekInputPipe = windows.NewLazySystemDLL("kernel32.dll").NewProc("PeekNamedPipe")

// This handle has one reader. Peek avoids starting a synchronous ReadFile until
// bytes are available, and also works with inherited anonymous pipe handles.
func (r *inputDeadlineReader) Read(p []byte) (int, error) {
	for {
		remaining := time.Until(r.deadline)
		if remaining <= 0 {
			return 0, os.ErrDeadlineExceeded
		}
		var available uint32
		ok, _, err := peekInputPipe.Call(uintptr(fd(r.file)), 0, 0, 0, uintptr(unsafe.Pointer(&available)), 0)
		if ok == 0 {
			if err == windows.ERROR_BROKEN_PIPE || err == windows.ERROR_PIPE_NOT_CONNECTED {
				return 0, io.EOF
			}
			return 0, err
		}
		if available != 0 {
			return r.file.Read(p[:min(len(p), int(available))])
		}
		time.Sleep(min(remaining, 10*time.Millisecond))
	}
}
