package boundary

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Relative compares absolute paths component by component and returns the
// remaining components and the spelling of root in the candidate path.
func Relative(root, candidate string) (suffix, candidatePrefix string, inside bool) {
	root = filepath.Clean(root)
	candidate = filepath.Clean(candidate)
	rootVol, candVol := filepath.VolumeName(root), filepath.VolumeName(candidate)
	if !EqualName(rootVol, candVol) {
		return "", "", false
	}
	base := components(root[len(rootVol):])
	parts := components(candidate[len(candVol):])
	if len(parts) < len(base) {
		return "", "", false
	}
	for i, want := range base {
		if !EqualName(want, parts[i]) {
			return "", "", false
		}
	}
	sep := string(filepath.Separator)
	return strings.Join(parts[len(base):], sep), candVol + sep + strings.Join(parts[:len(base)], sep), true
}

func components(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == filepath.Separator })
}

// Cover returns the nearest root or enclosing Git work tree that covers the
// candidate. Both inputs are physical absolute paths.
func Cover(root, candidate string) (string, error) {
	if _, _, ok := Relative(root, candidate); ok {
		return root, nil
	}
	for dir := filepath.Dir(root); dir != root; dir = filepath.Dir(dir) {
		if _, _, ok := Relative(dir, candidate); ok {
			has, err := hasMarker(dir)
			if err != nil {
				return "", err
			}
			if has {
				return dir, nil
			}
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	return "", nil
}

func GitAncestor(path string) (string, error) {
	for dir := path; ; dir = filepath.Dir(dir) {
		has, err := hasMarker(dir)
		if err != nil || has {
			return dir, err
		}
		if filepath.Dir(dir) == dir {
			return "", nil
		}
	}
}

func hasMarker(path string) (bool, error) {
	_, err := os.Lstat(filepath.Join(path, ".git"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
