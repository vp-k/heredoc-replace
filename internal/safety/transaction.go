package safety

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"myedit/internal/boundary"
	"myedit/internal/codes"
	"myedit/internal/fault"
)

type applyPhase uint8

const (
	notAttempted applyPhase = iota
	resultUnknown
	originalConfirmed
	resultConfirmed
)

type Transaction struct {
	state    *State
	fault    *fault.Injector
	command  string
	before   Snapshot
	after    Snapshot
	rec      recordInfo
	filename string
	dir      *os.File
	temp     *os.File
	newDirs  []recordPath
	pending  bool
	phase    applyPhase
}

func (s *State) Transaction(cmd string, before, restore Snapshot, newData []byte, injector *fault.Injector) *Transaction {
	tx := &Transaction{state: s, fault: injector, command: cmd, before: before}
	if cmd == "undo" {
		tx.after = restore
		tx.filename = "undo.json"
	} else {
		tx.after = Snapshot{Exists: true, Data: newData, hash: sha256.Sum256(newData)}
		tx.filename = "pending.json"
	}
	return tx
}

func journalEntry(value Snapshot) recordEntry {
	present := value.Exists
	if !present {
		return recordEntry{Exists: &present}
	}
	return recordEntry{Exists: &present, ID: value.stat.id.String(), SHA256: hex.EncodeToString(value.hash[:]), Attr: value.attributes.stored, NLink: value.stat.nlink}
}

func (tx *Transaction) Prepare() *Error {
	code := codes.SnapshotFailed
	if tx.command == "undo" {
		code = codes.IOError
	}
	failed := func(err error) *Error { return problem(code, err) }
	if err := tx.fault.Hit("s8.begin", "before"); err != nil {
		return failed(err)
	}
	s := tx.state
	if err := s.ensureRecordDir(); err != nil {
		return failed(err)
	}
	id, err := randomHex(16)
	if err != nil {
		return failed(err)
	}
	if tx.command == "undo" {
		tx.rec = *s.record
		tx.rec.Temp = recordPath{}
		tx.rec.Phase = "started"
	} else {
		root := s.target.Root.Path
		rel, _, _ := boundary.Relative(root, s.target.Path)
		tx.rec = recordInfo{Version: 1, Root: encodePath(root), Path: encodePath(rel), Phase: "snapshot", Pre: journalEntry(tx.before)}
		if tx.before.Exists {
			name := "snap-" + id + ".bin"
			f, err := createPrivateFile(s.recordDir, name, true)
			if err != nil {
				return failed(err)
			}
			tx.rec.Snapshot = name
			_, err = f.Write(tx.before.Data)
			if err == nil {
				err = syncFile(f)
			}
			err = errors.Join(err, f.Close())
			if err != nil {
				return failed(err)
			}
		}
	}
	tx.rec.Command, tx.rec.OpID, tx.rec.Time = tx.command, id, time.Now().UTC()
	tx.pending = true
	if err := storeRecord(s.recordDir, tx.filename, &tx.rec, true); err != nil {
		return failed(err)
	}
	if tx.command == "undo" {
		if err := tx.fault.Hit("undo.started", "after"); err != nil {
			return failed(err)
		}
	}
	return nil
}

func (tx *Transaction) prepareEdit() *Error {
	t := tx.state.target
	tx.dir = t.parent
	for _, name := range t.tail[:len(t.tail)-1] {
		next, created, err := createDirectory(tx.dir, name)
		if err != nil {
			if child, inspectErr := inspect(tx.dir, name); inspectErr == nil && !child.mode.IsDir() {
				return problem(codes.Conflict, err)
			}
			return problem(codes.IOError, err)
		}
		got, err := fileStat(next)
		if err != nil || !got.mode.IsDir() {
			next.Close()
			return problem(codes.Conflict, err)
		}
		if created {
			path, err := physical(next)
			if err != nil {
				next.Close()
				return problem(codes.IOError, err)
			}
			rel, _, inside := boundary.Relative(t.Root.Path, path)
			if !inside {
				next.Close()
				return problem(codes.Conflict, nil)
			}
			tx.newDirs = append(tx.newDirs, recordPath{Path: encodePath(rel), ID: got.id.String()})
			if err := tx.dirsync(tx.dir, "dirsync.prep"); err != nil {
				next.Close()
				return problem(codes.IOError, err)
			}
		}
		if tx.dir != t.parent {
			tx.dir.Close()
		}
		tx.dir = next
	}
	if err := tx.fault.Hit("s9.1", "after"); err != nil {
		return problem(codes.IOError, err)
	}
	if tx.after.Exists {
		if failure := tx.writeTemp(); failure != nil {
			return failure
		}
	}
	tx.rec.Phase = "prepared"
	if tx.command != "undo" {
		tx.rec.Post = journalEntry(tx.after)
		tx.rec.Post.Exists = nil
		tx.rec.CreatedDirs = slices.Clone(tx.newDirs)
		slices.Reverse(tx.rec.CreatedDirs)
	}
	if err := storeRecord(tx.state.recordDir, tx.filename, &tx.rec, false); err != nil {
		return problem(codes.IOError, err)
	}
	if err := tx.dirsync(tx.state.recordDir, "dirsync.prep"); err != nil {
		return problem(codes.IOError, err)
	}
	if err := tx.fault.Hit("s9.5", "after"); err != nil {
		return problem(codes.IOError, err)
	}
	if tx.command == "undo" {
		if err := tx.fault.Hit("undo.prepared", "after"); err != nil {
			return problem(codes.IOError, err)
		}
	}
	return nil
}

func (tx *Transaction) writeTemp() *Error {
	f, name, err := createTemp(tx.dir, false)
	if err != nil {
		return problem(codes.IOError, err)
	}
	tx.temp = f
	got, err := fileStat(f)
	if err != nil {
		return problem(codes.IOError, err)
	}
	tx.rec.Temp = recordPath{Path: name, ID: got.id.String()}
	tx.after.stat = got
	if err := tx.fault.Hit("s9.2", "after"); err != nil {
		return problem(codes.IOError, err)
	}
	if _, err := f.Write(tx.after.Data); err != nil {
		return problem(codes.IOError, err)
	}
	if err := tx.fault.Hit("s9.3", "after"); err != nil {
		return problem(codes.IOError, err)
	}
	if err := copyAttributes(f, tx.before); err != nil {
		return tx.attributeFailure(err)
	}
	state, err := fileStat(f)
	if err != nil {
		return problem(codes.IOError, err)
	}
	attributes, err := fingerprint(f, state)
	if err != nil {
		return problem(codes.AttrUnpreservable, err)
	}
	tx.after.stat, tx.after.attributes = state, attributes
	if tx.before.Exists && attributes.preserved != tx.before.attributes.preserved {
		return tx.attributeFailure(errors.New("temporary file attributes differ"))
	}
	if err := syncFile(f); err != nil {
		return problem(codes.IOError, err)
	}
	return problemIf(codes.IOError, tx.fault.Hit("s9.4", "after"))
}

func (tx *Transaction) attributeFailure(err error) *Error {
	if tx.before.Exists {
		state, statErr := fileStat(tx.before.file)
		if statErr == nil {
			attrs, sourceErr := fingerprint(tx.before.file, state)
			if sourceErr == nil && attrs != tx.before.attributes {
				return problem(codes.Conflict, nil)
			}
		}
	}
	return problem(codes.AttrUnpreservable, err)
}

func problemIf(code codes.Code, err error) *Error {
	if err == nil {
		return nil
	}
	return problem(code, err)
}

func (tx *Transaction) dirsync(dir *os.File, point string) error {
	if !syncDirectories {
		return nil
	}
	if err := tx.fault.Hit(point, "before"); err != nil {
		return err
	}
	if err := syncDirectory(dir); err != nil {
		return err
	}
	return tx.fault.Hit(point, "after")
}

func (tx *Transaction) Apply() *Error {
	if err := tx.fault.Hit("s9.begin", "before"); err != nil {
		return problem(codes.IOError, err)
	}
	if failure := tx.prepareEdit(); failure != nil {
		return failure
	}
	tx.state.releaseOriginal()
	for attempt := 0; ; attempt++ {
		name, deleteHandle, failure := tx.confirm()
		if failure != nil {
			return failure
		}
		err := func() error {
			if deleteHandle != nil {
				defer deleteHandle.Close()
			}
			injected := tx.fault.Hit("s9.call", "before")
			tx.phase = resultUnknown
			if injected != nil {
				return injected
			}
			var err error
			if tx.after.Exists {
				err = renameObject(tx.temp, tx.dir, tx.dir, tx.rec.Temp.Path, name, tx.before.Exists)
				if err == nil {
					tx.temp.Close()
					tx.temp = nil
				}
			} else {
				err = deleteTarget(deleteHandle, tx.dir, name, tx.fault)
			}
			if err != nil {
				return err
			}
			return tx.fault.Hit("s9.call", "after")
		}()
		if err == nil {
			tx.phase = resultConfirmed
			break
		}
		failure, retry := tx.judge(name, err)
		if tx.phase == resultConfirmed {
			break
		}
		if !retry || attempt == 20 {
			return failure
		}
		if err := tx.fault.Hit("s9.retry.wait", "before"); err != nil {
			return problem(codes.ApplyFailed, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	return problemIf(codes.PostWriteFailed, tx.dirsync(tx.dir, "dirsync.post"))
}

func (tx *Transaction) Applied() bool { return tx.phase == resultConfirmed }

func (tx *Transaction) PanicCode() codes.Code {
	switch tx.phase {
	case resultConfirmed:
		return codes.PostWriteFailed
	case resultUnknown:
		return codes.ApplyUnknown
	case originalConfirmed:
		return codes.ApplyFailed
	default:
		return codes.InternalError
	}
}

func (tx *Transaction) confirm() (string, *os.File, *Error) {
	t := tx.state.target
	observed, walkError := t.Root.walkNames(t.Logical, !tx.before.Exists)
	if walkError != nil {
		return "", nil, problem(codes.Conflict, errors.New(walkError.Detail))
	}
	defer observed.Close()
	expectedDir, expectedErr := fileStat(tx.dir)
	gotDir, gotErr := fileStat(observed.parent)
	if err := errors.Join(expectedErr, gotErr); err != nil {
		return "", nil, problem(codes.IOError, err)
	}
	name := t.tail[len(t.tail)-1]
	if expectedDir.id != gotDir.id || len(observed.tail) != 1 || observed.tail[0] != name || tx.before.Exists && observed.Path != t.Path {
		return "", nil, problem(codes.Conflict, nil)
	}
	if tx.temp != nil {
		see, err := openRegular(tx.dir, tx.rec.Temp.Path)
		if err != nil {
			return "", nil, problem(codes.Conflict, err)
		}
		actual, err := readObserved(see, false)
		see.Close()
		if err != nil || actual.stat.id != tx.after.stat.id || actual.hash != tx.after.hash {
			return "", nil, problem(codes.Conflict, err)
		}
	}
	if !tx.before.Exists {
		if _, err := inspect(tx.dir, name); err == nil {
			return "", nil, problem(codes.TargetExists, nil)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", nil, problem(codes.IOError, err)
		}
		return name, nil, nil
	}
	var file *os.File
	err := tx.retryOpen("s9.check.open", func() error {
		var err error
		if tx.after.Exists {
			file, err = openRegular(tx.dir, name)
		} else {
			file, err = openDelete(tx.dir, name, false, true)
		}
		return err
	})
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil, problem(codes.Conflict, err)
		}
		code := codes.IOError
		if tx.phase == originalConfirmed {
			code = codes.ApplyFailed
		}
		return "", nil, problem(code, err)
	}
	actual, err := readObserved(file, true)
	if err != nil || !sameOriginal(tx.before, actual) || t.hasRequestID && t.requestID == actual.stat.id {
		file.Close()
		return "", nil, problem(codes.Conflict, err)
	}
	if tx.after.Exists {
		file.Close()
		file = nil
	}
	return name, file, nil
}

func sameOriginal(before, after Snapshot) bool {
	a, b := before.stat, after.stat
	return a.id == b.id && a.size == b.size && a.nlink == b.nlink && a.modtime == b.modtime &&
		before.hash == after.hash && before.attributes == after.attributes
}

func readObserved(f *os.File, attrs bool) (Snapshot, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return Snapshot{}, err
	}
	i, err := fileStat(f)
	if err != nil {
		return Snapshot{}, err
	}
	if !i.mode.IsRegular() || i.size > targetLimit {
		return Snapshot{}, errors.New("invalid file for observation")
	}
	data, err := io.ReadAll(io.LimitReader(f, targetLimit+1))
	if err != nil || len(data) > targetLimit {
		return Snapshot{}, errors.Join(err, errors.New("cannot read observed file"))
	}
	var attr attributeFingerprint
	if attrs {
		attr, err = fingerprint(f, i)
	}
	return Snapshot{stat: i, Exists: true, hash: sha256.Sum256(data), attributes: attr}, err
}

func (tx *Transaction) retryOpen(point string, open func() error) error {
	for attempt := 0; ; attempt++ {
		err := tx.fault.Hit(point, "before")
		if err == nil {
			err = open()
		}
		if !sharingViolation(err) || attempt == 20 {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func observe(dir *os.File, name string) (Snapshot, error) {
	i, err := inspect(dir, name)
	if errors.Is(err, fs.ErrNotExist) {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	if !i.mode.IsRegular() {
		return Snapshot{Exists: true, stat: i}, nil
	}
	f, err := openRegular(dir, name)
	if err != nil {
		return Snapshot{}, err
	}
	defer f.Close()
	return readObserved(f, false)
}

func (tx *Transaction) judge(name string, operationErr error) (*Error, bool) {
	var seen Snapshot
	err := tx.retryOpen("s9.judge.open", func() error {
		var err error
		seen, err = observe(tx.dir, name)
		return err
	})
	if err != nil {
		return problem(codes.ApplyUnknown, operationErr), false
	}
	if tx.after.Exists && seen.Exists && seen.stat.id == tx.after.stat.id && seen.hash == tx.after.hash {
		tx.phase = resultConfirmed
		return nil, false
	}
	if !tx.after.Exists {
		if seen.Exists && seen.stat.id == tx.before.stat.id && seen.hash == tx.before.hash {
			tx.phase = originalConfirmed
			return problem(codes.ApplyFailed, operationErr), false
		}
		return problem(codes.ApplyUnknown, operationErr), false
	}
	temp, err := inspect(tx.dir, tx.rec.Temp.Path)
	if err != nil || temp.id != tx.after.stat.id {
		return problem(codes.ApplyUnknown, operationErr), false
	}
	if tx.before.Exists {
		if seen.Exists && seen.stat.id == tx.before.stat.id && seen.hash == tx.before.hash {
			tx.phase = originalConfirmed
			return problem(codes.ApplyFailed, operationErr), sharingViolation(operationErr)
		}
	} else {
		if !seen.Exists {
			tx.phase = originalConfirmed
			if noReplaceUnsupported(operationErr) {
				return problem(codes.IOError, operationErr), false
			}
			return problem(codes.ApplyFailed, operationErr), false
		}
		if seen.stat.id != tx.after.stat.id && nameCollision(operationErr) {
			tx.phase = originalConfirmed
			return problem(codes.TargetExists, operationErr), false
		}
	}
	return problem(codes.ApplyUnknown, operationErr), false
}

func (tx *Transaction) Commit() *Error {
	if err := tx.fault.Hit("s10.commit", "before"); err != nil {
		return problem(codes.PostWriteFailed, err)
	}
	s := tx.state
	if tx.command == "undo" {
		tx.closeFiles()
		if !tx.after.Exists {
			s.target.releaseTargetHandles()
		}
		return problemIf(codes.PostWriteFailed, s.finishUndo(&tx.rec, tx.fault))
	}
	if err := renameRecord(s.recordDir, tx.filename, "record.json"); err != nil {
		return problem(codes.PostWriteFailed, err)
	}
	if old := s.record; old != nil {
		// A snapshot no longer referenced by the old committed record can
		// be collected later if removal fails.
		s.dropSnapshot(old.Snapshot, "")
	}
	return nil
}

func (tx *Transaction) closeFiles() {
	if tx.temp != nil {
		tx.temp.Close()
		tx.temp = nil
	}
	if tx.dir != nil && tx.dir != tx.state.target.parent {
		tx.dir.Close()
		tx.dir = nil
	}
}

func (tx *Transaction) Cleanup(code codes.Code) error {
	defer tx.closeFiles()
	if err := tx.fault.Hit("s10.cleanup", "before"); err != nil {
		return err
	}
	if tx.Applied() {
		return nil
	}
	var failures []error
	if tx.rec.Temp.Path != "" && tx.dir != nil {
		failures = append(failures, removeIfID(tx.dir, tx.rec.Temp.Path, tx.rec.Temp.ID, false))
	}
	tx.closeFiles()
	dirs := slices.Clone(tx.newDirs)
	slices.Reverse(dirs)
	failures = append(failures, tx.state.removeDirectories(dirs, nil))
	if code != codes.ApplyUnknown {
		dir := tx.state.recordDir
		if tx.pending {
			failures = append(failures, removeStateFile(dir, tx.filename))
		}
		if tx.command != "undo" {
			failures = append(failures, removeStateFile(dir, tx.rec.Snapshot))
		}
	}
	return errors.Join(failures...)
}

func (t *Target) releaseTargetHandles() {
	if t.observed != nil {
		t.observed.Close()
		t.observed = nil
	}
	if t.parent != nil {
		t.parent.Close()
		t.parent = nil
	}
}

func (s *State) removeDirectories(dirs []recordPath, injector *fault.Injector) error {
	root := s.target.Root
	var failures []error
	for _, entry := range dirs {
		for _, path := range recordNames(entry.Path) {
			if !filepath.IsLocal(path) {
				continue
			}
			parent, name, err := root.recordedParent(path)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				failures = append(failures, err)
				continue
			}
			if injector != nil {
				err = injector.Hit("undo.dir.remove", "before")
			}
			if err == nil {
				err = removeIfID(parent, name, entry.ID, true)
			}
			if err == nil {
				err = syncDirectory(parent)
			}
			parent.Close()
			if err != nil && injector != nil {
				return err
			}
			if injector != nil {
				injector.Hit("undo.dir.remove:"+entry.Path, "after")
				if err := injector.Hit("undo.dir.remove", "after"); err != nil {
					return err
				}
			}
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
