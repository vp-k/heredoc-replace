package safety

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const shareRW = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE
const shareAll = shareRW | windows.FILE_SHARE_DELETE
const dirRead = windows.FILE_LIST_DIRECTORY | windows.FILE_READ_ATTRIBUTES | windows.FILE_TRAVERSE
const noFollow = windows.FILE_OPEN_REPARSE_POINT
const linkTag = 0xa000000c
const junctionTag = 0xa0000003

func isSeparator(r rune) bool { return r == '\\' || r == '/' }

func deviceNamespace(path string) bool {
	path = strings.ReplaceAll(path, "/", "\\")
	return strings.HasPrefix(path, "\\\\?\\") || strings.HasPrefix(path, "\\\\.\\") || strings.HasPrefix(path, "\\??\\")
}

func validRootForm(path string) bool {
	if path == "" || deviceNamespace(path) || strings.ContainsRune(path, 0) {
		return false
	}
	return filepath.IsAbs(path) || filepath.VolumeName(path) == "" && !isSeparator(rune(path[0]))
}

func validTargetForm(path string) bool { return validRootForm(path) }

func allowedName(name string) bool {
	if strings.ContainsRune(name, ':') || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return false
	}
	prefix, _, _ := strings.Cut(name, ".")
	prefix = strings.ToUpper(strings.TrimRight(prefix, " "))
	switch prefix {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return false
	}
	return !(strings.HasPrefix(prefix, "COM") || strings.HasPrefix(prefix, "LPT")) ||
		!oneDeviceDigit(prefix[3:])
}

func oneDeviceDigit(s string) bool {
	return len(s) == 1 && s[0] >= '0' && s[0] <= '9' || s == "¹" || s == "²" || s == "³"
}

func fd(f *os.File) windows.Handle { return windows.Handle(f.Fd()) }

func pathToWindows(path string) string {
	if strings.HasPrefix(path, "\\\\") {
		return "\\\\?\\UNC\\" + path[2:]
	}
	return "\\\\?\\" + path
}

func openDirectory(path string) (*os.File, error) {
	f, err := openFull(pathToWindows(path), dirRead, shareRW)
	if err != nil {
		return nil, err
	}
	info, err := fileStat(f)
	if err != nil || !info.mode.IsDir() {
		f.Close()
		if err == nil {
			err = windows.ERROR_DIRECTORY
		}
		return nil, err
	}
	return f, nil
}

func openFull(path string, access, share uint32) (*os.File, error) {
	winPath, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(winPath, access, share, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func relativeOpen(dir *os.File, name string, access, share, disposition, opts uint32, security *windows.SECURITY_DESCRIPTOR) (*os.File, error) {
	unicode, err := windows.NewNTUnicodeString(name)
	if err != nil {
		return nil, err
	}
	oa := windows.OBJECT_ATTRIBUTES{
		RootDirectory: fd(dir), ObjectName: unicode, Attributes: windows.OBJ_CASE_INSENSITIVE,
		SecurityDescriptor: security,
	}
	oa.Length = uint32(unsafe.Sizeof(oa))
	var iosb windows.IO_STATUS_BLOCK
	var h windows.Handle
	err = windows.NtCreateFile(&h, access|windows.SYNCHRONIZE, &oa, &iosb, nil, 0, share, disposition, opts|windows.FILE_SYNCHRONOUS_IO_NONALERT, 0, 0)
	if status, ok := err.(windows.NTStatus); ok {
		err = status.Errno()
	}
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), name), nil
}

func openChildDir(dir *os.File, name string) (*os.File, error) {
	return relativeOpen(dir, name, dirRead, shareRW, windows.FILE_OPEN, noFollow|windows.FILE_DIRECTORY_FILE, nil)
}

func pinDirectory(dir *os.File) (*os.File, error) { return openChildDir(dir, "") }

func inspect(dir *os.File, name string) (info, error) {
	f, err := relativeOpen(dir, name, windows.FILE_READ_ATTRIBUTES, shareAll, windows.FILE_OPEN, noFollow, nil)
	if err != nil {
		return info{}, err
	}
	defer f.Close()
	return fileStat(f)
}

func openRegular(dir *os.File, name string) (*os.File, error) {
	return relativeOpen(dir, name, windows.GENERIC_READ, shareAll, windows.FILE_OPEN, noFollow|windows.FILE_NON_DIRECTORY_FILE, nil)
}

func fileStat(file *os.File) (info, error) {
	var data windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(fd(file), &data); err != nil {
		return info{}, err
	}
	result := info{
		id:    identity{uint64(data.VolumeSerialNumber), uint64(data.FileIndexHigh)<<32 | uint64(data.FileIndexLow)},
		nlink: uint64(data.NumberOfLinks), flags: data.FileAttributes,
		size:    int64(uint64(data.FileSizeHigh)<<32 | uint64(data.FileSizeLow)),
		modtime: data.LastWriteTime.Nanoseconds(),
	}
	switch {
	case data.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0:
		var tag [8]byte
		if err := windows.GetFileInformationByHandleEx(fd(file), windows.FileAttributeTagInfo, &tag[0], uint32(len(tag))); err != nil {
			return info{}, err
		}
		switch binary.LittleEndian.Uint32(tag[4:]) {
		case linkTag, junctionTag:
			result.mode = fs.ModeSymlink
		default:
			result.mode = fs.ModeIrregular
		}
	case data.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0:
		result.mode = fs.ModeDir
	}
	return result, nil
}

func physical(file *os.File) (string, error) {
	buf := make([]uint16, 256)
	for {
		n, err := windows.GetFinalPathNameByHandle(fd(file), &buf[0], uint32(len(buf)), 0)
		if err != nil {
			return "", err
		}
		if n >= uint32(len(buf)) {
			buf = make([]uint16, n+1)
			continue
		}
		path := windows.UTF16ToString(buf[:n])
		if p, ok := strings.CutPrefix(path, "\\\\?\\UNC\\"); ok {
			return "\\\\" + p, nil
		}
		return strings.TrimPrefix(path, "\\\\?\\"), nil
	}
}

func openObserved(dir *os.File, name string) (*os.File, error) {
	return relativeOpen(dir, name, windows.FILE_READ_ATTRIBUTES, shareAll, windows.FILE_OPEN, noFollow, nil)
}

var errVolumeLink = errors.New("link points to a volume GUID")

func readLink(dir *os.File, name string) (string, error) {
	f, err := relativeOpen(dir, name, windows.FILE_READ_ATTRIBUTES, shareAll, windows.FILE_OPEN, noFollow, nil)
	if err != nil {
		return "", err
	}
	defer f.Close()
	var buf [16384]byte
	var n uint32
	if err := windows.DeviceIoControl(fd(f), windows.FSCTL_GET_REPARSE_POINT, nil, 0, &buf[0], uint32(len(buf)), &n, nil); err != nil {
		return "", err
	}
	if n < 16 {
		return "", errors.New("invalid reparse data")
	}
	start := 16
	switch binary.LittleEndian.Uint32(buf[:4]) {
	case linkTag:
		start = 20
	case junctionTag:
	default:
		return "", errors.New("link reparse tag changed")
	}
	first := start + int(binary.LittleEndian.Uint16(buf[8:10]))
	length := int(binary.LittleEndian.Uint16(buf[10:12]))
	if first+length > int(n) || length%2 != 0 {
		return "", errors.New("invalid reparse name")
	}
	part := make([]uint16, length/2)
	for i := range part {
		part[i] = binary.LittleEndian.Uint16(buf[first+2*i:])
	}
	link := windows.UTF16ToString(part)
	if p, ok := strings.CutPrefix(link, "\\??\\UNC\\"); ok {
		return "\\\\" + p, nil
	}
	if p, ok := strings.CutPrefix(link, "\\??\\"); ok {
		if strings.HasPrefix(strings.ToLower(p), "volume{") {
			return "", errVolumeLink
		}
		if filepath.IsAbs(p) {
			return p, nil
		}
	}
	return link, nil
}

var queryVolume = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtQueryVolumeInformationFile")

func supportedVolume(dir *os.File) error {
	var name [64]uint16
	if err := windows.GetVolumeInformationByHandle(fd(dir), nil, 0, nil, nil, nil, &name[0], uint32(len(name))); err != nil {
		return err
	}
	if filesystem := windows.UTF16ToString(name[:]); filesystem != "NTFS" {
		return fmt.Errorf("unsupported filesystem %s", filesystem)
	}
	var iosb windows.IO_STATUS_BLOCK
	var device [2]uint32
	status, _, _ := queryVolume.Call(uintptr(fd(dir)), uintptr(unsafe.Pointer(&iosb)), uintptr(unsafe.Pointer(&device[0])), 8, 4)
	if int32(status) < 0 {
		return windows.NTStatus(status)
	}
	if device[1]&0x10 != 0 {
		return errors.New("remote NTFS is unsupported")
	}
	return nil
}
