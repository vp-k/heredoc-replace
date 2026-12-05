package result

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestAgentNextActionsPreserveWriteOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result Result
		want   string
	}{
		{"written", Result{Change: "modified", Check: "pass"}, "done"},
		{"unchanged", Result{}, "done"},
		{"no-checker-for-type", Result{Change: "created", Check: "skipped"}, "done"},
		{"missing-checker", Result{Change: "created", Check: "skipped", CheckTool: "gofmt"}, "verify-syntax"},
		{"syntax-after-write", Result{Change: "modified", Check: "syntax-error"}, "fix-syntax"},
		{"checker-failed", Result{Change: "modified", Check: "tool-error"}, "verify-syntax"},
		{"checker-timeout", Result{Change: "modified", Check: "timeout"}, "verify-syntax"},
		{"post-write-overrides-syntax", Result{Code: "post-write-failed", Check: "syntax-error"}, "inspect-file"},
		{"unknown-write-overrides-check", Result{Code: "apply-unknown", Check: "skipped"}, "inspect-file"},
		{"internal-error", Result{Code: "internal-error"}, "report-error"},
		{"retry-unchanged", Result{Code: "apply-failed"}, "retry"},
		{"conflict", Result{Code: "conflict"}, "inspect-file"},
		{"undo-changed", Result{Code: "undo-changed"}, "inspect-file"},
		{"existing-target", Result{Code: "target-exists"}, "inspect-file"},
		{"ambiguous", Result{Code: "anchor-ambiguous"}, "fix-request"},
		{"truncated", Result{Code: "request-truncated"}, "resend-file"},
		{"input-timeout", Result{Code: "input-timeout"}, "resend-file"},
		{"invalid-option-value", Result{Code: "invalid-value"}, "fix-command"},
		{"encoding", Result{Code: "request-encoding"}, "fix-request"},
		{"hardlink", Result{Code: "target-hardlink"}, "use-other-tool"},
		{"lock", Result{Code: "locked"}, "fix-environment"},
		{"command", Result{Code: "unknown-option"}, "fix-command"},
		{"future-code", Result{Code: "future-error"}, "inspect-file"},
		{"future-check", Result{Check: "future-check"}, "inspect-file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := tc.result
			r.Path = "한글.txt"
			output := r.FormatAgent()
			if strings.Count(output, "\n") != 1 || !strings.HasSuffix(output, "\n") {
				t.Fatalf("expected one result line: %q", output)
			}
			for _, b := range []byte(strings.TrimSuffix(output, "\n")) {
				if b < 0x20 || b > 0x7e {
					t.Fatalf("non-ASCII agent output: %q", output)
				}
			}
			var got, normal map[string]any
			if err := json.Unmarshal([]byte(output), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(r.Format(true)), &normal); err != nil {
				t.Fatal(err)
			}
			if got["next_action"] != tc.want || got["exit_code"] != float64(r.Exit()) {
				t.Fatalf("agent action/exit: %s", output)
			}
			delete(got, "next_action")
			delete(got, "exit_code")
			if !reflect.DeepEqual(got, normal) {
				t.Fatalf("agent mode changed the underlying result: got %v, want %v", got, normal)
			}
		})
	}
}
