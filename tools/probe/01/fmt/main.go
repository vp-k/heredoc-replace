// Reference formatter for the 01 output contract. Prints every example line
// so the document can copy them byte for byte.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

type F struct {
	K string
	V any // string, int, []int, nil (null)
}

// quote returns an ASCII-only JSON string literal.
func quote(s string) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "\uFFFD")
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u%04x`, r)
		case r < 0x80:
			b.WriteRune(r)
		case r <= 0xffff:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			r -= 0x10000
			fmt.Fprintf(&b, `\u%04x\u%04x`, 0xd800+(r>>10), 0xdc00+(r&0x3ff))
		}
	}
	b.WriteByte('"')
	return b.String()
}

func bare(s string) bool {
	if s == "" || s == "-" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x21 || c > 0x7e || c == '"' {
			return false
		}
	}
	return true
}

func textVal(v any) string {
	switch x := v.(type) {
	case nil:
		return "-"
	case int:
		return strconv.Itoa(x)
	case []int:
		p := make([]string, len(x))
		for i, n := range x {
			p[i] = strconv.Itoa(n)
		}
		return strings.Join(p, ",")
	case string:
		if bare(x) {
			return x
		}
		return quote(x)
	}
	panic("type")
}

func jsonVal(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case int:
		return strconv.Itoa(x)
	case []int:
		p := make([]string, len(x))
		for i, n := range x {
			p[i] = strconv.Itoa(n)
		}
		return "[" + strings.Join(p, ",") + "]"
	case string:
		return quote(x)
	}
	panic("type")
}

// positional: status, command, path
func text(fs []F) string {
	parts := []string{}
	for i, f := range fs {
		if i < 3 {
			parts = append(parts, textVal(f.V))
			continue
		}
		parts = append(parts, f.K+"="+textVal(f.V))
	}
	return strings.Join(parts, " ")
}

func js(fs []F) string {
	parts := []string{}
	for _, f := range fs {
		parts = append(parts, quote(f.K)+":"+jsonVal(f.V))
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func main() {
	sk := F{"check", "skipped"}
	ex := [][]F{
		{{"status", "ok"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "yes"}, {"change", "modified"}, {"removed", 1}, {"added", 1}, {"check", "pass"}},
		{{"status", "ok"}, {"command", "write"}, {"path", "src/util/new.py"}, {"written", "yes"}, {"change", "created"}, {"removed", 0}, {"added", 12}, {"check", "pass"}},
		{{"status", "ok"}, {"command", "replace"}, {"path", "cmd/main.go"}, {"written", "yes"}, {"change", "modified"}, {"removed", 2}, {"added", 1}, {"check", "syntax-error"}, {"check_tool", "gofmt"}, {"check_line", 5}, {"check_msg", "<standard input>:5:3: expected ';', found 'EOF'"}},
		{{"status", "ok"}, {"command", "write"}, {"path", "docs/한글 메모.md"}, {"written", "yes"}, {"change", "created"}, {"removed", 0}, {"added", 3}, {"check", "skipped"}},
		{{"status", "ok"}, {"command", "undo"}, {"path", "src/util/new.py"}, {"written", "yes"}, {"change", "deleted"}, {"removed", 12}, {"added", 0}, {"check", "skipped"}},
		{{"status", "ok"}, {"command", "replace"}, {"path", "cmd/server.go"}, {"written", "yes"}, {"change", "modified"}, {"removed", 4}, {"added", 9}, {"check", "timeout"}, {"check_tool", "gofmt"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "anchor-not-found"}, {"block", 1}, {"hint", "re-read the file and copy the anchor text exactly"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "anchor-ambiguous"}, {"block", 2}, {"count", 3}, {"lines", []int{12, 40, 77}}, {"hint", "add context lines or a line number to pick one"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "line-mismatch"}, {"block", 1}, {"count", 1}, {"line", 12}, {"lines", []int{14}}, {"hint", "re-read the file and fix the line number"}},
		{{"status", "fail"}, {"command", "write"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "target-exists"}, {"hint", "use replace to edit, or add --overwrite to replace the whole file"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "request-syntax"}, {"req_line", 4}, {"hint", "check the block markers against the request format and resend"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "input-read-failed"}, {"detail", "GetFileAttributesEx req.txt: The system cannot find the file specified."}, {"hint", "check the --input path or the stdin source, then retry"}},
		{{"status", "fail"}, {"command", nil}, {"path", nil}, {"written", "no"}, sk, {"code", "bad-command"}, {"arg", "edit"}, {"hint", "use write, replace, or undo, as myedit <command> <path>"}},
		{{"status", "fail"}, {"command", "undo"}, {"path", nil}, {"written", "no"}, sk, {"code", "option-not-allowed"}, {"arg", "--root"}, {"hint", "remove the option; it does not apply to this command"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "../other/x.py"}, {"written", "no"}, sk, {"code", "path-outside-root"}, {"root", `C:\example\app`}, {"root_from", "git"}, {"hint", "use a path inside the project root; to change the root, pass --root or set MYEDIT_ROOT"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "conflict"}, {"hint", "the file changed during this call; re-read it and resend"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "no"}, sk, {"code", "apply-failed"}, {"cleanup", "failed"}, {"detail", "Access is denied."}, {"hint", "this call left the file unchanged; read detail and retry"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "src/calc.py"}, {"written", "unknown"}, sk, {"code", "apply-unknown"}, {"detail", "Access is denied."}, {"hint", "re-read the file before anything else; do not assume its content"}},
		{{"status", "fail"}, {"command", "undo"}, {"path", "src/util/new.py"}, {"written", "yes"}, {"change", "deleted"}, {"removed", 12}, {"added", 0}, sk, {"code", "post-write-failed"}, {"detail", "Access is denied."}, {"hint", "the file was written but a later step failed; re-read it; do not resend this call or undo this file"}},
		{{"status", "fail"}, {"command", "replace"}, {"path", "cmd/main.go"}, {"written", "yes"}, {"change", "modified"}, {"removed", 2}, {"added", 1}, {"check", "syntax-error"}, {"check_tool", "gofmt"}, {"check_line", 5}, {"check_msg", "<standard input>:5:3: expected ';', found 'EOF'"}, {"code", "post-write-failed"}, {"detail", "Access is denied."}, {"hint", "the file was written but a later step failed; re-read it; do not resend this call or undo this file"}},
	}
	if len(os.Args) > 1 && os.Args[1] == "openerr" {
		_, err := os.Open("no-such-file.txt")
		fmt.Println(textVal(err.Error()))
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "staterr" {
		_, err := os.Stat("req.txt")
		fmt.Println(textVal(err.Error()))
		return
	}
	which := ""
	if len(os.Args) > 1 {
		which = os.Args[1]
	}
	for _, e := range ex {
		if which == "json" {
			fmt.Println(js(e))
		} else {
			fmt.Println(text(e))
		}
	}
	// quoting cases
	if which == "quote" {
		for _, s := range []string{"a b.py", "it's \"x\".py", `C:\src\a.py`, "-", "", "tab\there", "line1\nline2", "\x01\x7f", "😀", "\xff"} {
			fmt.Printf("%q -> %s\n", s, textVal(s))
		}
	}
}
