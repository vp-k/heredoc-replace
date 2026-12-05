package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Reference only: shows NtSetInformationFile links without cgo.
func renameNoReplace(a, b string) error {
	var iosb windows.IO_STATUS_BLOCK
	var buf [8]byte
	return windows.NtSetInformationFile(windows.InvalidHandle, &iosb, (*byte)(unsafe.Pointer(&buf[0])), 0, 65)
}
