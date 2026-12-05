//go:build myedit_long

package safety

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestLongReplacementVisibility(t *testing.T) {
	iterations := 1000
	if runtime.GOOS == "windows" {
		iterations = 10000
	}
	root := t.TempDir()
	dir, err := openDirectory(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	if err := supportedVolume(dir); err != nil {
		t.Fatal(err)
	}
	const target = "target.txt"
	contents := [2][]byte{bytes.Repeat([]byte("1234"), 256), bytes.Repeat([]byte("abcdefgh"), 128)}
	if err := os.WriteFile(filepath.Join(root, target), contents[0], 0600); err != nil {
		t.Fatal(err)
	}
	type observation struct {
		open, missing, invalid int
		err                    error
	}
	stop := make(chan struct{})
	ready := make(chan struct{})
	read := make(chan observation, 1)
	go func() {
		var obs observation
		first := true
		for {
			select {
			case <-stop:
				read <- obs
				return
			default:
			}
			f, err := openRegular(dir, target)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				obs.missing++
			case err != nil:
				obs.err = err
			default:
				data, err := io.ReadAll(f)
				f.Close()
				obs.open++
				if err != nil || (!bytes.Equal(data, contents[0]) && !bytes.Equal(data, contents[1])) {
					obs.invalid++
				}
			}
			if first {
				close(ready)
				first = false
			}
		}
	}()
	joined := false
	defer func() {
		if !joined {
			close(stop)
			<-read
		}
	}()
	<-ready

	start := time.Now()
	denied := 0
	var writeErr error
	for i := 0; i < iterations; i++ {
		temp, name, err := createTemp(dir, false)
		if err != nil {
			writeErr = err
			break
		}
		if _, err = temp.Write(contents[(i+1)%2]); err == nil {
			err = renameObject(temp, dir, dir, name, target, true)
		}
		temp.Close()
		if err != nil {
			if cleanupErr := removeIfID(dir, name, "", false); cleanupErr != nil {
				writeErr = errors.Join(err, cleanupErr)
				break
			}
			var status interface{ Errno() syscall.Errno }
			if runtime.GOOS == "windows" && errors.As(err, &status) && errors.Is(status.Errno(), fs.ErrPermission) {
				denied++
				continue
			}
			writeErr = err
			break
		}
	}
	close(stop)
	counts := <-read
	joined = true
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	report := fmt.Sprintf("os\titerations\treads\tmissing\tinvalid\taccess_denied\telapsed_ms\theap_bytes\n%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
		runtime.GOOS, iterations, counts.open, counts.missing, counts.invalid, denied, time.Since(start).Milliseconds(), mem.HeapAlloc)
	t.Logf("\n%s", report)
	if dest := os.Getenv("MYEDIT_LONG_REPORT_DIR"); dest != "" {
		if err := os.WriteFile(filepath.Join(dest, "replacement.tsv"), []byte(report), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if writeErr != nil || counts.err != nil || counts.open == 0 || counts.missing != 0 || counts.invalid != 0 {
		t.Fatalf("write error=%v, reader observation=%+v", writeErr, counts)
	}
}
