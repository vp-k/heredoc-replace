package safety

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

func physical(file *os.File) (string, error) {
	var buf [unix.PathMax]byte
	_, err := unix.FcntlInt(file.Fd(), unix.F_GETPATH, int(uintptr(unsafe.Pointer(&buf[0]))))
	return unix.ByteSliceToString(buf[:]), err
}

func supportedVolume(dir *os.File) error {
	var filesystem unix.Statfs_t
	if err := unix.Fstatfs(fd(dir), &filesystem); err != nil {
		return err
	}
	kind := unix.ByteSliceToString(filesystem.Fstypename[:])
	if filesystem.Flags&unix.MNT_LOCAL == 0 || kind != "apfs" && kind != "hfs" {
		return fmt.Errorf("unsupported filesystem %s", kind)
	}
	return nil
}
