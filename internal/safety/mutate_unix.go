//go:build unix

package safety

import (
	"errors"
	"io/fs"
	"os"

	"golang.org/x/sys/unix"

	"myedit/internal/fault"
)

const syncDirectories = true

func syncDirectory(dir *os.File) error { return unix.Fsync(fd(dir)) }

func createDirectory(dir *os.File, name string) (*os.File, bool, error) {
	err := unix.Mkdirat(fd(dir), name, 0777)
	if err != nil && !errors.Is(err, unix.EEXIST) {
		return nil, false, err
	}
	f, openErr := openChildDir(dir, name)
	return f, err == nil, openErr
}

func createPrivateFile(dir *os.File, name string, _ bool) (*os.File, error) {
	return openAt(dir, name, unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
}

func renameObject(_, fromDir, toDir *os.File, from, to string, replace bool) error {
	if replace {
		return unix.Renameat(fd(fromDir), from, fd(toDir), to)
	}
	return renameNoReplace(fromDir, toDir, from, to)
}

func openDelete(dir *os.File, name string, _, _ bool) (*os.File, error) {
	return openRegular(dir, name)
}

func deleteTarget(_, dir *os.File, name string, _ *fault.Injector) error {
	return unix.Unlinkat(fd(dir), name, 0)
}

func removeIfID(dir *os.File, name, wantID string, isDir bool) error {
	i, err := inspect(dir, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if wantID != "" && i.id.String() != wantID {
		return nil
	}
	if isDir && !i.mode.IsDir() || !isDir && !i.mode.IsRegular() {
		return errors.New("unexpected object during removal")
	}
	flags := 0
	if isDir {
		flags = unix.AT_REMOVEDIR
	}
	err = unix.Unlinkat(fd(dir), name, flags)
	if errors.Is(err, fs.ErrNotExist) || isDir && (errors.Is(err, unix.ENOTEMPTY) || errors.Is(err, unix.EEXIST)) {
		return nil
	}
	return err
}

func sharingViolation(error) bool  { return false }
func nameCollision(err error) bool { return errors.Is(err, unix.EEXIST) }
