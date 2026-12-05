package safety

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"myedit/internal/fault"
)

const renameInformationEx = 65

func syncFile(f *os.File) error    { return windows.FlushFileBuffers(fd(f)) }
func syncDirectory(*os.File) error { return nil }

const syncDirectories = false

func createDirectory(dir *os.File, name string) (*os.File, bool, error) {
	f, err := relativeOpen(dir, name, dirRead, shareRW, windows.FILE_CREATE, noFollow|windows.FILE_DIRECTORY_FILE, nil)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) || errors.Is(err, windows.ERROR_FILE_EXISTS) {
		f, err := openChildDir(dir, name)
		return f, false, err
	}
	return f, err == nil, err
}

func createPrivateFile(dir *os.File, name string, stateFile bool) (*os.File, error) {
	security, user, err := privateDescriptor(false)
	if err != nil {
		return nil, err
	}
	if !stateFile {
		sid := user.String()
		security, err = windows.SecurityDescriptorFromString("O:" + sid + "D:P(A;;FA;;;" + sid + ")")
		if err != nil {
			return nil, err
		}
	}
	access := uint32(windows.GENERIC_READ | windows.GENERIC_WRITE | windows.DELETE | windows.WRITE_DAC)
	return relativeOpen(dir, name, access, shareAll, windows.FILE_CREATE, noFollow|windows.FILE_NON_DIRECTORY_FILE, security)
}

func renameObject(file, _, parent *os.File, _, name string, replace bool) error {
	utf16, err := windows.UTF16FromString(name)
	if err != nil {
		return err
	}
	type renameData struct {
		flags uint32
		root  windows.Handle
		bytes uint32
		name  uint16
	}
	var layout renameData
	offset := unsafe.Offsetof(layout.name)
	length := 2 * (len(utf16) - 1)
	data := make([]byte, max(int(unsafe.Sizeof(layout)), int(offset)+length))
	header := (*renameData)(unsafe.Pointer(&data[0]))
	header.flags = windows.FILE_RENAME_POSIX_SEMANTICS
	if replace {
		header.flags |= windows.FILE_RENAME_REPLACE_IF_EXISTS
	}
	header.root = fd(parent)
	header.bytes = uint32(length)
	copy(unsafe.Slice(&header.name, len(utf16)-1), utf16)
	var status windows.IO_STATUS_BLOCK
	return windows.NtSetInformationFile(fd(file), &status, &data[0], uint32(len(data)), renameInformationEx)
}

func openDelete(parent *os.File, name string, isDir, readData bool) (*os.File, error) {
	access := uint32(windows.DELETE | windows.FILE_READ_ATTRIBUTES)
	opts := uint32(noFollow | windows.FILE_NON_DIRECTORY_FILE)
	if isDir {
		opts = noFollow | windows.FILE_DIRECTORY_FILE
	}
	if readData {
		access |= windows.GENERIC_READ
	}
	return relativeOpen(parent, name, access, shareAll, windows.FILE_OPEN, opts, nil)
}

func markDelete(f *os.File) error {
	flags := uint32(windows.FILE_DISPOSITION_DELETE | windows.FILE_DISPOSITION_POSIX_SEMANTICS)
	var status windows.IO_STATUS_BLOCK
	return windows.NtSetInformationFile(fd(f), &status, (*byte)(unsafe.Pointer(&flags)), 4, windows.FileDispositionInformationEx)
}

func deleteTarget(f, _ *os.File, _ string, injector *fault.Injector) error {
	if err := injector.Hit("undo.delete.set", "before"); err != nil {
		return err
	}
	if err := markDelete(f); err != nil {
		return err
	}
	if err := injector.Hit("undo.delete.set", "after"); err != nil {
		return err
	}
	if err := injector.Hit("undo.handle.close", "before"); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return injector.Hit("undo.handle.close", "after")
}

func removeIfID(dir *os.File, name, wantID string, isDir bool) error {
	f, err := openDelete(dir, name, isDir, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		if wantID != "" && (errors.Is(err, windows.ERROR_DIRECTORY) || errors.Is(err, windows.ERROR_ACCESS_DENIED)) {
			if info, inspectErr := inspect(dir, name); inspectErr == nil && info.id.String() != wantID {
				return nil
			}
		}
		return err
	}
	i, err := fileStat(f)
	if err != nil || wantID != "" && i.id.String() != wantID {
		f.Close()
		return err
	}
	if isDir && !i.mode.IsDir() || !isDir && !i.mode.IsRegular() {
		f.Close()
		return errors.New("unexpected object during removal")
	}
	err = markDelete(f)
	if isDir && (errors.Is(err, windows.STATUS_DIRECTORY_NOT_EMPTY) || errors.Is(err, windows.ERROR_DIR_NOT_EMPTY)) {
		f.Close()
		return nil
	}
	return errors.Join(err, f.Close())
}

func sharingViolation(err error) bool {
	return errors.Is(err, windows.STATUS_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_SHARING_VIOLATION) ||
		errors.Is(err, syscall.Errno(windows.STATUS_SHARING_VIOLATION))
}

func nameCollision(err error) bool {
	return errors.Is(err, windows.STATUS_OBJECT_NAME_COLLISION) || errors.Is(err, syscall.Errno(windows.STATUS_OBJECT_NAME_COLLISION)) ||
		errors.Is(err, windows.ERROR_FILE_EXISTS)
}

func noReplaceUnsupported(error) bool { return false }
