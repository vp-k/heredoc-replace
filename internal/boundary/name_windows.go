package boundary

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var compareStringOrdinal = windows.NewLazySystemDLL("kernel32.dll").NewProc("CompareStringOrdinal")

func EqualName(a, b string) bool {
	if a == b {
		return true
	}
	au, err := windows.UTF16FromString(a)
	if err != nil {
		return false
	}
	bu, err := windows.UTF16FromString(b)
	if err != nil {
		return false
	}
	result, _, _ := compareStringOrdinal.Call(uintptr(unsafe.Pointer(&au[0])), uintptr(len(au)-1), uintptr(unsafe.Pointer(&bu[0])), uintptr(len(bu)-1), 1)
	return result == 2
}
