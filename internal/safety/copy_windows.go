package safety

import (
	"errors"
	"io"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

func copyAttributes(to *os.File, original Snapshot) error {
	if !original.Exists {
		sd, err := windows.SecurityDescriptorFromString("D:")
		if err != nil {
			return err
		}
		acl, _, err := sd.DACL()
		if err != nil {
			return err
		}
		return windows.SetSecurityInfo(fd(to), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.UNPROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
	}

	const copyFlags = windows.FILE_ATTRIBUTE_HIDDEN | windows.FILE_ATTRIBUTE_SYSTEM
	basic := struct {
		times [4]int64
		flags uint32
	}{flags: original.stat.flags & copyFlags}
	if basic.flags == 0 {
		basic.flags = windows.FILE_ATTRIBUTE_NORMAL
	}
	if err := windows.SetFileInformationByHandle(fd(to), windows.FileBasicInfo, (*byte)(unsafe.Pointer(&basic)), uint32(unsafe.Sizeof(basic))); err != nil {
		return err
	}
	from := original.file
	sd, err := windows.GetSecurityInfo(fd(from), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil && !errors.Is(err, windows.ERROR_OBJECT_NOT_FOUND) {
		return err
	}
	control, _, err := sd.Control()
	if err != nil {
		return err
	}
	flags := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION | windows.UNPROTECTED_DACL_SECURITY_INFORMATION)
	if control&windows.SE_DACL_PROTECTED != 0 {
		flags = windows.DACL_SECURITY_INFORMATION | windows.PROTECTED_DACL_SECURITY_INFORMATION
	}
	if err := windows.SetSecurityInfo(fd(to), windows.SE_FILE_OBJECT, flags, nil, nil, acl, nil); err != nil {
		return err
	}

	streams, err := fingerprintStreams(from)
	if err != nil {
		return err
	}
	for _, stream := range streams {
		if err := copyStream(from, to, stream.name); err != nil {
			return err
		}
	}
	return nil
}

func copyStream(from, to *os.File, name string) error {
	in, err := relativeOpen(from, name, windows.GENERIC_READ, shareAll, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, nil)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := relativeOpen(to, name, windows.GENERIC_WRITE, shareAll, windows.FILE_CREATE, windows.FILE_NON_DIRECTORY_FILE, nil)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = syncFile(out)
	}
	return errors.Join(err, out.Close())
}
