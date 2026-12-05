package e2e

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

func checkCPU() error {
	handle := windows.CurrentProcess()
	priority, err := windows.GetPriorityClass(handle)
	if err != nil {
		return err
	}
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessAffinityMask")
	var current, system uintptr
	ok, _, callErr := proc.Call(uintptr(handle), uintptr(unsafe.Pointer(&current)), uintptr(unsafe.Pointer(&system)))
	if ok == 0 {
		return callErr
	}
	if priority != windows.IDLE_PRIORITY_CLASS || current&1 != 0 {
		return fmt.Errorf("E2E requires Idle priority and CPU 0 excluded")
	}
	return nil
}
