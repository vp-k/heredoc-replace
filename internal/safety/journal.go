package safety

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"
)

func randomHex(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func encodePath(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return "b64:" + base64.StdEncoding.EncodeToString([]byte(s))
}

func (s *State) ensureRecordDir() error {
	if s.recordDir != nil {
		return nil
	}
	dir, err := openStateDir(s.records, s.recordKey, true)
	if err != nil {
		return err
	}
	s.recordDir = dir
	return syncDirectory(s.records)
}

func createTemp(parent *os.File, state bool) (*os.File, string, error) {
	for i := 0; i < 2; i++ {
		token, err := randomHex(8)
		if err != nil {
			return nil, "", err
		}
		name := ".myedit-" + token + ".tmp"
		f, err := createPrivateFile(parent, name, state)
		if !errors.Is(err, fs.ErrExist) || i == 1 {
			return f, name, err
		}
	}
	panic("unreachable")
}

func storeRecord(dir *os.File, filename string, rec *recordInfo, syncParent bool) error {
	data, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, name, err := createTemp(dir, true)
	if err != nil {
		return err
	}
	done := false
	defer func() {
		f.Close()
		if !done {
			removeIfID(dir, name, "", false)
		}
	}()
	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	if err := syncFile(f); err != nil {
		return err
	}
	if err := renameObject(f, dir, dir, name, filename, true); err != nil {
		return err
	}
	done = true
	if syncParent {
		return syncDirectory(dir)
	}
	return nil
}

func renameRecord(dir *os.File, from, to string) error {
	f, err := openDelete(dir, from, false, false)
	if err != nil {
		return err
	}
	defer f.Close()
	i, err := fileStat(f)
	if err != nil {
		return err
	}
	if !i.mode.IsRegular() || i.nlink != 1 {
		return errors.New("unsafe record type")
	}
	if err := renameObject(f, dir, dir, from, to, true); err != nil {
		return err
	}
	return syncDirectory(dir)
}

func removeStateFile(dir *os.File, name string) error {
	if name == "" {
		return nil
	}
	i, err := inspect(dir, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !i.mode.IsRegular() || i.nlink != 1 {
		return errors.New("unsafe object in state directory")
	}
	if err := removeIfID(dir, name, i.id.String(), false); err != nil {
		return err
	}
	return syncDirectory(dir)
}

func (r *Root) recordedParent(path string) (*os.File, string, error) {
	parts := pathParts(path)
	if len(parts) == 0 {
		return nil, "", errors.New("record contains an empty path")
	}
	dir, err := pinDirectory(r.file)
	if err != nil {
		return nil, "", err
	}
	for _, piece := range parts[:len(parts)-1] {
		next, err := openChildDir(dir, piece)
		dir.Close()
		if err != nil {
			return nil, "", err
		}
		got, err := fileStat(next)
		if err != nil || !got.mode.IsDir() {
			next.Close()
			return nil, "", errors.Join(err, errors.New("invalid record parent"))
		}
		dir = next
	}
	return dir, filepath.Base(path), nil
}
