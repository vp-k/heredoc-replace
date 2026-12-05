package safety

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"myedit/internal/boundary"
	"myedit/internal/codes"
	"myedit/internal/fault"
)

type State struct {
	originalFile                  *os.File
	dir, records, lock, recordDir *os.File
	record                        *recordInfo
	recordKey                     string
	target                        *Target
}

func (t *Target) Lock(injector *fault.Injector) (*State, *Error) {
	path, variable := stateLocation()
	stateDir, err := prepareState(t.Root.Path, path)
	if err != nil {
		return nil, problem(codes.IOError, fmt.Errorf("%s: %w; move with %s", path, err, variable))
	}
	s := &State{dir: stateDir, target: t}
	rel, _, ok := boundary.Relative(t.Root.Path, t.Path)
	if !ok {
		s.Close()
		return nil, problem(codes.IOError, errors.New("physical target outside project root"))
	}
	key := sha256.Sum256([]byte(t.Root.Path + "\x00" + rel))
	s.recordKey = hex.EncodeToString(key[:])

	fail := func(code codes.Code, err error) (*State, *Error) {
		s.Close()
		return nil, problem(code, err)
	}
	locks, err := openStateDir(stateDir, "locks", true)
	if err != nil {
		return fail(codes.IOError, err)
	}
	defer locks.Close()
	s.records, err = openStateDir(stateDir, "records", true)
	if err != nil {
		return fail(codes.IOError, err)
	}
	s.lock, err = openLock(locks, lockFilename(lockLine(t.Path)))
	if err != nil {
		return fail(codes.IOError, err)
	}
	timeout := injector.Limit("s5.begin", "lockwait", 10*time.Second)
	deadline := time.Now().Add(timeout)
	for {
		locked, err := tryLock(s.lock)
		if err != nil {
			return fail(codes.IOError, err)
		}
		if locked {
			return s, nil
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fail(codes.Locked, nil)
		}
		if err := injector.Hit("lock.wait", "before"); err != nil {
			return fail(codes.IOError, err)
		}
		time.Sleep(min(50*time.Millisecond, remaining))
	}
}

func (s *State) Close() {
	for _, f := range []*os.File{s.originalFile, s.recordDir, s.records, s.lock, s.dir} {
		if f != nil {
			f.Close()
		}
	}
}

func (s *State) releaseOriginal() {
	if s.originalFile != nil {
		s.originalFile.Close()
		s.originalFile = nil
	}
}

func (s *State) Unlock() {
	if s.lock != nil {
		s.lock.Close()
		s.lock = nil
	}
}

func lockFilename(line byte) string { return fmt.Sprintf("%02x.lock", line) }

func lockLine(path string) byte { return sha256.Sum256([]byte(asciiLower(path)))[0] }

func asciiLower(s string) string {
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		out.WriteByte(b)
	}
	return out.String()
}

func prepareState(root, location string) (*os.File, error) {
	if !filepath.IsAbs(location) {
		return nil, errors.New("state location is not absolute")
	}
	// The final component is always myedit and is opened without following links.
	deep := filepath.Dir(location)
	var missing []string
	var dir *os.File
	for {
		f, err := openDirectory(deep)
		if err == nil {
			dir = f
			break
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(deep) == deep {
			return nil, err
		}
		missing = append(missing, filepath.Base(deep))
		deep = filepath.Dir(deep)
	}
	defer func() { dir.Close() }()
	real, err := physical(dir)
	if err != nil {
		return nil, err
	}
	candidate := real
	exists := false
	if len(missing) == 0 {
		i, err := inspect(dir, filepath.Base(location))
		switch {
		case err == nil && i.mode.IsDir():
			current, err := openChildDir(dir, filepath.Base(location))
			if err != nil {
				return nil, err
			}
			candidate, err = physical(current)
			current.Close()
			if err != nil {
				return nil, err
			}
			exists = true
		case err != nil && !errors.Is(err, fs.ErrNotExist):
			return nil, err
		}
	}
	if covered, err := boundary.Cover(root, candidate); err != nil {
		return nil, err
	} else if covered != "" {
		return nil, fmt.Errorf("inside project boundary %s", covered)
	}
	if exists {
		if _, _, coversRoot := boundary.Relative(candidate, root); coversRoot {
			return nil, fmt.Errorf("state location contains project root %s", root)
		}
	}
	if git, err := boundary.GitAncestor(candidate); err != nil {
		return nil, err
	} else if git != "" {
		return nil, fmt.Errorf("inside work tree %s", git)
	}

	for i := len(missing) - 1; i >= 0; i-- {
		next, err := createPathDir(dir, missing[i])
		if err != nil {
			return nil, err
		}
		dir.Close()
		dir = next
	}
	return openStateRoot(dir, filepath.Base(location))
}
