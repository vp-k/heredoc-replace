package safety

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func stateLocation() (path, variable string) {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), "myedit"), "LOCALAPPDATA"
}

func privateDescriptor(directory bool) (*windows.SECURITY_DESCRIPTOR, *windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, nil, err
	}
	sid := user.User.Sid
	flags := ""
	if directory {
		flags = "OICI"
	}
	sddl := "O:" + sid.String() + "D:P(A;" + flags + ";FA;;;SY)(A;" + flags + ";FA;;;" + sid.String() + ")"
	sd, err := windows.SecurityDescriptorFromString(sddl)
	return sd, sid, err
}

func privateOpen(dir *os.File, name string, directory, create, checkVolume bool, access uint32) (*os.File, error) {
	newSecurity, current, err := privateDescriptor(directory)
	if err != nil {
		return nil, err
	}
	opts, share := uint32(noFollow|windows.FILE_NON_DIRECTORY_FILE), uint32(shareAll)
	if directory {
		opts, share = noFollow|windows.FILE_DIRECTORY_FILE, shareRW
	}
	disposition := uint32(windows.FILE_OPEN)
	if create {
		disposition = windows.FILE_OPEN_IF
	}
	f, err := relativeOpen(dir, name, access|windows.READ_CONTROL|windows.WRITE_DAC, share, disposition, opts, newSecurity)
	if err != nil {
		return nil, err
	}
	if err := secureOpened(f, current, newSecurity, directory, checkVolume); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func secureOpened(f *os.File, current *windows.SID, want *windows.SECURITY_DESCRIPTOR, directory, checkVolume bool) error {
	info, err := fileStat(f)
	if err != nil {
		return err
	}
	if (directory && !info.mode.IsDir()) || (!directory && (!info.mode.IsRegular() || info.nlink != 1)) {
		return errors.New("unsafe object in state directory")
	}
	sd, err := windows.GetSecurityInfo(fd(f), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	if owner == nil || !current.Equals(owner) {
		return errors.New("state object owner is not the current user")
	}
	if checkVolume {
		if err := supportedVolume(f); err != nil {
			return err
		}
	}
	if sd.String() == want.String() {
		return nil
	}
	acl, _, err := want.DACL()
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(fd(f), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

func createPathDir(dir *os.File, name string) (*os.File, error) {
	return relativeOpen(dir, name, dirRead, shareRW, windows.FILE_OPEN_IF, noFollow|windows.FILE_DIRECTORY_FILE, nil)
}

func openStateRoot(dir *os.File, name string) (*os.File, error) {
	return privateOpen(dir, name, true, true, true, dirRead)
}

func openStateDir(dir *os.File, name string, create bool) (*os.File, error) {
	return privateOpen(dir, name, true, create, false, dirRead)
}

func openLock(dir *os.File, name string) (*os.File, error) {
	return privateOpen(dir, name, false, true, false, windows.GENERIC_READ|windows.GENERIC_WRITE)
}

func openStateFile(dir *os.File, name string) (*os.File, error) {
	return privateOpen(dir, name, false, false, false, windows.GENERIC_READ)
}

func tryLock(file *os.File) (bool, error) {
	var at windows.Overlapped
	err := windows.LockFileEx(fd(file), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &at)
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return false, nil
	}
	return err == nil, err
}
