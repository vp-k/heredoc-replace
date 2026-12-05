package safety

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (s *State) Collect() {
	stamp, err := inspect(s.dir, "gc.stamp")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err == nil && (!stamp.mode.IsRegular() || stamp.nlink != 1 || time.Since(time.Unix(0, stamp.modtime)) < 24*time.Hour) {
		return
	}
	locks, err := openStateDir(s.dir, "locks", false)
	if err != nil {
		return
	}
	defer locks.Close()
	dirs, err := s.records.ReadDir(-1)
	if err != nil {
		return
	}
	for _, entry := range dirs {
		key := entry.Name()
		if lowerHex(key, 64) {
			collectDirectory(s.records, locks, key)
		}
	}
	f, name, err := createTemp(s.dir, true)
	if err != nil {
		return
	}
	defer f.Close()
	if err := syncFile(f); err != nil {
		removeIfID(s.dir, name, "", false)
		return
	}
	if err := renameObject(f, s.dir, s.dir, name, "gc.stamp", true); err != nil {
		removeIfID(s.dir, name, "", false)
		return
	}
	syncDirectory(s.dir)
}

type recordFiles struct {
	journals  map[string]*recordInfo
	snapshots []string
}

func scanRecordFiles(records *os.File, key string) (*os.File, recordFiles, error) {
	dir, err := openStateDir(records, key, false)
	if err != nil {
		return nil, recordFiles{}, err
	}
	failed := func(err error) (*os.File, recordFiles, error) {
		dir.Close()
		return nil, recordFiles{}, err
	}
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return failed(err)
	}
	files := recordFiles{journals: make(map[string]*recordInfo)}
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case snapshotName(name):
			files.snapshots = append(files.snapshots, name)
		case name == "record.json" || name == "pending.json" || name == "undo.json" || staleName(name):
			record, err := loadRecord(dir, name)
			if err != nil || record == nil || !record.valid(key, name) {
				return failed(fs.ErrInvalid)
			}
			files.journals[name] = record
		}
	}
	return dir, files, nil
}

func snapshotName(name string) bool { return journalName(name, "snap-", ".bin") }
func staleName(name string) bool    { return journalName(name, "stale-", ".json") }

func journalName(name, prefix, suffix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	if !ok {
		return false
	}
	id, ok := strings.CutSuffix(rest, suffix)
	return ok && lowerHex(id, 32)
}

func collectDirectory(records, locks *os.File, key string) {
	dir, files, err := scanRecordFiles(records, key)
	if err != nil {
		return
	}
	dir.Close()
	if len(files.journals) == 0 && len(files.snapshots) == 0 {
		return
	}

	lines := make([]byte, 0, 256)
	if len(files.journals) == 0 {
		for i := range 256 {
			lines = append(lines, byte(i))
		}
	} else {
		for _, rec := range files.journals {
			root, path, ok := rec.pathsForKey(key)
			if !ok {
				return
			}
			lines = append(lines, lockLine(filepath.Join(root, path)))
			break
		}
	}

	held := make([]*os.File, 0, len(lines))
	defer func() {
		for _, f := range held {
			f.Close()
		}
	}()
	for _, line := range lines {
		f, err := openLock(locks, lockFilename(line))
		if err != nil {
			return
		}
		held = append(held, f)
		if ok, err := tryLock(f); err != nil || !ok {
			return
		}
	}

	dir, files, err = scanRecordFiles(records, key)
	if err != nil {
		return
	}
	defer dir.Close()
	kept := make(map[string]bool)
	for name, rec := range files.journals {
		if (name == "record.json" || staleName(name)) && rec.expired() {
			if err := removeStateFile(dir, name); err == nil {
				continue
			}
		}
		kept[rec.Snapshot] = true
	}
	for _, name := range files.snapshots {
		if !kept[name] {
			removeStateFile(dir, name)
		}
	}
}

func (r *recordInfo) pathsForKey(key string) (string, string, bool) {
	for _, root := range recordNames(r.Root) {
		for _, path := range recordNames(r.Path) {
			sum := sha256.Sum256([]byte(root + "\x00" + path))
			if hex.EncodeToString(sum[:]) == key {
				return root, path, true
			}
		}
	}
	return "", "", false
}

func (s *State) dropSnapshot(name, completing string) error {
	if name == "" {
		return nil
	}
	dir, files, err := scanRecordFiles(s.records, s.recordKey)
	if err != nil {
		return err
	}
	defer dir.Close()
	for journal, rec := range files.journals {
		if journal != completing && rec.Snapshot == name {
			return nil
		}
	}
	return removeStateFile(dir, name)
}
