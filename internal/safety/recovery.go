package safety

import (
	"encoding/hex"
	"errors"
	"io/fs"
	"path/filepath"

	"myedit/internal/boundary"
	"myedit/internal/fault"
)

func matched(seen Snapshot, entry recordEntry) bool {
	if entry.Exists != nil && !*entry.Exists {
		return !seen.Exists
	}
	return seen.Exists && seen.stat.id.String() == entry.ID &&
		hex.EncodeToString(seen.hash[:]) == entry.SHA256
}

func (s *State) observedTarget() (Snapshot, error) {
	t := s.target
	rel, _, inside := boundary.Relative(t.Root.Path, t.Path)
	if !inside {
		return Snapshot{}, errors.New("target outside project root")
	}
	dir, name, err := t.Root.recordedParent(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	defer dir.Close()
	return observe(dir, name)
}

func (s *State) recoverPending(rec *recordInfo) error {
	const pending = "pending.json"
	if rec.Phase == "snapshot" {
		return errors.Join(removeStateFile(s.recordDir, pending), removeStateFile(s.recordDir, rec.Snapshot))
	}
	now, err := s.observedTarget()
	if err != nil {
		return err
	}
	switch {
	case matched(now, rec.Post):
		if err := renameRecord(s.recordDir, pending, "record.json"); err != nil {
			return err
		}
		if s.record != nil {
			s.dropSnapshot(s.record.Snapshot, "")
		}
		s.record = rec
		return nil
	case matched(now, rec.Pre):
		if err := s.removeRecordedTemp(rec); err != nil {
			return err
		}
		if err := s.removeDirsInRecovery(rec.CreatedDirs); err != nil {
			return err
		}
		if err := removeStateFile(s.recordDir, rec.Snapshot); err != nil {
			return err
		}
		return removeStateFile(s.recordDir, pending)
	default:
		if err := renameRecord(s.recordDir, pending, "stale-"+rec.OpID+".json"); err != nil {
			return err
		}
		return s.removeRecordedTemp(rec)
	}
}

func (s *State) recoverUndo(rec *recordInfo, injector *fault.Injector) error {
	const undo = "undo.json"
	if rec.Phase == "started" {
		return removeStateFile(s.recordDir, undo)
	}
	now, err := s.observedTarget()
	if err != nil {
		return err
	}
	resurrected := rec.Snapshot != "" && matched(now, recordEntry{ID: rec.Temp.ID, SHA256: rec.Pre.SHA256})
	switch {
	case rec.Snapshot == "" && !now.Exists || resurrected:
		if err := s.removeRecordedTemp(rec); err != nil {
			return err
		}
		if rec.Snapshot == "" {
			s.target.releaseTargetHandles()
		}
		err := s.finishUndo(rec, injector)
		if rec.Snapshot == "" {
			err = errors.Join(err, s.refreshTarget())
		}
		return err
	case matched(now, rec.Post):
		if err := s.removeRecordedTemp(rec); err != nil {
			return err
		}
		return removeStateFile(s.recordDir, undo)
	default:
		if err := renameRecord(s.recordDir, undo, "stale-"+rec.OpID+".json"); err != nil {
			return err
		}
		return s.removeRecordedTemp(rec)
	}
}

func (s *State) removeRecordedTemp(rec *recordInfo) error {
	if rec.Temp.Path == "" {
		return nil
	}
	t := s.target
	rel, _, inside := boundary.Relative(t.Root.Path, t.Path)
	if !inside {
		return errors.New("record target outside project root")
	}
	dir, _, err := t.Root.recordedParent(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := removeIfID(dir, rec.Temp.Path, rec.Temp.ID, false); err != nil {
		return err
	}
	return syncDirectory(dir)
}

func (s *State) removeDirsInRecovery(dirs []recordPath) error {
	if len(dirs) == 0 {
		return nil
	}
	s.target.releaseTargetHandles()
	return errors.Join(s.removeDirectories(dirs, nil), s.refreshTarget())
}

func (s *State) refreshTarget() error {
	t := s.target
	newTarget, err := t.Root.walk(t.Logical)
	if err != nil {
		return errors.New(string(err.Code) + " " + err.Detail)
	}
	t.parent, t.observed, t.tail = newTarget.parent, newTarget.observed, newTarget.tail
	t.notFile, t.existed, t.initial = newTarget.notFile, newTarget.existed, newTarget.initial
	return nil
}

func (s *State) finishUndo(rec *recordInfo, injector *fault.Injector) error {
	if rec.Snapshot == "" {
		if err := s.removeDirectories(rec.CreatedDirs, injector); err != nil {
			return err
		}
	}
	for _, file := range []string{"record.json", rec.Snapshot, "undo.json"} {
		if file == "" {
			continue
		}
		if err := injector.Hit("undo.file.remove", "before"); err != nil {
			return err
		}
		var err error
		if file == rec.Snapshot {
			err = s.dropSnapshot(file, "undo.json")
		} else {
			err = removeStateFile(s.recordDir, file)
		}
		if err != nil {
			return err
		}
		injector.Hit("undo.file.remove:"+filepath.Base(file), "after")
		if err := injector.Hit("undo.file.remove", "after"); err != nil {
			return err
		}
	}
	s.record = nil
	return nil
}

func (s *State) forgetExpired() {
	if s.record == nil || !s.record.expired() {
		return
	}
	if err := removeStateFile(s.recordDir, "record.json"); err == nil {
		s.dropSnapshot(s.record.Snapshot, "")
	}
	s.record = nil
}
