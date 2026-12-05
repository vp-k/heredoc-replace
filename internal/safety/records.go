package safety

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"myedit/internal/boundary"
	"myedit/internal/codes"
	"myedit/internal/fault"
)

type recordEntry struct {
	Exists *bool  `json:"exists,omitempty"`
	ID     string `json:"id,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
	NLink  uint64 `json:"nlink,omitempty"`
	Attr   string `json:"attr,omitempty"`
}

type recordPath struct {
	Path string `json:"path"`
	ID   string `json:"id,omitempty"`
}

type recordInfo struct {
	Version     int          `json:"version"`
	OpID        string       `json:"op_id"`
	Phase       string       `json:"phase"`
	Root        string       `json:"root"`
	Path        string       `json:"path"`
	Command     string       `json:"command"`
	Time        time.Time    `json:"time"`
	Pre         recordEntry  `json:"pre"`
	Post        recordEntry  `json:"post"`
	Snapshot    string       `json:"snapshot"`
	Temp        recordPath   `json:"temp"`
	CreatedDirs []recordPath `json:"created_dirs"`
}

func (s *State) LoadRecords(injector *fault.Injector) *Error {
	recordPath := func(err error) *Error {
		dir, pathErr := physical(s.records)
		return problem(codes.IOError, fmt.Errorf("%s: %w", filepath.Join(dir, s.recordKey), errors.Join(err, pathErr)))
	}
	if err := injector.Hit("recover.io", "before"); err != nil {
		return recordPath(err)
	}
	dir, err := openStateDir(s.records, s.recordKey, false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return recordPath(err)
	}
	s.recordDir = dir

	var pending, undo *recordInfo
	for _, name := range []string{"pending.json", "undo.json", "record.json"} {
		rec, err := loadRecord(dir, name)
		if err != nil {
			return recordPath(err)
		}
		if rec == nil {
			continue
		}
		if !rec.valid(s.recordKey, name) {
			return recordPath(fmt.Errorf("invalid %s", name))
		}
		switch name {
		case "record.json":
			s.record = rec
		case "pending.json":
			pending = rec
		case "undo.json":
			undo = rec
		}
	}
	if pending != nil {
		if err := s.recoverPending(pending); err != nil {
			return recordPath(err)
		}
	}
	if undo != nil {
		if err := s.recoverUndo(undo, injector); err != nil {
			return recordPath(err)
		}
	}
	return nil
}

func loadRecord(dir *os.File, name string) (*recordInfo, error) {
	f, err := openStateFile(dir, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	var record recordInfo
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, err
	}
	return &record, nil
}

func (r *recordInfo) expired() bool {
	return time.Since(r.Time) >= 30*24*time.Hour
}

func recordNames(encoded string) []string {
	names := []string{encoded}
	if data, ok := strings.CutPrefix(encoded, "b64:"); ok {
		if raw, err := base64.StdEncoding.DecodeString(data); err == nil && !utf8.Valid(raw) {
			names = append(names, string(raw))
		}
	}
	return names
}

func lowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil && s == strings.ToLower(s)
}

func validID(s string) bool {
	dev, file, ok := strings.Cut(s, ":")
	valid := func(part string) bool {
		if len(part) < 1 || len(part) > 16 || len(part) > 1 && part[0] == '0' {
			return false
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'f' || c >= '0' && c <= '9') {
				return false
			}
		}
		return true
	}
	return ok && valid(dev) && valid(file)
}

func (r *recordInfo) valid(key, name string) bool {
	if r.Version != 1 || !lowerHex(r.OpID, 32) || r.Time.IsZero() {
		return false
	}
	if r.Snapshot != "" && (len(r.Snapshot) != len("snap-")+32+len(".bin") ||
		!strings.HasPrefix(r.Snapshot, "snap-") || !strings.HasSuffix(r.Snapshot, ".bin") ||
		!lowerHex(r.Snapshot[5:37], 32)) {
		return false
	}
	if r.Temp.Path != "" && (len(r.Temp.Path) != len(".myedit-")+16+len(".tmp") ||
		!strings.HasPrefix(r.Temp.Path, ".myedit-") || !strings.HasSuffix(r.Temp.Path, ".tmp") ||
		!lowerHex(r.Temp.Path[8:24], 16) || !validID(r.Temp.ID)) {
		return false
	}
	switch name {
	case "pending.json":
		if r.Phase != "snapshot" && r.Phase != "prepared" {
			return false
		}
	case "undo.json":
		if r.Phase != "started" && r.Phase != "prepared" {
			return false
		}
	case "record.json":
		if r.Phase != "prepared" || !validID(r.Post.ID) || !lowerHex(r.Post.SHA256, 64) {
			return false
		}
	}

	root, path, ok := r.pathsForKey(key)
	return ok && validRecordPaths(root, path, r.CreatedDirs)
}

func validRecordPaths(root, path string, dirs []recordPath) bool {
	if !filepath.IsAbs(root) || filepath.IsAbs(path) || !validatePath(path) {
		return false
	}
	full := filepath.Join(root, path)
	for _, entry := range dirs {
		valid := false
		for _, path := range recordNames(entry.Path) {
			if !filepath.IsAbs(path) && validatePath(path) {
				up := filepath.Join(root, path)
				suffix, _, covered := boundary.Relative(up, full)
				valid = covered && suffix != "" && up != root
			}
			if valid {
				break
			}
		}
		if !valid || !validID(entry.ID) {
			return false
		}
	}
	return true
}

func (s *State) readSnapshot(record *recordInfo) (Snapshot, error) {
	f, err := openStateFile(s.recordDir, record.Snapshot)
	if err != nil {
		return Snapshot{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, targetLimit+1))
	if err != nil {
		return Snapshot{}, err
	}
	hash := sha256.Sum256(data)
	if len(data) > targetLimit || hex.EncodeToString(hash[:]) != record.Pre.SHA256 {
		return Snapshot{}, errors.New("snapshot SHA-256 does not match record")
	}
	return Snapshot{Data: data, hash: hash, Exists: true}, nil
}
