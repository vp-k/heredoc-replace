package safety

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func renameNoReplace(a, b *os.File, from, to string) error {
	return unix.Renameat2(fd(a), from, fd(b), to, unix.RENAME_NOREPLACE)
}

func noReplaceUnsupported(err error) bool {
	return errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EINVAL)
}

func syncFile(f *os.File) error { return unix.Fsync(fd(f)) }
