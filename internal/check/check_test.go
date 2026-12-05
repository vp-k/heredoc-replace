package check

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"myedit/internal/fault"
)

func TestEmbeddedPythonMatchesDocument(t *testing.T) {
	doc, err := os.ReadFile("../../docs/05_syntax_check_v1.md")
	if err != nil {
		t.Fatal(err)
	}
	_, text, found := bytes.Cut(doc, []byte("\x60\x60\x60python\n"))
	body, _, ended := bytes.Cut(text, []byte("\n\x60\x60\x60"))
	if !found || !ended || !bytes.Equal(append(body, '\n'), pythonScript) {
		t.Fatal("embedded Python differs from document 05")
	}
}

func TestLogicalCheckerSelection(t *testing.T) {
	for _, tt := range []struct{ path, tool, suffix string }{
		{"view.GO", "gofmt", ".go"},
		{"view.d.MTS", "tsc", ".d.mts"},
		{"view.BASH", "bash", ".bash"},
		{"view.jsx", "", ""},
		{"devcontainer.json", "", ""},
		{"tsconfig.debug.json", "", ""},
		{"tsconfig..json", "python3", ".json"},
		{".vscode/multi/a.json", "", ""},
		{"a.json", "python3", ".json"},
		{"a.py", "python3", ".py"},
	} {
		t.Run(tt.path, func(t *testing.T) {
			names, suffix := toolsFor(filepath.FromSlash(tt.path))
			tool := ""
			if len(names) != 0 {
				tool = names[0]
			}
			if suffix != tt.suffix || tool != tt.tool {
				t.Fatalf("%s %s, want %s %s", tool, suffix, tt.tool, tt.suffix)
			}
		})
	}
}

func TestDiagnosticClassification(t *testing.T) {
	dir := t.TempDir()
	for _, tt := range []struct {
		name, tool, suffix, stdout, stderr, source, want string
		exit, line                                       int
		abnormal, timeout, brokenPipe                    bool
	}{
		{"gofmt", "gofmt", ".go", "", "input.go:2:10: syntax", "", "syntax-error", 2, 2, false, false, false},
		{"gofmt-indirect-line", "gofmt", ".go", "", "new.go:20:10: syntax", "//line new.go:20\n", "syntax-error", 2, 0, false, false, false},
		{"gofmt-not-syntax", "gofmt", ".go", "", "gofmt: unavailable", "", "tool-error", 2, 0, false, false, false},
		{"python", "python3", ".py", "input.py:3:9: expected ':'", "", "", "syntax-error", 3, 3, false, false, false},
		{"python-output-first", "python3", ".py", "\ninput.py:3:9: x", "", "", "tool-error", 3, 0, false, false, false},
		{"python-json-constant", "python3", ".json", "input.json: invalid constant NaN", "", "", "syntax-error", 3, 0, false, false, false},
		{"node", "node", ".js", "", "(node:1) warning\n" + filepath.Join(dir, "input.js") + ":4\nSyntaxError: expected", "", "syntax-error", 1, 4, false, false, false},
		{"node-wrong-directory", "node", ".js", "", filepath.Join(dir, "different", "input.js") + ":4\nSyntaxError: expected", "", "tool-error", 1, 0, false, false, false},
		{"tsc", "tsc", ".ts", "input.ts(3,9): error TS1111: syntax\n  continuation", "", "", "syntax-error", 2, 3, false, false, false},
		{"tsc-lib", "tsc", ".ts", "input.ts(3,9): error TS1111: syntax", "error TS1234: lib", "", "tool-error", 2, 0, false, false, false},
		{"tsc-unicode-line", "tsc", ".ts", "input.ts(3,9): error TS1111: syntax", "", "\u2028", "syntax-error", 2, 0, false, false, false},
		{"bash", "bash", ".sh", "", "input.sh: line 8: left condition malformed\ninput.sh: line 10: syntax error near x", "", "syntax-error", 2, 10, false, false, false},
		{"bash-warning", "bash", ".sh", "", "input.sh: line 8: warning: here-document", "", "pass", 0, 0, false, false, false},
		{"bash-cr", "bash", ".sh", "", "input.sh: line 10: unexpected EOF", "a\rb", "syntax-error", 2, 0, false, false, false},
		{"timeout-over-syntax", "gofmt", ".go", "", "input.go:2:10: syntax", "", "timeout", 2, 0, true, true, false},
		{"crash-over-syntax", "gofmt", ".go", "", "input.go:2:10: syntax", "", "tool-error", 2, 0, true, false, false},
		{"broken-pipe", "gofmt", ".go", "", "input.go:2:10: syntax", "", "tool-error", 2, 0, false, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			read := func(s string) streamResult {
				var r streamResult
				if s != "" {
					for _, line := range strings.Split(s, "\n") {
						r.add([]byte(line), len(line)+1, tt.tool == "tsc")
					}
				}
				return r
			}
			ex := execution{exit: tt.exit, started: true, abnormal: tt.abnormal, timeout: tt.timeout, out: read(tt.stdout), err: read(tt.stderr)}
			ex.err.readFailed = tt.brokenPipe
			r := Result{Tool: tt.tool}
			classify(&r, tt.tool, dir, tt.suffix, []byte(tt.source), ex)
			if r.Status != tt.want || r.Line != tt.line {
				t.Fatalf("got %+v, want %s line %d", r, tt.want, tt.line)
			}
		})
	}
}

func TestTSOverflowClassification(t *testing.T) {
	for _, invalid := range []bool{false, true} {
		var out streamResult
		line := "input.ts(2,1): error TS1111: syntax"
		for i := 0; i < 2000; i++ {
			out.add([]byte(line), len(line)+1, true)
		}
		if invalid {
			out.add([]byte("error TS9999: other"), 20, true)
		}
		if !out.overflow {
			t.Fatal("test did not reach output cap")
		}
		r := Result{Tool: "tsc"}
		classify(&r, "tsc", "", ".ts", nil, execution{started: true, exit: 1, out: out})
		want := "syntax-error"
		if invalid {
			want = "tool-error"
		}
		if r.Status != want {
			t.Fatalf("got %+v, want %s after overflow", r, want)
		}
	}
}

func TestInstalledCheckers(t *testing.T) {
	injector, err := fault.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer injector.Close()
	dirs := make(map[string]string)
	dirs["gofmt"] = filepath.Join(runtime.GOROOT(), "bin")
	for _, name := range []string{"python3", "node", "bash", "tsc"} {
		if path, err := exec.LookPath(name); err == nil {
			dirs[name] = filepath.Dir(path)
		}
	}
	if runtime.GOOS == "windows" {
		if dirs["python3"] == "" {
			if python, err := exec.LookPath("python"); err == nil {
				dirs["python3"] = filepath.Dir(python)
			}
		}
		if git, err := exec.LookPath("git.exe"); err == nil {
			dirs["bash"] = filepath.Join(filepath.Dir(filepath.Dir(git)), "usr", "bin")
		}
	}
	if dir := os.Getenv("MYEDIT_CI_TS5"); dir != "" {
		dirs["tsc"] = dir
	}
	for _, tc := range []struct {
		tool, fixture, expect string
		line                  int
	}{
		{"gofmt", "go_good.go", "pass", 0},
		{"gofmt", "go_bad.go", "syntax-error", 4},
		{"gofmt", "go_bom.go", "pass", 0},
		{"python3", "py_good.py", "pass", 0},
		{"python3", "py_bad.py", "syntax-error", 3},
		{"python3", "py_nul.py", "syntax-error", 0},
		{"python3", "py_deep.py", "syntax-error", 1},
		{"python3", "py_deep2.py", "tool-error", 0},
		{"python3", "json_deep.json", "tool-error", 0},
		{"python3", "json_bigint.json", "pass", 0},
		{"python3", "json_nan.json", "syntax-error", 0},
		{"python3", "json_badutf8.json", "syntax-error", 2},
		{"node", "js_good.js", "pass", 0},
		{"node", "js_bad.js", "syntax-error", 4},
		{"bash", "sh_good.sh", "pass", 0},
		{"bash", "sh_bad.sh", "syntax-error", 4},
		{"tsc", "ts_good.ts", "pass", 0},
		{"tsc", "ts_bad.ts", "syntax-error", 2},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			dir := dirs[tc.tool]
			if dir == "" {
				if os.Getenv("CI") != "" {
					t.Fatalf("required tool %s is unavailable", tc.tool)
				}
				t.Skipf("%s is unavailable on local PATH", tc.tool)
			}
			t.Setenv("PATH", dir)
			root := t.TempDir()
			data, err := os.ReadFile("../../tools/probe/05/samples/" + tc.fixture)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, tc.fixture)
			got := Run(root, path, path, data, injector)
			if got.Status == "skipped" && got.Tool != "" {
				if os.Getenv("CI") != "" {
					t.Fatalf("required tool %s is unavailable in %s", tc.tool, dir)
				}
				t.Skipf("%s is unavailable in selected directory", tc.tool)
			}
			if got.Status != tc.expect || got.Line != tc.line {
				t.Fatalf("%s: got %+v, want %s line %d", tc.tool, got, tc.expect, tc.line)
			}
		})
	}
}
