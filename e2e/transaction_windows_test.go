package e2e

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsActualSharing(t *testing.T) {
	for _, tc := range []struct {
		name          string
		share         uint32
		code, written string
		exit          int
	}{
		{"no-delete-share", windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE, "apply-failed", "no", 23},
		{"no-read-share", 0, "apply-unknown", "unknown", 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			makeTarget(t, f)
			var openHandle windows.Handle
			defer func() {
				if openHandle != 0 {
					windows.CloseHandle(openHandle)
				}
			}()
			r, exit := pausedCall(t, f, "s9.call", "", validReplace, []string{"replace", "a.txt"}, func() {
				wide, err := windows.UTF16PtrFromString(filepath.Join(f.root, "a.txt"))
				if err != nil {
					t.Fatal(err)
				}
				openHandle, err = windows.CreateFile(wide, windows.GENERIC_READ, tc.share, nil, windows.OPEN_EXISTING, 0, 0)
				if err != nil {
					t.Fatal(err)
				}
			})
			if r.Code != tc.code || r.Written != tc.written || exit != tc.exit {
				t.Fatalf("got %+v / %d, want %s / %d", r, exit, tc.code, tc.exit)
			}
		})
	}
}

func TestWindowsNamedStreamPreservation(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	target := filepath.Join(f.root, "a.txt")
	put(t, target+":note", "metadata", 0600)
	wide, err := windows.UTF16PtrFromString(target)
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetFileAttributes(wide, windows.FILE_ATTRIBUTE_HIDDEN); err != nil {
		t.Fatal(err)
	}

	r, exit := f.execute(t, release, nil, validReplace, "replace", "a.txt")
	expectWritten(t, r, exit, "modified", 1, 1)
	expectFile(t, target+":note", "metadata")
	if attrs, err := windows.GetFileAttributes(wide); err != nil || attrs&windows.FILE_ATTRIBUTE_HIDDEN == 0 {
		t.Fatalf("hidden attribute: %x / %v", attrs, err)
	}
	if err := os.WriteFile(target+":note", []byte("updated"), 0600); err != nil {
		t.Fatal(err)
	}
	r, exit = f.execute(t, release, nil, "", "undo", "a.txt")
	expectWritten(t, r, exit, "modified", 1, 1)
	expectFile(t, target+":note", "updated")
}

func TestWindowsRetryAndReadBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, plan, code string
		exit             int
	}{
		{"check-open-shared", "[{\"point\":\"s9.check.open\",\"action\":\"fail\",\"count\":21,\"value\":3221225539}]", "io-error", 22},
		{"check-open-during-retry", "[{\"point\":\"s9.call\",\"action\":\"fail\",\"value\":3221225539},{\"point\":\"s9.check.open\",\"action\":\"fail\",\"nth\":2,\"count\":21,\"value\":3221225539}]", "apply-failed", 23},
		{"judge-open-shared", "[{\"point\":\"s9.call\",\"when\":\"after\",\"action\":\"fail\",\"value\":5},{\"point\":\"s9.judge.open\",\"action\":\"fail\",\"count\":21,\"value\":3221225539}]", "apply-unknown", 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			makeTarget(t, f)
			exe := f.faultCopy(t, tc.plan)
			r, exit := f.execute(t, exe, nil, validReplace, "replace", "a.txt")
			if r.Code != tc.code || exit != tc.exit {
				t.Fatalf("%+v / %d, want %s / %d", r, exit, tc.code, tc.exit)
			}
		})
	}
}

func TestWindowsSameSizeStreamConflict(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	stream := filepath.Join(f.root, "a.txt") + ":note"
	put(t, stream, "old", 0600)
	r, exit := pausedCall(t, f, "s8.begin", "", validReplace, []string{"replace", "a.txt"}, func() { put(t, stream, "new", 0600) })
	requireCode(t, r, exit, "conflict", 21)
	expectFile(t, stream, "new")
	expectFile(t, filepath.Join(f.root, "a.txt"), "hello\n")
}

func TestWindowsRetryConflict(t *testing.T) {
	f := newFixture(t)
	makeTarget(t, f)
	plan := ",{\"point\":\"s9.call\",\"action\":\"fail\",\"value\":3221225539}"
	path := filepath.Join(f.root, "a.txt")
	r, exit := pausedCall(t, f, "s9.retry.wait", plan, validReplace, []string{"replace", "a.txt"}, func() {
		put(t, path, "external\n", 0600)
	})
	requireCode(t, r, exit, "conflict", 21)
	expectFile(t, path, "external\n")
}
