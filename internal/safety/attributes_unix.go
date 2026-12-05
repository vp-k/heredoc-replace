//go:build unix

package safety

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

func fingerprint(f *os.File, state info) (attributeFingerprint, error) {
	if uid := os.Geteuid(); uid != 0 {
		if state.owner != uint32(uid) {
			return attributeFingerprint{}, errors.New("target owner cannot be preserved")
		}
		if state.group != uint32(os.Getegid()) {
			groups, err := os.Getgroups()
			if err != nil {
				return attributeFingerprint{}, err
			}
			if !slices.Contains(groups, int(state.group)) {
				return attributeFingerprint{}, errors.New("target group cannot be preserved")
			}
		}
	}
	if err := checkACL(f); err != nil {
		return attributeFingerprint{}, err
	}
	attrs, err := readXattrs(f)
	if err != nil {
		return attributeFingerprint{}, err
	}
	keys := make([]string, 0, len(attrs))
	for key := range attrs {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	h := sha256.New()
	fmt.Fprintf(h, "%d\x00%d\x00%d\x00", state.flags&07777, state.owner, state.group)
	for _, key := range keys {
		value := attrs[key]
		fmt.Fprintf(h, "%s\x00%d\x00", key, len(value))
		h.Write(value)
	}
	sum := fmt.Sprintf("%x", h.Sum(nil))
	return attributeFingerprint{stored: sum, preserved: sum}, nil
}

func readXattrs(f *os.File) (map[string][]byte, error) {
	n, err := unix.Flistxattr(fd(f), nil)
	if err != nil {
		return nil, err
	}
	names := make([]byte, n)
	if n != 0 {
		n, err = unix.Flistxattr(fd(f), names)
		if err != nil {
			return nil, err
		}
	}
	attrs := make(map[string][]byte)
	for _, key := range strings.Split(string(names[:n]), "\x00") {
		if key == "" {
			continue
		}
		size, err := unix.Fgetxattr(fd(f), key, nil)
		if err != nil {
			return nil, err
		}
		value := make([]byte, size)
		if size != 0 {
			n, err := unix.Fgetxattr(fd(f), key, value)
			if err != nil {
				return nil, err
			}
			value = value[:n]
		}
		attrs[key] = value
	}
	return attrs, nil
}
