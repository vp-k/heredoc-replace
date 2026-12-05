//go:build unix

package safety

import (
	"bytes"
	"os"

	"golang.org/x/sys/unix"
)

func copyAttributes(to *os.File, original Snapshot) error {
	if !original.Exists {
		return nil
	}
	i, err := fileStat(to)
	if err != nil {
		return err
	}
	source := original.stat
	if source.owner != i.owner || source.group != i.group {
		if err := unix.Fchown(fd(to), int(source.owner), int(source.group)); err != nil {
			return err
		}
	}
	want, err := readXattrs(original.file)
	if err != nil {
		return err
	}
	have, err := readXattrs(to)
	if err != nil {
		return err
	}
	for key := range have {
		if _, needed := want[key]; !needed {
			if err := unix.Fremovexattr(fd(to), key); err != nil {
				return err
			}
		}
	}
	for key, value := range want {
		if current, exists := have[key]; !exists || !bytes.Equal(current, value) {
			if err := unix.Fsetxattr(fd(to), key, value, 0); err != nil {
				return err
			}
		}
	}
	return unix.Fchmod(fd(to), source.flags&07777)
}
