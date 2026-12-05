package safety

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func renameNoReplace(a, b *os.File, from, to string) error {
	return unix.RenameatxNp(fd(a), from, fd(b), to, unix.RENAME_EXCL)
}

func noReplaceUnsupported(err error) bool { return errors.Is(err, unix.ENOTSUP) }

func syncFile(f *os.File) error {
	_, err := unix.FcntlInt(f.Fd(), unix.F_FULLFSYNC, 0)
	return err
}
