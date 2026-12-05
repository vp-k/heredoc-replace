package check

import (
	_ "embed"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"myedit/internal/boundary"
	"myedit/internal/fault"
)

//go:embed check.py
var pythonScript []byte

type Result struct {
	Status        string
	Tool          string
	Line          int
	Message       string
	CleanupFailed bool
	Panic         any
}

func Run(root, logical, actual string, data []byte, injector *fault.Injector) (res Result) {
	res.Status = "skipped"
	var dir string
	defer func() {
		res.Panic = recover()
		if dir != "" {
			res.CleanupFailed = !cleanup(dir, injector, &res)
		}
	}()
	names, suffix := toolsFor(logical)
	if len(names) == 0 {
		return res
	}
	res.Tool = names[0]
	if err := injector.Hit("check.begin", "before"); err != nil {
		res.Status = "tool-error"
		return res
	}
	paths := filteredPATH(root)
	path, name := findTool(paths, names, root)
	if path == "" {
		return res
	}
	res.Tool = name
	if _, _, within := boundary.Relative(root, actual); !within {
		res.Status = "tool-error"
		return res
	}

	var err error
	dir, err = isolatedDir(root)
	if err != nil || prepareInput(dir, suffix, name, data) != nil {
		res.Status = "tool-error"
		return res
	}

	cmd, err := checkerCommand(path, arguments(name, suffix), dir)
	if err != nil {
		res.Status = "tool-error"
		return res
	}
	cmd.Env = childEnvironment(paths, dir)
	timeout := injector.Limit("check.begin", "checklimit", 10*time.Second)
	reading := execute(cmd, name == "tsc", timeout, injector)
	if reading.out.panicValue != nil {
		panic(reading.out.panicValue)
	}
	if reading.err.panicValue != nil {
		panic(reading.err.panicValue)
	}
	classify(&res, name, dir, suffix, data, reading)
	return res
}

func cleanup(dir string, injector *fault.Injector, res *Result) (ok bool) {
	defer func() {
		if value := recover(); value != nil {
			if res.Panic == nil {
				res.Panic = value
			}
			os.RemoveAll(dir)
		}
	}()
	if injector.Hit("quarantine.remove", "before") != nil {
		return false
	}
	if os.RemoveAll(dir) != nil {
		return false
	}
	return injector.Hit("quarantine.remove", "after") == nil
}

func isolatedDir(root string) (string, error) {
	parent, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return "", err
	}
	base, err := filepath.Abs(parent)
	if err != nil {
		return "", err
	}
	if covered, err := boundary.Cover(root, base); err != nil {
		return "", err
	} else if covered != "" {
		return "", errors.New("temporary directory is inside project boundary")
	}
	return createIsolation(base)
}

func prepareInput(dir, suffix, name string, content []byte) error {
	if err := os.WriteFile(filepath.Join(dir, "input"+suffix), content, 0600); err != nil {
		return err
	}
	switch name {
	case "python3", "python":
		return os.WriteFile(filepath.Join(dir, "check.py"), pythonScript, 0600)
	case "node":
		return os.WriteFile(filepath.Join(dir, "package.json"), []byte("{}"), 0600)
	default:
		return nil
	}
}

func toolsFor(logical string) ([]string, string) {
	base := asciiLower(filepath.Base(logical))
	suffix := filepath.Ext(base)

	switch suffix {
	case ".go":
		return []string{"gofmt"}, suffix
	case ".py":
		return []string{"python3", "python"}, suffix
	case ".json":
		if slices.Contains([]string{"tsconfig.json", "jsconfig.json", "devcontainer.json", ".devcontainer.json"}, base) {
			return nil, ""
		}
		for _, prefix := range []string{"tsconfig.", "jsconfig."} {
			if strings.HasPrefix(base, prefix) && len(base) > len(prefix)+len(".json") {
				return nil, ""
			}
		}
		for dir := filepath.Dir(logical); ; dir = filepath.Dir(dir) {
			if asciiLower(filepath.Base(dir)) == ".vscode" {
				return nil, ""
			}
			if dir == filepath.Dir(dir) {
				break
			}
		}
		return []string{"python3", "python"}, suffix
	case ".js", ".mjs", ".cjs":
		return []string{"node"}, suffix
	case ".ts", ".mts", ".cts", ".tsx":
		if suffix != ".tsx" && strings.HasSuffix(base, ".d"+suffix) {
			suffix = ".d" + suffix
		}
		return []string{"tsc"}, suffix
	case ".sh", ".bash":
		return []string{"bash"}, suffix
	default:
		return nil, ""
	}
}

func arguments(name, suffix string) []string {
	in := "input" + suffix
	switch name {
	case "gofmt":
		return []string{"-l", in}
	case "python", "python3":
		return []string{"-I", "-S", "-B", "check.py", suffix[1:], in}
	case "node":
		return []string{"--check", in}
	case "tsc":
		return []string{"--noEmit", "--noCheck", "--pretty", "false", "--noResolve", "--skipLibCheck", "--typeRoots", "./no-types", in}
	case "bash":
		return []string{"-n", in}
	default:
		panic("unsupported checker")
	}
}

func filteredPATH(root string) []string {
	var kept []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		real, err := filepath.EvalSymlinks(dir)
		if err != nil {
			continue
		}
		if cover, err := boundary.Cover(root, real); err == nil && cover == "" {
			kept = append(kept, dir)
		}
	}
	return kept
}

func findTool(dirs, names []string, root string) (string, string) {
	for _, name := range names {
		for _, dir := range dirs {
			for _, ext := range extensions() {
				p := filepath.Join(dir, name+ext)
				if real, ok := checkerPath(p, name); ok {
					if cover, err := boundary.Cover(root, real); err == nil && cover == "" {
						return p, name
					}
				}
			}
		}
	}
	return "", ""
}

func childEnvironment(paths []string, dir string) []string {
	env := []string{
		"PATH=" + strings.Join(paths, string(os.PathListSeparator)),
		"TEMP=" + dir, "TMP=" + dir, "TMPDIR=" + dir, "LC_ALL=C", "NODE_DISABLE_COMPILE_CACHE=1",
	}
	for _, key := range platformEnvironment() {
		if value, ok := os.LookupEnv(key); ok {
			env = append(env, key+"="+value)
		}
	}
	return env
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

func directCommand(path string, args []string, dir string) *exec.Cmd {
	cmd := exec.Command(path, args...)
	cmd.Dir = dir
	return cmd
}
