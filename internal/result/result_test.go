package result

import (
	"encoding/json"
	"strings"
	"testing"

	"myedit/internal/codes"
)

func TestUndoJSON(t *testing.T) {
	option := "--input"
	for _, tt := range []struct {
		name  string
		value Result
		want  string
		exit  int
	}{
		{"deleted", Result{Command: "undo", Path: "src/util/new.py", Change: "deleted", Removed: 12}, "{\"status\":\"ok\",\"command\":\"undo\",\"path\":\"src/util/new.py\",\"written\":\"yes\",\"change\":\"deleted\",\"removed\":12,\"added\":0,\"check\":\"skipped\"}\n", 0},
		{"option-not-allowed", Result{Command: "undo", Code: "option-not-allowed", Arg: &option}, "{\"status\":\"fail\",\"command\":\"undo\",\"path\":null,\"written\":\"no\",\"check\":\"skipped\",\"code\":\"option-not-allowed\",\"arg\":\"--input\",\"hint\":\"remove the option; it does not apply to this command\"}\n", 20},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.value.Format(true); got != tt.want {
				t.Fatalf("JSON got %q, want %q", got, tt.want)
			}
			if got := tt.value.Exit(); got != tt.exit {
				t.Errorf("exit %d, want %d", got, tt.exit)
			}
		})
	}
}

func TestValueEscapes(t *testing.T) {
	for _, tt := range []struct{ original, text, quoted string }{
		{"a.go", "a.go", "\"a.go\""},
		{"C:\\src\\a.py", "C:\\src\\a.py", "\"C:\\\\src\\\\a.py\""},
		{"<>&", "<>&", "\"<>&\""},
		{"-", "\"-\"", "\"-\""},
		{"", "\"\"", "\"\""},
		{"a\"b", "\"a\\\"b\"", "\"a\\\"b\""},
		{"한😀\n\r\t\b\x00\x7f", "\"\\ud55c\\ud83d\\ude00\\n\\r\\t\\u0008\\u0000\\u007f\"", "\"\\ud55c\\ud83d\\ude00\\n\\r\\t\\u0008\\u0000\\u007f\""},
		{"\xff\xfea\xff", "\"\\ufffda\\ufffd\"", "\"\\ufffda\\ufffd\""},
	} {
		t.Run(tt.quoted, func(t *testing.T) {
			r := Result{Code: "unknown-option", Arg: &tt.original}
			if got := r.Format(false); !strings.Contains(got, " arg="+tt.text+" hint=") {
				t.Errorf("text arg should be %q: %q", tt.text, got)
			}
			if got := r.Format(true); !strings.Contains(got, "\",\"arg\":"+tt.quoted+",\"hint\":") || !json.Valid([]byte(got)) {
				t.Errorf("JSON arg should be %q: %q", tt.quoted, got)
			}
		})
	}
}

func TestResultFieldsAndExit(t *testing.T) {
	r := Result{Command: "replace", Path: "p.go", Code: "anchor-ambiguous", Count: 8, Block: 2, Lines: []int{40, 1, 2, 3, 4, 5, 6}}
	want := "fail replace p.go written=no check=skipped code=anchor-ambiguous block=2 count=8 lines=1,2,3,4,5 hint=\"add context lines or a line number to pick one\"\n"
	if got := r.Format(false); got != want {
		t.Errorf("text got %q, want %q", got, want)
	}
	r = Result{Command: "write", Path: "p.go", Change: "created", Check: "pass", CheckTool: "bash", CheckMsg: strings.Repeat("한", 201)}
	got := r.Format(true)
	if strings.Contains(got, "check_tool") || !strings.Contains(got, "\"check_msg\":\""+strings.Repeat("\\ud55c", 197)+"...\"") {
		t.Errorf("warning formatting: %q", got)
	}
	for _, tt := range []struct {
		check, code string
		want        int
	}{
		{"pass", "", 0}, {"skipped", "", 0}, {"syntax-error", "", 10}, {"tool-error", "", 11},
		{"timeout", "", 11}, {"syntax-error", "post-write-failed", 12}, {"skipped", "apply-unknown", 30},
	} {
		r := Result{Check: tt.check, Code: codes.Code(tt.code)}
		if got := r.Exit(); got != tt.want {
			t.Errorf("exit(%+v) = %d, want %d", r, got, tt.want)
		}
	}
}
