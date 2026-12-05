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

func TestLockPrecedesMissingTarget(t *testing.T) {
	f := newFixture(t)
	control := t.TempDir()
	ready, release := filepath.Join(control, "ready"), filepath.Join(control, "release")
	plan := fmt.Sprintf("[{\"point\":\"s6.begin\",\"when\":\"before\",\"action\":\"pause\",\"ready\":%q,\"release\":%q}]", ready, release)
	first := f.faultCopy(t, plan)
	waiter := f.faultCopy(t, "[{\"point\":\"s5.begin\",\"when\":\"before\",\"action\":\"lockwait\",\"value\":300}]")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	args := []string{"replace", "missing.txt"}
	cmd := f.command(ctx, first, nil, validReplace, args)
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
			t.Fatal("first call did not acquire the lock")
		}
		time.Sleep(10 * time.Millisecond)
	}

	r, exit := f.execute(t, waiter, nil, validReplace, args...)
	requireCode(t, r, exit, "locked", 22)
	trace := faultTrace(t, waiter)
	if !strings.Contains(trace, " failure 5 locked") || strings.Count(trace, "lock.wait") < 4 {
		t.Fatalf("unexpected lock wait trace:\n%s", trace)
	}
	put(t, release, "", 0600)
	err := cmd.Wait()
	joined = true
	if fail, ok := err.(*exec.ExitError); !ok || fail.ExitCode() != 21 || !strings.Contains(out.String(), "target-not-found") {
		t.Fatalf("first call outcome %v / %s", err, &out)
	}
}
