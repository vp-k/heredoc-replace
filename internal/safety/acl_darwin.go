package safety

import (
	"errors"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// Darwin's extended security attribute is returned by getattrlist, since ACLs
// may not be returned by flistxattr.
func checkACL(file *os.File) error {
	const attrCommonExtendedSecurity = 0x00400000
	type fsAttributes struct {
		count, reserved                 uint16
		common, volume, dir, file, fork uint32
	}
	list := fsAttributes{count: 5, common: attrCommonExtendedSecurity}
	var result [8192]byte
	_, _, e := unix.Syscall6(unix.SYS_FGETATTRLIST, file.Fd(), uintptr(unsafe.Pointer(&list)), uintptr(unsafe.Pointer(&result)), uintptr(len(result)), 0, 0)
	if e != 0 {
		return e
	}
	// The fixed header contains the buffer length and an attrreference. Its
	// length is zero when the filesystem supplies no extended ACL data.
	if *(*uint32)(unsafe.Pointer(&result[8])) > 0 {
		return errors.New("target has a Darwin extended ACL")
	}
	return nil
}
