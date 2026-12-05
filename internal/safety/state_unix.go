//go:build unix

package safety

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func createPathDir(dir *os.File, name string) (*os.File, error) {
	if err := unix.Mkdirat(fd(dir), name, 0700); err != nil && !errors.Is(err, unix.EEXIST) {
		return nil, err
	}
	return openChildDir(dir, name)
}

func secureOpened(f *os.File, directory, checkVolume bool) error {
	stat, err := fileStat(f)
	if err != nil {
		return err
	}
	if (directory && !stat.mode.IsDir()) || (!directory && (!stat.mode.IsRegular() || stat.nlink != 1)) {
		return errors.New("unsafe object in state directory")
	}
	if stat.owner != uint32(os.Geteuid()) {
		return errors.New("state object owner is not the current user")
	}
	if checkVolume {
		if err := supportedVolume(f); err != nil {
			return err
		}
	}
	mode := uint32(0600)
	if directory {
		mode = 0700
	}
	previous := stat.flags & 07777
	if secure := previous & mode; previous != secure {
		return unix.Fchmod(fd(f), secure)
	}
	return nil
}

func openStateRoot(dir *os.File, name string) (*os.File, error) {
	return stateDir(dir, name, true, true)
}

func openStateDir(dir *os.File, name string, create bool) (*os.File, error) {
	return stateDir(dir, name, create, false)
}

func stateDir(dir *os.File, name string, create, checkVolume bool) (*os.File, error) {
	var f *os.File
	var err error
	if create {
		f, err = createPathDir(dir, name)
	} else {
		f, err = openChildDir(dir, name)
	}
	if err != nil {
		return nil, err
	}
	if err := secureOpened(f, true, checkVolume); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func openLock(dir *os.File, name string) (*os.File, error) {
	f, err := openAt(dir, name, unix.O_RDWR|unix.O_CREAT|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK|unix.O_NOCTTY, 0600)
	if err != nil {
		return nil, err
	}
	if err := secureOpened(f, false, false); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func openStateFile(dir *os.File, name string) (*os.File, error) {
	f, err := openRegular(dir, name)
	if err != nil {
		return nil, err
	}
	if err := secureOpened(f, false, false); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func tryLock(file *os.File) (bool, error) {
	err := unix.Flock(fd(file), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}
