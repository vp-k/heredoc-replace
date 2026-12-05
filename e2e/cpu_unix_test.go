//go:build unix

package e2e

import (
	"fmt"
	"os/exec"
)

func checkCPU() error {
	if output, err := exec.Command("sh", "../tools/cpucheck.sh").CombinedOutput(); err != nil {
		return fmt.Errorf("CPU restriction check: %w: %s", err, output)
	}
	return nil
}
