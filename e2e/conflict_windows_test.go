package e2e

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWindowsChangedDiskName(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	control := t.TempDir()
	ready, release := filepath.Join(control, "ready"), filepath.Join(control, "release")
	plan := fmt.Sprintf("[{\"point\":\"s6.begin\",\"when\":\"before\",\"action\":\"pause\",\"ready\":%q,\"release\":%q}]", ready, release)
	exe := f.faultCopy(t, plan)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := f.command(ctx, exe, nil, validReplace, []string{"replace", "a.txt"})
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	joined := false
	defer func() {
		if !joined {
			cancel()
			cmd.Wait()
		}
	}()
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("call did not reach stage 6")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.Rename(filepath.Join(f.root, "a.txt"), filepath.Join(f.root, "A.txt")); err != nil {
		t.Fatal(err)
	}
	put(t, release, "", 0600)
	err := cmd.Wait()
	joined = true
	if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 21 || !strings.Contains(out.String(), "\"code\":\"conflict\"") {
		t.Fatalf("exit %v, stdout %s", err, &out)
	}
	trace := faultTrace(t, exe)
	if !strings.Contains(trace, " failure 6 conflict") {
		t.Fatalf("wrong failure stage:\n%s", trace)
	}
}
