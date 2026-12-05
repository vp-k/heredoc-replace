package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"myedit/internal/diagnostic"
)

var (
	executables string
	release     string
	injected    string
)

func TestMain(m *testing.M) {
	if os.Getenv(capturePath) != "" {
		os.Exit(captureAndRun())
	}
	if len(os.Args) == 3 && os.Args[1] == "-l" && os.Args[2] == "input.go" {
		testGofmtMain()
		os.Exit(7)
	}
	if os.Getenv("CI") == "" {
		if err := checkCPU(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	if err := buildBinaries(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	exit := m.Run()
	if err := os.RemoveAll(executables); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(exit)
}

func buildBinaries() error {
	var err error
	executables, err = os.MkdirTemp("", "myedit-e2e-")
	if err != nil {
		return err
	}
	for _, tc := range []struct {
		name, tag string
		dest      *string
	}{{"myedit", "", &release}, {"myedit-fault", "myedit_fault", &injected}} {
		*tc.dest = filepath.Join(executables, tc.name)
		if runtime.GOOS == "windows" {
			*tc.dest += ".exe"
		}
		args := []string{"build", "-p", "1", "-o", *tc.dest}
		if tc.tag != "" {
			args = append(args, "-tags", tc.tag)
		}
		cmd := exec.Command("go", append(args, "./cmd/myedit")...)
		cmd.Dir = ".."
		if output, err := cmd.CombinedOutput(); err != nil {
			os.RemoveAll(executables)
			return fmt.Errorf("go build: %w\n%s", err, output)
		}
	}
	return nil
}

type fixture struct {
	root, state, input, emptyPATH, envRoot, temp string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	f := fixture{root: t.TempDir(), state: t.TempDir(), input: filepath.Join(t.TempDir(), "request.txt"), emptyPATH: t.TempDir()}
	for _, name := range []string{f.root, f.state, filepath.Dir(f.input), f.emptyPATH} {
		for dir := name; ; dir = filepath.Dir(dir) {
			if _, err := os.Lstat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
				t.Fatalf("unexpected Git marker at %s: %v", dir, err)
			}
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	return f
}

const validWrite = "@@@ WRITE abcd\nhello\n@@@ DONE abcd\n@@@ END abcd ✓\n"
const validReplace = "@@@ OLD abcd\nhello\n@@@ NEW abcd\nthere\n@@@ DONE abcd\n@@@ END abcd ✓\n"

type response struct {
	Status     string
	Command    *string
	Path       *string
	Written    string
	Change     string
	Removed    *int
	Added      *int
	ReqLine    int    `json:"req_line"`
	Block      int    `json:"block"`
	CheckTool  string `json:"check_tool"`
	CheckLine  int    `json:"check_line"`
	CheckMsg   string `json:"check_msg"`
	Check      string
	Code       string
	Arg        *string
	Root       string
	RootFrom   string `json:"root_from"`
	Cleanup    string
	Detail     string
	ExitCode   *int                   `json:"exit_code"`
	NextAction string                 `json:"next_action"`
	Candidates []diagnostic.Candidate `json:"candidates"`
}

func (f fixture) execute(t *testing.T, exe string, input *os.File, stdin string, args ...string) (response, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := f.command(ctx, exe, input, stdin, args)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	exit := 0
	if fail, ok := err.(*exec.ExitError); ok {
		exit = fail.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	if stderr.Len() != 0 || !bytes.HasSuffix(output, []byte{'\n'}) || bytes.Count(output, []byte{'\n'}) != 1 {
		t.Fatalf("exit %d, stdout %q, stderr %q", exit, output, &stderr)
	}
	for _, b := range bytes.TrimSuffix(output, []byte{'\n'}) {
		if b < 0x20 || b > 0x7e {
			t.Fatalf("non-ASCII stdout %q", output)
		}
	}
	var r response
	if err := json.Unmarshal(output, &r); err != nil {
		t.Fatalf("parse %q: %v", output, err)
	}
	return r, exit
}

func (f fixture) command(ctx context.Context, exe string, input *os.File, stdin string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, exe, append(args, "--json")...)
	cmd.Dir = f.root
	env := make([]string, 0, len(os.Environ()))
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "TEMP", "TMP", "TMPDIR":
			if f.temp == "" {
				env = append(env, entry)
			}
		case "MYEDIT_ROOT", "PATH", "LOCALAPPDATA", "XDG_STATE_HOME", "HOME":
		default:
			env = append(env, entry)
		}
	}
	cmd.Env = append(env, "PATH="+f.emptyPATH, "LOCALAPPDATA="+f.state, "XDG_STATE_HOME="+f.state, "HOME="+f.state, "MYEDIT_ROOT="+f.envRoot)
	if f.temp != "" {
		cmd.Env = append(cmd.Env, "TEMP="+f.temp, "TMP="+f.temp, "TMPDIR="+f.temp)
	}
	if input == nil {
		cmd.Stdin = strings.NewReader(stdin)
	} else {
		cmd.Stdin = input
	}
	return cmd
}

func (f fixture) faultCopy(t *testing.T, plan string) string {
	t.Helper()
	dir := t.TempDir()
	exe := filepath.Join(dir, filepath.Base(release))
	data, err := os.ReadFile(injected)
	if err != nil {
		t.Fatal(err)
	}
	put(t, exe, string(data), 0700)
	put(t, filepath.Join(dir, "myedit-fault.json"), plan, 0600)
	return exe
}

func put(t *testing.T, path, data string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), mode); err != nil {
		t.Fatal(err)
	}
}

func requireCode(t *testing.T, r response, exit int, want string, wantExit int) {
	t.Helper()
	if r.Status != "fail" || r.Code != want || exit != wantExit || r.Written != "no" || r.Check != "skipped" {
		t.Fatalf("got %+v / %d, want fail, %s / %d", r, exit, want, wantExit)
	}
}

func TestPreflight(t *testing.T) {
	for _, tc := range []struct {
		name, command, target, data, input, code string
		setup                                    func(*testing.T, fixture)
		stage, exit                              int
	}{
		{"missing-root", "write", "a.txt", "", "", "root-invalid", nil, 2, 21},
		{"outside-before-request", "write", "../outside.txt", "noise", "", "path-outside-root", nil, 3, 21},
		{"parent-traversal", "write", "child/../a.txt", validWrite, "", "path-not-allowed", nil, 3, 21},
		{"syntax-before-missing", "replace", "missing.txt", "noise", "", "request-syntax", nil, 4, 21},
		{"missing-input", "replace", "missing.txt", "", "missing.req", "input-read-failed", nil, 4, 21},
		{"same-input", "replace", "a.txt", "", "a.txt", "input-is-target", makeTarget, 4, 21},
		{"state-inside-root", "write", "a.txt", validWrite, "", "io-error", nil, 5, 22},
		{"missing", "replace", "missing.txt", validReplace, "", "target-not-found", nil, 6, 21},
		{"exists", "write", "a.txt", validWrite, "", "target-exists", makeTarget, 6, 21},
		{"directory", "replace", ".", validReplace, "", "target-not-file", nil, 6, 21},
		{"hardlink", "replace", "a.txt", validReplace, "", "target-hardlink", makeHardLink, 6, 21},
		{"encoding", "replace", "a.txt", validReplace, "", "target-encoding", func(t *testing.T, f fixture) {
			put(t, filepath.Join(f.root, "a.txt"), "hello\x00", 0600)
		}, 6, 21},
		{"max-size", "replace", "a.txt", validReplace, "", "target-too-large", func(t *testing.T, f fixture) {
			makeTarget(t, f)
			if err := os.Truncate(filepath.Join(f.root, "a.txt"), (32<<20)+1); err != nil {
				t.Fatal(err)
			}
		}, 6, 21},
		{"undo-no-record", "undo", "missing.txt", "", "", "undo-no-record", nil, 6, 21},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if tc.setup != nil {
				tc.setup(t, f)
			}
			root := f.root
			if tc.name == "missing-root" {
				root = filepath.Join(root, "missing")
			}
			if tc.name == "state-inside-root" {
				f.state = f.root
			}
			args := []string{tc.command, tc.target, "--root", root}
			if tc.input != "" {
				args = append(args, "--input", tc.input)
			}
			exe := f.faultCopy(t, "[]")
			r, exit := f.execute(t, exe, nil, tc.data, args...)
			requireCode(t, r, exit, tc.code, tc.exit)
			if tc.name == "outside-before-request" && (r.Root != f.root || r.RootFrom != "option") {
				t.Fatalf("root fields: %+v", r)
			}
			files, err := filepath.Glob(filepath.Join(filepath.Dir(exe), "myedit-trace-*.txt"))
			if err != nil || len(files) != 1 {
				t.Fatalf("trace files %v / %v", files, err)
			}
			data, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			failure := fmt.Sprintf(" failure %d %s\n", tc.stage, tc.code)
			_, later, ok := strings.Cut(string(data), failure)
			if !ok || strings.Contains(later, ".begin") {
				t.Fatalf("expected failure at stage %d and no later stages:\n%s", tc.stage, data)
			}
			if tc.code == "input-is-target" && strings.Contains(string(data), "req.read") {
				t.Fatal("request read before file ID check")
			}
		})
	}
}

func makeTarget(t *testing.T, f fixture) {
	put(t, filepath.Join(f.root, "a.txt"), "hello\n", 0600)
}

func makeHardLink(t *testing.T, f fixture) {
	makeTarget(t, f)
	if err := os.Link(filepath.Join(f.root, "a.txt"), filepath.Join(f.root, "alias.txt")); err != nil {
		t.Fatal(err)
	}
}
