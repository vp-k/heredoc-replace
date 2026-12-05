//go:build unix

package safety

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const dirFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC
const readFlags = unix.O_RDONLY | unix.O_NONBLOCK | unix.O_NOCTTY | unix.O_CLOEXEC

var errVolumeLink = errors.New("link points to a volume GUID")

func isSeparator(r rune) bool          { return r == '/' }
func validRootForm(path string) bool   { return path != "" && !strings.ContainsRune(path, 0) }
func validTargetForm(path string) bool { return validRootForm(path) }
func allowedName(string) bool          { return true }

func fd(file *os.File) int { return int(file.Fd()) }

func openDirectory(path string) (*os.File, error) {
	n, err := unix.Open(path, dirFlags, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(n), path), nil
}

func openAt(dir *os.File, name string, flags int, perm uint32) (*os.File, error) {
	n, err := unix.Openat(fd(dir), name, flags, perm)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(n), name), nil
}

func openChildDir(dir *os.File, name string) (*os.File, error) {
	return openAt(dir, name, dirFlags|unix.O_NOFOLLOW, 0)
}

func pinDirectory(dir *os.File) (*os.File, error) { return openChildDir(dir, ".") }

func openRegular(dir *os.File, name string) (*os.File, error) {
	return openAt(dir, name, readFlags|unix.O_NOFOLLOW, 0)
}

func inspect(dir *os.File, name string) (info, error) {
	var data unix.Stat_t
	err := unix.Fstatat(fd(dir), name, &data, unix.AT_SYMLINK_NOFOLLOW)
	return statInfo(data), err
}

func fileStat(file *os.File) (info, error) {
	var data unix.Stat_t
	err := unix.Fstat(fd(file), &data)
	return statInfo(data), err
}

func statInfo(data unix.Stat_t) info {
	result := info{
		id: identity{uint64(data.Dev), uint64(data.Ino)}, nlink: uint64(data.Nlink),
		owner: data.Uid, group: data.Gid, flags: uint32(data.Mode),
		size: data.Size, modtime: data.Mtim.Nano(),
	}
	switch data.Mode & unix.S_IFMT {
	case unix.S_IFDIR:
		result.mode = fs.ModeDir
	case unix.S_IFLNK:
		result.mode = fs.ModeSymlink
	case unix.S_IFREG:
	default:
		result.mode = fs.ModeIrregular
	}
	return result
}

func openObserved(dir *os.File, name string) (*os.File, error) {
	return openRegular(dir, name)
}

func readLink(dir *os.File, name string) (string, error) {
	buf := make([]byte, 256)
	for {
		n, err := unix.Readlinkat(fd(dir), name, buf)
		if err != nil {
			return "", err
		}
		if n < len(buf) {
			return string(buf[:n]), nil
		}
		buf = make([]byte, 2*len(buf))
	}
}
