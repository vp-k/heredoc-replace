package cli

import (
	"strings"
	"testing"

	"myedit/internal/request"
)

func TestHelpCallsAndLiteralHelpPaths(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"--help"}, true},
		{[]string{"write", "--help"}, true},
		{[]string{"patch", "--help"}, true},
		{[]string{"replace", "--help"}, true},
		{[]string{"undo", "--help"}, true},
		{nil, false},
		{[]string{"unknown", "--help"}, false},
		{[]string{"--help", "--json"}, false},
		{[]string{"write", "file.txt", "--help"}, false},
		{[]string{"write", "--input=--help", "file.txt"}, false},
		{[]string{"write", "--", "--help"}, false},
	} {
		if got := HelpRequested(tc.args); got != tc.want {
			t.Errorf("HelpRequested(%q) = %v, want %v", tc.args, got, tc.want)
		}
	}
}

func TestHelpRequestExamplesCanBeCopied(t *testing.T) {
	for _, tc := range []struct{ command, heading string }{
		{"write", "Create a file (request file example):\n"},
		{"replace", "Replace part of a file:\n"},
	} {
		_, section, ok := strings.Cut(Help, tc.heading)
		if !ok {
			t.Fatal("missing help example")
		}
		body, _, _ := strings.Cut(section, "\n\n")
		parsed, problem := request.Parse(tc.command, []byte(body+"\n"))
		if problem != nil {
			t.Fatalf("copied %s example is invalid: %+v", tc.command, problem)
		}
		if tc.command == "write" && (parsed.Write == nil || len(parsed.Write.Lines) != 1 || parsed.Write.Lines[0] != "hello") {
			t.Fatalf("unexpected copied write content: %+v", parsed.Write)
		}
		if tc.command == "replace" && (len(parsed.Blocks) != 1 || strings.Join(parsed.Blocks[0].Old, "\n") != "hello" || strings.Join(parsed.Blocks[0].New, "\n") != "world") {
			t.Fatalf("unexpected copied replace content: %+v", parsed.Blocks)
		}
	}
}
