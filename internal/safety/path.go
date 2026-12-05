package safety

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"myedit/internal/boundary"
	"myedit/internal/codes"
)

type Error struct {
	Code   codes.Code
	Detail string
}

func problem(code codes.Code, err error) *Error {
	if err == nil {
		return &Error{Code: code}
	}
	return &Error{Code: code, Detail: err.Error()}
}

type Root struct {
	Path, From string
	cwd        string
	file       *os.File
}

type identity struct {
	device, file uint64
}

func (id identity) String() string { return fmt.Sprintf("%x:%x", id.device, id.file) }

type info struct {
	id      identity
	mode    fs.FileMode
	nlink   uint64
	size    int64
	owner   uint32
	group   uint32
	flags   uint32
	modtime int64
}

type Target struct {
	Root          *Root
	Logical, Path string
	parent        *os.File
	observed      *os.File
	tail          []string
	notFile       bool
	initial       info
	existed       bool
	requestID     identity
	hasRequestID  bool
}

func OpenRoot(option, env string) (*Root, *Error) {
	r := &Root{}
	var chosen string
	switch {
	case option != "":
		chosen, r.From = option, "option"
	case env != "":
		chosen, r.From = env, "env"
	default:
		r.From = "cwd"
	}
	cwd, err := os.Getwd()
	if err != nil {
		return r, problem(codes.RootInvalid, err)
	}
	dir, err := openDirectory(cwd)
	if err != nil {
		return r, problem(codes.RootInvalid, err)
	}
	r.cwd, err = physical(dir)
	dir.Close()
	if err != nil {
		return r, problem(codes.RootInvalid, err)
	}
	if chosen == "" {
		if git := findGitRoot(r.cwd); git != "" {
			chosen, r.From = git, "git"
		} else {
			chosen = r.cwd
		}
	}
	if !validRootForm(chosen) {
		return r, problem(codes.RootInvalid, nil)
	}
	r.Path = absolute(r.cwd, chosen)
	f, err := openDirectory(r.Path)
	if err != nil {
		return r, problem(codes.RootInvalid, err)
	}
	path, err := physical(f)
	if err != nil {
		f.Close()
		return r, problem(codes.RootInvalid, err)
	}
	r.Path, r.file = path, f
	return r, nil
}

func (r *Root) Close() { r.file.Close() }

func findGitRoot(path string) string {
	for dir := path; ; dir = filepath.Dir(dir) {
		marker := filepath.Join(dir, ".git")
		info, err := os.Lstat(marker)
		if err == nil {
			switch {
			case info.IsDir() && validGitDir(marker):
				return dir
			case info.Mode().IsRegular():
				if link := gitPointer(marker); link != "" && validGitDir(absolute(dir, link)) {
					return dir
				}
			}
			return ""
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(dir) == dir {
			return ""
		}
	}
}

func gitPointer(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	line, _ := bufio.NewReader(f).ReadString('\n')
	dir, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), "gitdir: ")
	if !ok || !validRootForm(dir) {
		return ""
	}
	return dir
}

func validGitDir(dir string) bool {
	head, err := os.Stat(filepath.Join(dir, "HEAD"))
	if err != nil || !head.Mode().IsRegular() {
		return false
	}
	if objects, err := os.Stat(filepath.Join(dir, "objects")); err == nil && objects.IsDir() {
		return true
	}
	common, err := os.Stat(filepath.Join(dir, "commondir"))
	return err == nil && common.Mode().IsRegular()
}

func absolute(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}

func pathParts(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return isSeparator(r) })
}

func validatePath(path string) bool {
	if !validTargetForm(path) {
		return false
	}
	nameSeen := false
	for _, name := range pathParts(path[len(filepath.VolumeName(path)):]) {
		switch name {
		case ".":
		case "..":
			if nameSeen {
				return false
			}
		default:
			if !allowedName(name) {
				return false
			}
			nameSeen = true
		}
	}
	return true
}

func (r *Root) OpenTarget(raw string) (*Target, *Error) {
	if !validatePath(raw) {
		return nil, problem(codes.PathNotAllowed, nil)
	}
	logical := absolute(r.cwd, raw)
	target, failure := r.walk(logical)
	if failure != nil {
		return nil, failure
	}
	target.Logical = logical
	return target, nil
}

func (t *Target) Close() { t.releaseTargetHandles() }

func (r *Root) suffix(path string) ([]string, *Error) {
	rel, spelled, inside := boundary.Relative(r.Path, path)
	if !inside {
		return nil, problem(codes.PathOutsideRoot, nil)
	}
	if r.Path != spelled {
		d, err := openDirectory(spelled)
		if err != nil {
			return nil, problem(codes.PathOutsideRoot, err)
		}
		defer d.Close()
		a, ae := fileStat(r.file)
		b, be := fileStat(d)
		if ae != nil || be != nil || a.id != b.id {
			return nil, problem(codes.PathOutsideRoot, nil)
		}
	}
	return pathParts(rel), nil
}

func (r *Root) walk(start string) (*Target, *Error) {
	return r.walkNames(start, false)
}

func (r *Root) walkNames(start string, beforeFinal bool) (*Target, *Error) {
	parts, failure := r.suffix(start)
	if failure != nil {
		return nil, failure
	}
	dir := r.file
	defer func() {
		if dir != r.file {
			dir.Close()
		}
	}()
	links, required := 0, 0
	for len(parts) > 0 {
		if beforeFinal && len(parts) == 1 {
			return r.pin(dir, parts, false, info{}, false)
		}
		name := parts[0]
		child, err := inspect(dir, name)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return r.pin(dir, parts, required > 0, info{}, false)
		case err != nil:
			return nil, problem(codes.IOError, err)
		case child.mode&fs.ModeSymlink != 0:
			links++
			if links > 40 {
				return r.pin(dir, parts, true, info{}, false)
			}
			link, failure := r.linkDestination(dir, name)
			if failure != nil {
				return nil, failure
			}
			required = len(link) + max(0, required-1)
			parts = append(link, parts[1:]...)
			if dir != r.file {
				dir.Close()
			}
			dir = r.file
		case len(parts) == 1:
			return r.pin(dir, parts, !child.mode.IsRegular(), child, child.mode.IsRegular())
		case child.mode.IsDir():
			dirNext, err := openChildDir(dir, name)
			if err != nil {
				return nil, problem(codes.IOError, err)
			}
			got, err := fileStat(dirNext)
			if err != nil || got.id != child.id {
				dirNext.Close()
				return nil, problem(codes.IOError, errors.Join(err, errors.New("parent changed during path traversal")))
			}
			if dir != r.file {
				dir.Close()
			}
			dir, parts = dirNext, parts[1:]
			required = max(0, required-1)
		default:
			return r.pin(dir, parts, true, info{}, false)
		}
	}
	return r.pin(dir, nil, true, info{}, false)
}

func (r *Root) linkDestination(dir *os.File, name string) ([]string, *Error) {
	dest, err := readLink(dir, name)
	if errors.Is(err, errVolumeLink) {
		return nil, problem(codes.PathOutsideRoot, err)
	}
	if err != nil {
		return nil, problem(codes.IOError, err)
	}
	if !validatePath(dest) {
		return nil, problem(codes.PathNotAllowed, nil)
	}
	here, err := physical(dir)
	if err != nil {
		return nil, problem(codes.IOError, err)
	}
	if !filepath.IsAbs(dest) {
		base := here
		for _, part := range pathParts(dest) {
			if part == ".." {
				here = filepath.Dir(here)
				if _, _, inside := boundary.Relative(r.Path, here); !inside {
					return nil, problem(codes.PathOutsideRoot, nil)
				}
			} else if part != "." {
				break
			}
		}
		dest = filepath.Join(base, dest)
	}
	return r.suffix(dest)
}

func (r *Root) pin(dir *os.File, parts []string, notFile bool, initial info, existed bool) (*Target, *Error) {
	pinned, err := pinDirectory(dir)
	if err != nil {
		return nil, problem(codes.IOError, err)
	}
	fail := func(err error) (*Target, *Error) {
		pinned.Close()
		return nil, problem(codes.IOError, err)
	}
	currentRoot, err := physical(r.file)
	if err != nil || currentRoot != r.Path {
		return fail(errors.Join(err, errors.New("project root moved")))
	}
	if err := supportedVolume(pinned); err != nil {
		return fail(err)
	}
	parentPath, err := physical(pinned)
	if err != nil {
		return fail(err)
	}
	real := filepath.Join(append([]string{parentPath}, parts...)...)
	var observed *os.File
	if existed {
		observed, err = openObserved(pinned, parts[0])
		if err != nil {
			return fail(err)
		}
		actual, err := fileStat(observed)
		if err != nil || actual.id != initial.id || !actual.mode.IsRegular() {
			observed.Close()
			return fail(errors.Join(err, errors.New("target changed during path traversal")))
		}
		real, err = physical(observed)
		if err != nil {
			observed.Close()
			return fail(err)
		}
	}
	return &Target{Root: r, Path: real, parent: pinned, observed: observed, tail: parts, notFile: notFile, initial: initial, existed: existed}, nil
}
