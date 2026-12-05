//go:build myedit_long

package engine

import (
	"syscall"
	"unsafe"
)

type processMemory struct {
	size, pageFaults uint32
	peakWorkingSet   uintptr
	workingSet       uintptr
	peakPagedPool    uintptr
	pagedPool        uintptr
	peakNonpagedPool uintptr
	nonpagedPool     uintptr
	pagefile         uintptr
	peakPagefile     uintptr
}

func peakMemory() (uint64, string, error) {
	var info processMemory
	info.size = uint32(unsafe.Sizeof(info))
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, "bytes", err
	}
	proc := syscall.NewLazyDLL("psapi.dll").NewProc("GetProcessMemoryInfo")
	ok, _, err := proc.Call(uintptr(process), uintptr(unsafe.Pointer(&info)), uintptr(info.size))
	if ok == 0 {
		return 0, "bytes", err
	}
	return uint64(info.peakWorkingSet), "bytes", nil
}
