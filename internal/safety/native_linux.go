package safety

import (
	"fmt"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

func physical(file *os.File) (string, error) {
	return os.Readlink("/proc/self/fd/" + strconv.Itoa(fd(file)))
}

func supportedVolume(dir *os.File) error {
	var filesystem unix.Statfs_t
	if err := unix.Fstatfs(fd(dir), &filesystem); err != nil {
		return err
	}
	switch uint32(filesystem.Type) {
	case 0xef53, 0x58465342, 0x9123683e, 0x01021994:
		return nil
	default:
		return fmt.Errorf("unsupported filesystem 0x%x", filesystem.Type)
	}
}
