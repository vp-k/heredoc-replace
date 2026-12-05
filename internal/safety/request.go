package safety

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"myedit/internal/codes"
	"myedit/internal/fault"
)

const inputByteLimit = 64 << 20
const inputLineLimit = 2100000

func (t *Target) ReadRequest(path string, stdin *os.File, injector *fault.Injector, timeout time.Duration) ([]byte, *Error) {
	f := stdin
	regular := false
	if path != "" {
		if !allowedInputPath(path) {
			return nil, problem(codes.InputReadFailed, nil)
		}
		var err error
		f, err = openInput(absolute(t.Root.cwd, path), injector)
		if err != nil {
			return nil, problem(codes.InputReadFailed, err)
		}
		defer f.Close()
		regular = true
	} else {
		var failure *Error
		regular, failure = stdinKind(f)
		if failure != nil {
			return nil, failure
		}
	}
	if regular {
		stat, err := fileStat(f)
		if err != nil || !stat.mode.IsRegular() {
			return nil, problem(codes.InputReadFailed, err)
		}
		if t.existed && stat.id == t.initial.id {
			return nil, problem(codes.InputIsTarget, nil)
		}
		t.requestID, t.hasRequestID = stat.id, true
	}
	if err := injector.Hit("req.read", "before"); err != nil {
		return nil, problem(codes.InputReadFailed, err)
	}
	if timeout > 0 {
		if path != "" || regular {
			return nil, &Error{Code: codes.InputReadFailed, Detail: "--input-timeout requires stdin from a pipe or stream socket; use --input for a regular request file"}
		}
		return readRequest(&inputDeadlineReader{file: f, deadline: time.Now().Add(timeout)}, inputByteLimit, inputLineLimit)
	}
	return readRequest(f, inputByteLimit, inputLineLimit)
}

type inputDeadlineReader struct {
	file     *os.File
	deadline time.Time
}

func readRequest(r io.Reader, bytesLimit, linesLimit int) ([]byte, *Error) {
	var data bytes.Buffer
	var block [32768]byte
	lines := 0
	for {
		maxRead := min(len(block), bytesLimit-data.Len()+1, linesLimit-lines+1)
		n, err := r.Read(block[:maxRead])
		if n > 0 {
			if data.Len()+n > bytesLimit {
				return nil, &Error{Code: codes.RequestTooLarge, Detail: "bytes"}
			}
			lines += bytes.Count(block[:n], []byte{'\n'})
			total := lines
			if block[n-1] != '\n' {
				total++
			}
			if total > linesLimit {
				return nil, &Error{Code: codes.RequestTooLarge, Detail: "lines"}
			}
			data.Write(block[:n])
		}
		if errors.Is(err, io.EOF) {
			return data.Bytes(), nil
		}
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return nil, &Error{Code: codes.InputTimeout, Detail: fmt.Sprintf("stdin input deadline exceeded; received_bytes=%d; request was not applied", data.Len())}
		}
		if err != nil {
			return nil, problem(codes.InputReadFailed, err)
		}
	}
}
