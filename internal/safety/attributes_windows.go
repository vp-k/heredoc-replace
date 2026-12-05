package safety

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"golang.org/x/sys/windows"
)

func fingerprint(f *os.File, state info) (attributeFingerprint, error) {
	if state.flags&(windows.FILE_ATTRIBUTE_READONLY|windows.FILE_ATTRIBUTE_ENCRYPTED) != 0 {
		return attributeFingerprint{}, errors.New("read-only or encrypted target")
	}
	sd, err := windows.GetSecurityInfo(fd(f), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return attributeFingerprint{}, err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return attributeFingerprint{}, err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return attributeFingerprint{}, err
	}
	if owner == nil || !user.User.Sid.Equals(owner) {
		return attributeFingerprint{}, errors.New("target owner is not the current user")
	}
	dacl, protected, err := daclFingerprint(sd)
	if err != nil {
		return attributeFingerprint{}, err
	}
	label, err := windows.GetSecurityInfo(fd(f), windows.SE_FILE_OBJECT, windows.LABEL_SECURITY_INFORMATION)
	if err != nil {
		return attributeFingerprint{}, err
	}
	acl, _, err := label.SACL()
	if err != nil && !errors.Is(err, windows.ERROR_OBJECT_NOT_FOUND) {
		return attributeFingerprint{}, err
	}
	if acl != nil && acl.AceCount != 0 {
		return attributeFingerprint{}, errors.New("target has an explicit integrity label")
	}
	streams, err := fingerprintStreams(f)
	if err != nil {
		return attributeFingerprint{}, err
	}
	h := sha256.New()
	stored := sha256.New()
	flags := state.flags & (windows.FILE_ATTRIBUTE_HIDDEN | windows.FILE_ATTRIBUTE_SYSTEM)
	fmt.Fprintf(h, "%d\x00%s\x00%t\x00%s\x00", flags, owner, protected, dacl)
	fmt.Fprintf(stored, "%d\x00%s\x00", flags, sd.String())
	streamDigest := io.MultiWriter(h, stored)
	for _, stream := range streams {
		fmt.Fprintf(streamDigest, "%s\x00%d\x00%x\x00", stream.name, stream.size, stream.hash)
	}
	return attributeFingerprint{stored: fmt.Sprintf("%x", stored.Sum(nil)), preserved: fmt.Sprintf("%x", h.Sum(nil))}, nil
}

func daclFingerprint(sd *windows.SECURITY_DESCRIPTOR) (string, bool, error) {
	control, _, err := sd.Control()
	if err != nil {
		return "", false, err
	}
	protected := control&windows.SE_DACL_PROTECTED != 0
	acl, _, err := sd.DACL()
	if errors.Is(err, windows.ERROR_OBJECT_NOT_FOUND) {
		return "", protected, nil
	}
	if err != nil {
		return "", false, err
	}
	// Compare every ACE and the protection bit. The auto-inheritance marker
	// can change when Windows assigns the same ACL to the replacement file.
	aclOnly, err := windows.NewSecurityDescriptor()
	if err != nil {
		return "", false, err
	}
	if err := aclOnly.SetDACL(acl, true, false); err != nil {
		return "", false, err
	}
	dacl := aclOnly.String()
	if dacl == "" {
		return "", false, errors.New("cannot serialize target DACL")
	}
	return dacl, protected, nil
}

type stream struct {
	name string
	size uint64
	hash []byte
}

func fingerprintStreams(file *os.File) ([]stream, error) {
	data := make([]byte, 1024)
	for {
		err := windows.GetFileInformationByHandleEx(fd(file), windows.FileStreamInfo, &data[0], uint32(len(data)))
		if errors.Is(err, windows.ERROR_HANDLE_EOF) {
			return nil, nil
		}
		if errors.Is(err, windows.ERROR_MORE_DATA) || errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
			data = make([]byte, len(data)*2)
			continue
		}
		if err != nil {
			return nil, err
		}
		break
	}

	var streams []stream
	for len(data) >= 24 {
		next := int(binary.LittleEndian.Uint32(data[0:4]))
		nameBytes := int(binary.LittleEndian.Uint32(data[4:8]))
		size := binary.LittleEndian.Uint64(data[8:16])
		if nameBytes <= 0 || nameBytes%2 != 0 || nameBytes > len(data)-24 {
			return nil, errors.New("invalid named stream information")
		}
		utf16 := make([]uint16, nameBytes/2)
		for i := range utf16 {
			utf16[i] = binary.LittleEndian.Uint16(data[24+2*i:])
		}
		name := windows.UTF16ToString(utf16)
		if name != "::$DATA" {
			streamFile, err := relativeOpen(file, name, windows.GENERIC_READ, shareAll, windows.FILE_OPEN, windows.FILE_NON_DIRECTORY_FILE, nil)
			if err != nil {
				return nil, err
			}
			hash := sha256.New()
			n, err := io.Copy(hash, streamFile)
			streamFile.Close()
			if err != nil || uint64(n) != size {
				return nil, errors.Join(err, errors.New("named stream size changed"))
			}
			streams = append(streams, stream{name, size, hash.Sum(nil)})
		}
		if next == 0 {
			break
		}
		if next < 24+nameBytes || next > len(data) {
			return nil, errors.New("invalid named stream offset")
		}
		data = data[next:]
	}
	slices.SortFunc(streams, func(a, b stream) int {
		switch {
		case a.name < b.name:
			return -1
		case a.name > b.name:
			return 1
		default:
			return 0
		}
	})
	return streams, nil
}
