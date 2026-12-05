package safety

import (
	"strings"
	"testing"

	"myedit/internal/codes"
)

func TestBoundedRequestReading(t *testing.T) {
	for _, tc := range []struct {
		name, data   string
		bytes, lines int
		detail       string
	}{
		{"exact-bytes", "12345", 5, 8, ""},
		{"one-byte-over", "123456789", 5, 8, "bytes"},
		{"exact-lines", "a\r\nb\r\nc", 32, 3, ""},
		{"exact-lines-with-eol", "a\r\nb\nc\n", 32, 3, ""},
		{"one-line-over", "a\r\nb\nc\nzmore", 32, 3, "lines"},
		{"cr-is-content", "1\r2\r3", 32, 1, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := strings.NewReader(tc.data)
			b, problem := readRequest(r, tc.bytes, tc.lines)
			if tc.detail == "" {
				if problem != nil || string(b) != tc.data {
					t.Fatalf("got %q / %v", b, problem)
				}
				return
			}
			if problem == nil || problem.Code != codes.RequestTooLarge || problem.Detail != tc.detail || r.Len() == 0 {
				t.Fatalf("got %q / %v with %d unread bytes", b, problem, r.Len())
			}
		})
	}
}
