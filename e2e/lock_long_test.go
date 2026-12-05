//go:build myedit_long

package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLongDefaultLockWait(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	var elapsed time.Duration
	r, exit := pausedCall(t, f, "s7.begin", "", validReplace, []string{"replace", "a.txt"}, func() {
		start := time.Now()
		second, secondExit := f.execute(t, release, nil, validReplace, "replace", "a.txt")
		elapsed = time.Since(start)
		requireCode(t, second, secondExit, "locked", 22)
		expectFile(t, filepath.Join(f.root, "a.txt"), "hello\n")
	}, 30*time.Second)
	expectWritten(t, r, exit, "modified", 1, 1)
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	report := fmt.Sprintf("elapsed_ms\theap_bytes\n%d\t%d\n", elapsed.Milliseconds(), mem.HeapAlloc)
	t.Logf("\n%s", report)
	if dest := os.Getenv("MYEDIT_LONG_REPORT_DIR"); dest != "" {
		put(t, filepath.Join(dest, "lock-wait.tsv"), report, 0600)
	}
}
