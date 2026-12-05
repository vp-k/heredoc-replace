package check

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"myedit/internal/boundary"
)

func platformEnvironment() []string {
	return []string{"PATHEXT", "SystemRoot", "SystemDrive", "windir", "ComSpec"}
}

func equivalentPath(a, b string) bool {
	return boundary.EqualName(filepath.Clean(a), filepath.Clean(b))
}

func extensions() []string {
	ext := os.Getenv("PATHEXT")
	if ext == "" {
		ext = ".COM;.EXE;.BAT;.CMD"
	}
	var valid []string
	for _, part := range strings.Split(ext, ";") {
		switch asciiLower(part) {
		case ".com", ".exe", ".bat", ".cmd":
			valid = append(valid, part)
		}
	}
	return valid
}

func checkerPath(path, name string) (string, bool) {
	if name == "bash" {
		system, err := windows.GetSystemDirectory()
		if err == nil && equivalentPath(path, filepath.Join(system, "bash.exe")) ||
			strings.HasSuffix(asciiLower(filepath.Clean(path)), "\\microsoft\\windowsapps\\bash.exe") {
			return "", false
		}
	}

	alias, packageName, err := appAlias(path)
	if err != nil {
		return "", false
	}
	if alias {
		return path, !strings.HasPrefix(packageName, "Microsoft.DesktopAppInstaller_")
	}
	actual, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", false
	}
	i, err := os.Stat(actual)
	return actual, err == nil && i.Mode().IsRegular()
}

func appAlias(path string) (bool, string, error) {
	wide, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false, "", err
	}
	attrs, err := windows.GetFileAttributes(wide)
	if err != nil || attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT == 0 {
		return false, "", err
	}
	const appExecLink = 0x8000001b
	f, err := windows.CreateFile(wide, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return false, "", err
	}
	defer windows.CloseHandle(f)
	var b [16384]byte
	var n uint32
	if err := windows.DeviceIoControl(f, windows.FSCTL_GET_REPARSE_POINT, nil, 0, &b[0], uint32(len(b)), &n, nil); err != nil {
		return false, "", err
	}
	if n < 8 || binary.LittleEndian.Uint32(b[:4]) != appExecLink {
		return false, "", nil
	}
	if n < 14 || n%2 != 0 {
		return false, "", fs.ErrInvalid
	}
	name := make([]uint16, 0, (n-12)/2)
	for off := 12; off < int(n); off += 2 {
		value := binary.LittleEndian.Uint16(b[off:])
		if value == 0 {
			return true, windows.UTF16ToString(name), nil
		}
		name = append(name, value)
	}
	return false, "", fs.ErrInvalid
}

func createIsolation(base string) (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return "", err
	}
	attrs := windows.SecurityAttributes{SecurityDescriptor: sd}
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	for {
		var random [8]byte
		if _, err := rand.Read(random[:]); err != nil {
			return "", err
		}
		dir := filepath.Join(base, "myedit-check-"+hex.EncodeToString(random[:]))
		wide, err := windows.UTF16PtrFromString(dir)
		if err != nil {
			return "", err
		}
		err = windows.CreateDirectory(wide, &attrs)
		if !errors.Is(err, fs.ErrExist) {
			if err != nil {
				return "", err
			}
			return dir, nil
		}
	}
}

func checkerCommand(path string, args []string, dir string) (*exec.Cmd, error) {
	switch asciiLower(filepath.Ext(path)) {
	case ".cmd", ".bat":
		if strings.Contains(path, "%") || len(dir) < 3 || dir[1:3] != ":\\" {
			return nil, fs.ErrInvalid
		}
		sys, err := windows.GetSystemDirectory()
		if err != nil {
			return nil, err
		}
		image := filepath.Join(sys, "cmd.exe")
		cmd := directCommand(image, nil, dir)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: "\"" + image + "\" /d /e:on /v:off /s /c \"\"" + path + "\" " + strings.Join(args, " ") + "\"",
		}
		return cmd, nil
	default:
		return directCommand(path, args, dir), nil
	}
}

func abnormalExit(state *os.ProcessState) bool { return uint32(state.ExitCode()) >= 0xc0000000 }
