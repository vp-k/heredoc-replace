//go:build unix

package safety

import (
	"errors"
	"io/fs"
	"os"

	"myedit/internal/codes"
	"myedit/internal/fault"

	"golang.org/x/sys/unix"
)

func allowedInputPath(string) bool { return true }

func openInput(path string, injector *fault.Injector) (*os.File, error) {
	var before unix.Stat_t
	if err := unix.Stat(path, &before); err != nil {
		return nil, err
	}
	if !statInfo(before).mode.IsRegular() {
		return nil, errors.New("request is not a regular file")
	}
	if err := injector.Hit("req.stat", "after"); err != nil {
		return nil, err
	}
	handle, err := unix.Open(path, readFlags, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(handle), path)
	after, err := fileStat(f)
	if err != nil || !after.mode.IsRegular() || statInfo(before).id != after.id {
		f.Close()
		return nil, errors.Join(err, errors.New("request file changed during open"))
	}
	return f, nil
}

func stdinKind(f *os.File) (bool, *Error) {
	if f == nil {
		return false, problem(codes.RequestMissing, nil)
	}
	info, err := f.Stat()
	if errors.Is(err, unix.EBADF) {
		return false, problem(codes.RequestMissing, nil)
	}
	if err != nil {
		return false, problem(codes.InputReadFailed, err)
	}
	switch mode := info.Mode(); {
	case mode.IsRegular():
		return true, nil
	case mode&fs.ModeCharDevice != 0:
		return false, problem(codes.RequestMissing, nil)
	case mode&fs.ModeNamedPipe != 0:
		return false, nil
	case mode&fs.ModeSocket != 0:
		kind, err := unix.GetsockoptInt(fd(f), unix.SOL_SOCKET, unix.SO_TYPE)
		if err != nil || kind != unix.SOCK_STREAM {
			return false, problem(codes.InputReadFailed, err)
		}
		return false, nil
	default:
		return false, problem(codes.InputReadFailed, nil)
	}
}
