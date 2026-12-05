package result

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestDocumentedResults(t *testing.T) {
	data, err := os.ReadFile("../../docs/01_cli_interface_v1.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(data), "### 예시\n")
	if !ok {
		t.Fatal("missing 01 output examples")
	}
	examples := func(kind string) []string {
		t.Helper()
		_, body, ok := strings.Cut(section, "\n```"+kind+"\n")
		if !ok {
			t.Fatalf("missing %s examples", kind)
		}
		body, _, ok = strings.Cut(body, "\n```")
		if !ok {
			t.Fatalf("missing %s closing fence", kind)
		}
		return strings.Split(body, "\n")
	}

	const syntax = "input.go:5:3: expected ';', found 'EOF'"
	const denied = "Access is denied."
	argEdit, argInput := "edit", "--input"
	syntaxError := Result{Command: "replace", Path: "cmd/main.go", Change: "modified", Removed: 2, Added: 1,
		Check: "syntax-error", CheckTool: "gofmt", CheckLine: 5, CheckMsg: syntax}
	postWriteFailed := syntaxError
	postWriteFailed.Code = "post-write-failed"
	postWriteFailed.Detail = denied

	all := []Result{
		{Command: "replace", Path: "src/calc.py", Change: "modified", Removed: 1, Added: 1, Check: "pass"},
		{Command: "write", Path: "src/util/new.py", Change: "created", Added: 12, Check: "pass"},
		syntaxError,
		{Command: "write", Path: "docs/한글 메모.md", Change: "created", Added: 3},
		{Command: "undo", Path: "src/util/new.py", Change: "deleted", Removed: 12},
		{Command: "replace", Path: "cmd/server.go", Change: "modified", Removed: 4, Added: 9, Check: "timeout", CheckTool: "gofmt"},
		{Command: "replace", Path: "src/calc.py", Code: "anchor-not-found", Block: 1},
		{Command: "replace", Path: "src/calc.py", Code: "anchor-ambiguous", Block: 2, Count: 3, Lines: []int{12, 40, 77}},
		{Command: "replace", Path: "src/calc.py", Code: "line-mismatch", Block: 1, Count: 1, Line: 12, Lines: []int{14}},
		{Command: "write", Path: "src/calc.py", Code: "target-exists"},
		{Command: "replace", Path: "src/calc.py", Code: "request-syntax", ReqLine: 4},
		{Command: "replace", Path: "src/calc.py", Code: "input-read-failed", Detail: "GetFileAttributesEx req.txt: The system cannot find the file specified."},
		{Code: "bad-command", Arg: &argEdit},
		{Command: "undo", Code: "option-not-allowed", Arg: &argInput},
		{Command: "replace", Path: "../other/x.py", Code: "path-outside-root", Root: `C:\example\app`, RootFrom: "git"},
		{Command: "replace", Path: "src/calc.py", Code: "conflict"},
		{Command: "replace", Path: "src/calc.py", Code: "apply-failed", Cleanup: true, Detail: denied},
		{Command: "replace", Path: "src/calc.py", Code: "apply-unknown", Detail: denied},
		{Command: "undo", Path: "src/util/new.py", Change: "deleted", Removed: 12, Code: "post-write-failed", Detail: denied},
		postWriteFailed,
	}
	texts := examples("text")
	rows := regexp.MustCompile(`(?m)^\| (\d+) \| [^|]+ \| (\d+) \|$`).FindAllStringSubmatch(section, -1)
	if len(texts) != len(all) || len(rows) != len(all) {
		t.Fatalf("got %d text and %d exit examples, want %d of each", len(texts), len(rows), len(all))
	}
	for i, r := range all {
		if got, want := r.Format(false), texts[i]+"\n"; got != want {
			t.Errorf("example %d: got %q, want %q", i+1, got, want)
		}
		if got, want := strconv.Itoa(r.Exit()), rows[i][2]; got != want || rows[i][1] != strconv.Itoa(i+1) {
			t.Errorf("example %d: got exit %s, want %s", i+1, got, want)
		}
	}
	jsons := examples("json")
	order := []int{1, 3, 4, 6, 8, 13, 18, 20}
	if len(jsons) != len(order) {
		t.Fatalf("got %d JSON examples, want %d", len(jsons), len(order))
	}
	for i, number := range order {
		if got, want := all[number-1].Format(true), jsons[i]+"\n"; got != want {
			t.Errorf("JSON example %d: got %q, want %q", number, got, want)
		}
	}
}
