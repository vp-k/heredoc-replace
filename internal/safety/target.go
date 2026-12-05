package safety

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"

	"myedit/internal/codes"
)

const targetLimit = 32 << 20

type attributeFingerprint struct {
	stored    string
	preserved string
}

type Snapshot struct {
	file       *os.File
	Data       []byte
	hash       [32]byte
	stat       info
	attributes attributeFingerprint
	Exists     bool
}

func (s Snapshot) SHA256() string {
	if !s.Exists {
		return "absent"
	}
	return hex.EncodeToString(s.hash[:])
}

func (s *State) ReadTarget(command string, overwrite bool) (current, restore Snapshot, failure *Error) {
	t := s.target
	var record *recordInfo
	if command == "undo" {
		s.forgetExpired()
		record = s.record
		if record == nil {
			return current, restore, problem(codes.UndoNoRecord, nil)
		}
	}
	if t.notFile {
		return current, restore, problem(codes.TargetNotFile, nil)
	}

	found, failure := t.Root.walk(t.Logical)
	if failure != nil {
		return current, restore, failure
	}
	defer found.Close()

	switch {
	case found.notFile:
		return current, restore, problem(codes.TargetNotFile, nil)
	case command == "write" && !overwrite && found.existed:
		return current, restore, problem(codes.TargetExists, nil)
	case command == "write" && !overwrite:
		return current, restore, nil
	case !found.existed && command == "undo":
		return current, restore, problem(codes.UndoChanged, nil)
	case !found.existed:
		return current, restore, problem(codes.TargetNotFound, nil)
	case found.Path != t.Path:
		return current, restore, problem(codes.Conflict, nil)
	case found.initial.nlink >= 2:
		return current, restore, problem(codes.TargetHardlink, nil)
	}

	f, err := openRegular(found.parent, found.tail[0])
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return current, restore, problem(codes.Conflict, err)
		}
		return current, restore, problem(codes.IOError, err)
	}
	s.originalFile = f
	state, err := fileStat(f)
	if err != nil {
		return current, restore, problem(codes.IOError, err)
	}
	if !state.mode.IsRegular() || state.id != found.initial.id {
		return current, restore, problem(codes.Conflict, nil)
	}
	if state.nlink >= 2 {
		return current, restore, problem(codes.TargetHardlink, nil)
	}
	attr, err := fingerprint(f, state)
	if err != nil {
		return current, restore, problem(codes.AttrUnpreservable, err)
	}
	tooLarge := codes.TargetTooLarge
	if command == "undo" {
		tooLarge = codes.UndoChanged
	}
	if state.size > targetLimit {
		return current, restore, problem(tooLarge, nil)
	}
	data, err := io.ReadAll(io.LimitReader(f, targetLimit+1))
	if err != nil {
		return current, restore, problem(codes.IOError, err)
	}
	if len(data) > targetLimit {
		return current, restore, problem(tooLarge, nil)
	}

	current = Snapshot{file: f, Data: data, hash: sha256.Sum256(data), stat: state, attributes: attr, Exists: true}
	if record == nil {
		return current, restore, nil
	}
	if record.Post.ID != state.id.String() || record.Post.SHA256 != hex.EncodeToString(current.hash[:]) {
		return current, restore, problem(codes.UndoChanged, nil)
	}
	if record.Snapshot == "" {
		if record.Post.Attr != attr.stored {
			return current, restore, problem(codes.UndoChanged, nil)
		}
		return current, restore, nil
	}
	if restore, err = s.readSnapshot(record); err != nil {
		return current, restore, problem(codes.IOError, err)
	}
	return current, restore, nil
}
