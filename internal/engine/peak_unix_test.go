//go:build myedit_long && (linux || darwin)

package engine

import (
	"runtime"
	"syscall"
)

func peakMemory() (uint64, string, error) {
	var usage syscall.Rusage
	unit := "bytes"
	if runtime.GOOS == "linux" {
		unit = "KiB"
	}
	err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage)
	return uint64(usage.Maxrss), unit, err
}
