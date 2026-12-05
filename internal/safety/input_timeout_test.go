package safety

import (
	"os"
	"strings"
	"testing"
	"time"

	"myedit/internal/codes"
)

func TestInputDeadlineBoundsReception(t *testing.T) {
	for _, closed := range []bool{true, false} {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte("abc")); err != nil {
			t.Fatal(err)
		}
		if closed {
			w.Close()
		}
		timeout := 30 * time.Millisecond
		if closed {
			timeout = time.Second
		}
		reader := &inputDeadlineReader{file: r, deadline: time.Now().Add(timeout)}
		data, problem := readRequest(reader, 64, 8)
		r.Close()
		w.Close()
		if closed {
			if problem != nil || string(data) != "abc" {
				t.Fatalf("EOF before deadline: %q / %+v", data, problem)
			}
		} else if problem == nil || problem.Code != codes.InputTimeout || !strings.Contains(problem.Detail, "received_bytes=3") || len(data) != 0 {
			t.Fatalf("open input did not time out safely: %q / %+v", data, problem)
		}
	}
}
