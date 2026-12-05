package cli

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"myedit/internal/codes"
)

func TestParsePatch(t *testing.T) {
	inv, problem := Parse([]string{"patch", "a.txt", "--input=request.txt", "--agent"})
	if problem != nil || inv.Command != "patch" || inv.Path != "a.txt" || inv.Input != "request.txt" || !inv.Agent {
		t.Fatalf("patch got %+v / %+v", inv, problem)
	}
}

func str(s string) *string { return &s }

func TestParseFailures(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		code    codes.Code
		arg     *string
		command string
		json    bool
	}{
		{"no-position", nil, "bad-command", nil, "", false},
		{"wrong-command", []string{"Write", "a.py"}, "bad-command", str("Write"), "", false},
		{"repeated-before-value", []string{"write", "a.py", "--input", "r.txt", "--input="}, "option-repeated", str("--input="), "", false},
		{"unknown-undo", []string{"undo", "a.py", "--bogus"}, "unknown-option", str("--bogus"), "", false},
		{"undo-input", []string{"undo", "a.py", "--input", "r.txt"}, "option-not-allowed", str("--input"), "undo", false},
		{"undo-input-json", []string{"undo", "a.py", "--input", "r.txt", "--json"}, "option-not-allowed", str("--input"), "undo", true},
		{"undo-options-leftmost", []string{"undo", "a.py", "--overwrite", "--input=r.txt"}, "option-not-allowed", str("--overwrite"), "undo", false},
		{"replace-overwrite", []string{"replace", "a.py", "--overwrite"}, "option-not-allowed", str("--overwrite"), "replace", false},
		{"missing-before-disallowed", []string{"undo", "a.py", "--input"}, "missing-value", str("--input"), "", false},
		{"unknown-before-command", []string{"edit", "a.py", "--bogus"}, "unknown-option", str("--bogus"), "", false},
		{"json-before-value", []string{"write", "--input", "--json", "a.py"}, "missing-value", str("--input"), "", true},
		{"json-assignment", []string{"write", "a.py", "--json=1"}, "unexpected-value", str("--json=1"), "", false},
		{"unexpected-empty", []string{"write", "a.py", "--overwrite="}, "unexpected-value", str("--overwrite="), "", false},
		{"empty-arg", []string{"write", "", "extra"}, "bad-arguments", str(""), "write", false},
		{"missing-path", []string{"write", "--json"}, "bad-arguments", nil, "write", true},
		{"extra-path", []string{"write", "a.py", "extra"}, "bad-arguments", str("extra"), "write", false},
		{"bad-command-empty", []string{"", "a.py", "--json"}, "bad-command", str(""), "", true},
		{"ps7-empty", []string{"write", "--input", "", "a.py"}, "missing-value", str("--input"), "", false},
		{"ps51-no-empty", []string{"write", "--input", "a.py"}, "bad-arguments", nil, "write", false},
		{"ps51-assignment", []string{"write", "--input=", "a.py"}, "missing-value", str("--input="), "", false},
		{"no-help", []string{"--help"}, "unknown-option", str("--help"), "", false},
		{"short-option", []string{"write", "a.py", "-Dfoo", ".bar=1"}, "unknown-option", str("-Dfoo"), "", false},
		{"extra-version", []string{"--version", "--json"}, "unknown-option", str("--version"), "", true},
		{"stop-json-scan", []string{"undo", "a.py", "--bad", "--", "--json"}, "unknown-option", str("--bad"), "", false},
		{"agent-assignment", []string{"write", "a.txt", "--agent=1"}, "unexpected-value", str("--agent=1"), "", false},
		{"agent-parse-error", []string{"--bogus", "--agent"}, "unknown-option", str("--bogus"), "", true},
		{"agent-repeated", []string{"write", "a.txt", "--agent", "--agent"}, "option-repeated", str("--agent"), "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, problem := Parse(tt.args)
			if got.JSON != tt.json || got.Command != tt.command || got.Path != "" ||
				problem == nil || problem.Code != tt.code || !reflect.DeepEqual(problem.Arg, tt.arg) {
				t.Fatalf("invocation = %+v, problem = %+v, want %q / %q / json=%v", got, problem, tt.command, tt.code, tt.json)
			}
		})
	}
}

func TestConditionalOptions(t *testing.T) {
	hash := strings.Repeat("a", 64)
	for _, args := range [][]string{
		{"write", "a.txt", "--expect-sha256", strings.ToUpper(hash), "--overwrite"},
		{"replace", "a.txt", "--expect-sha256=" + hash, "--input-timeout=2s"},
	} {
		inv, problem := Parse(args)
		if problem != nil || inv.ExpectedSHA256 != hash {
			t.Fatalf("valid conditional options: %+v / %+v", inv, problem)
		}
		if args[0] == "replace" && inv.InputTimeout != 2*time.Second {
			t.Fatal(inv)
		}
	}
	for _, tc := range []struct {
		name string
		args []string
		code codes.Code
	}{
		{"short-hash", []string{"replace", "a", "--expect-sha256=abc"}, codes.InvalidValue},
		{"non-hex", []string{"replace", "a", "--expect-sha256=" + strings.Repeat("z", 64)}, codes.InvalidValue},
		{"zero", []string{"write", "a", "--input-timeout=0s"}, codes.InvalidValue},
		{"negative", []string{"write", "a", "--input-timeout=-1s"}, codes.InvalidValue},
		{"missing-unit", []string{"write", "a", "--input-timeout=2"}, codes.InvalidValue},
		{"file-timeout", []string{"write", "a", "--input=r", "--input-timeout=1s"}, codes.OptionNotAllowed},
		{"new-file-hash", []string{"write", "a", "--expect-sha256=" + hash}, codes.OptionNotAllowed},
		{"undo-hash", []string{"undo", "a", "--expect-sha256=" + hash}, codes.OptionNotAllowed},
		{"undo-timeout", []string{"undo", "a", "--input-timeout=1s"}, codes.OptionNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, problem := Parse(tc.args)
			if problem == nil || problem.Code != tc.code {
				t.Fatalf("got %+v", problem)
			}
		})
	}
}

func TestParseAccepted(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want Invocation
	}{
		{"placed-options", []string{"--json", "write", "--overwrite", "--root=project", "a.py", "--input", "r.txt"}, Invocation{Command: "write", Path: "a.py", Input: "r.txt", Root: "project", Overwrite: true, JSON: true}},
		{"negative-value", []string{"write", "--input", "-req", "a.py"}, Invocation{Command: "write", Path: "a.py", Input: "-req"}},
		{"assigned-double-hyphen", []string{"replace", "--input=--name.txt", "a.py"}, Invocation{Command: "replace", Path: "a.py", Input: "--name.txt"}},
		{"separator", []string{"write", "--", "--json"}, Invocation{Command: "write", Path: "--json"}},
		{"single-dash", []string{"undo", "--root", ".", "-"}, Invocation{Command: "undo", Path: "-", Root: "."}},
		{"ps51-removed-arg", []string{"write", "--input", "a.py", "b.py"}, Invocation{Command: "write", Path: "b.py", Input: "a.py"}},
		{"agent", []string{"write", "a.txt", "--agent"}, Invocation{Command: "write", Path: "a.txt", JSON: true, Agent: true}},
		{"agent-json", []string{"--json", "undo", "a.txt", "--agent"}, Invocation{Command: "undo", Path: "a.txt", JSON: true, Agent: true}},
		{"agent-value-path", []string{"write", "a.txt", "--input=--agent"}, Invocation{Command: "write", Path: "a.txt", Input: "--agent"}},
		{"agent-literal-path", []string{"write", "--", "--agent"}, Invocation{Command: "write", Path: "--agent"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, problem := Parse(tt.args)
			if problem != nil || got != tt.want {
				t.Fatalf("got %+v / %+v, want %+v", got, problem, tt.want)
			}
		})
	}
}
