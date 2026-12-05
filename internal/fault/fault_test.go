//go:build myedit_fault

package fault

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestFaultRules(t *testing.T) {
	dir := t.TempDir()
	plan := "[{\"point\":\"s9.call\",\"when\":\"before\",\"action\":\"fail\",\"nth\":2,\"count\":2,\"value\":5}," +
		"{\"point\":\"s9.call\",\"when\":\"before\",\"action\":\"fail\",\"nth\":2,\"value\":9}," +
		"{\"point\":\"s9.call\",\"when\":\"after\",\"action\":\"fail\",\"value\":17}," +
		"{\"point\":\"s5.begin\",\"when\":\"before\",\"action\":\"lockwait\",\"value\":300}]"
	if err := os.WriteFile(filepath.Join(dir, "myedit-fault.json"), []byte(plan), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := openAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		when string
		want error
	}{
		{"before", nil}, {"after", syscall.Errno(17)}, {"before", syscall.Errno(5)}, {"before", syscall.Errno(5)}, {"before", nil},
	} {
		if got := f.Hit("s9.call", tt.when); !errors.Is(got, tt.want) {
			t.Errorf("%s returned %v, want %v", tt.when, got, tt.want)
		}
	}
	if got := f.Limit("s5.begin", "lockwait", 10*time.Second); got != 300*time.Millisecond {
		t.Errorf("lockwait = %s", got)
	}
	f.Failure(3, "path-outside-root")
	f.Close()
	trace, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("myedit-trace-%d.txt", os.Getpid())))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(trace), "3 path-outside-root") {
		t.Errorf("missing failed stage in %q", trace)
	}
}

func TestMalformedFaultPlan(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "myedit-fault.json"), []byte("["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openAt(dir); err == nil {
		t.Fatal("malformed plan accepted")
	}
}
