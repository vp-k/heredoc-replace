package safety

import (
	"io/fs"
	"os"
	"strings"

	"myedit/internal/codes"
	"myedit/internal/fault"

	"golang.org/x/sys/windows"
)

func allowedInputPath(path string) bool {
	if deviceNamespace(path) {
		return false
	}
	path = strings.ReplaceAll(path, "/", "\\")
	if strings.HasPrefix(path, "\\\\") {
		parts := pathParts(path)
		return len(parts) < 2 || !strings.EqualFold(parts[1], "pipe")
	}
	return true
}

func openInput(path string, _ *fault.Injector) (*os.File, error) {
	return openFull(pathToWindows(path), windows.GENERIC_READ, shareRW)
}

func stdinKind(f *os.File) (bool, *Error) {
	if f == nil || f.Fd() == 0 {
		return false, problem(codes.RequestMissing, nil)
	}
	if _, err := windows.GetStdHandle(windows.STD_INPUT_HANDLE); err != nil {
		return false, problem(codes.InputReadFailed, err)
	}
	i, err := f.Stat()
	if err != nil {
		return false, problem(codes.InputReadFailed, err)
	}
	switch mode := i.Mode(); {
	case mode.IsRegular():
		return true, nil
	case mode&fs.ModeCharDevice != 0:
		return false, problem(codes.RequestMissing, nil)
	case mode&fs.ModeNamedPipe != 0:
		return false, nil
	default:
		return false, problem(codes.InputReadFailed, nil)
	}
}
