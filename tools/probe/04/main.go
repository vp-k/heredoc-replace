// Probe for 04_safety_v1.md. Windows only. Run: probe.exe <sub> <workdir>
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var (
	k32                  = syscall.NewLazyDLL("kernel32.dll")
	adv                  = syscall.NewLazyDLL("advapi32.dll")
	pReplaceFileW        = k32.NewProc("ReplaceFileW")
	pMoveFileExW         = k32.NewProc("MoveFileExW")
	pGetFinalPath        = k32.NewProc("GetFinalPathNameByHandleW")
	pGetVolumeInfo       = k32.NewProc("GetVolumeInformationW")
	pLockFileEx          = k32.NewProc("LockFileEx")
	pGetFileSecurityW    = adv.NewProc("GetFileSecurityW")
	pSetFileSecurityW    = adv.NewProc("SetFileSecurityW")
	pSD2String           = adv.NewProc("ConvertSecurityDescriptorToStringSecurityDescriptorW")
	pString2SD           = adv.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
)

const (
	MOVEFILE_REPLACE_EXISTING = 0x1
	MOVEFILE_WRITE_THROUGH    = 0x8
	DACL_SECURITY_INFORMATION = 0x4
	LOCKFILE_FAIL_IMMEDIATELY = 0x1
	LOCKFILE_EXCLUSIVE_LOCK   = 0x2
	FILE_SHARE_READ           = 0x1
	FILE_SHARE_WRITE          = 0x2
	FILE_SHARE_DELETE         = 0x4
	FILE_FLAG_BACKUP_SEMANTICS = 0x02000000
)

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func errno(err error) string {
	if err == nil {
		return "ok"
	}
	var en syscall.Errno
	if errors.As(err, &en) {
		return fmt.Sprintf("errno=%d %v", uint32(en), en)
	}
	return err.Error()
}

func callErr(r1 uintptr, e error) error {
	if r1 != 0 {
		return nil
	}
	return e
}

func replaceFile(target, repl string) error {
	r1, _, e := pReplaceFileW.Call(uintptr(unsafe.Pointer(u16(target))), uintptr(unsafe.Pointer(u16(repl))), 0, 0, 0, 0)
	return callErr(r1, e)
}

func moveFileEx(src, dst string, flags uint32) error {
	r1, _, e := pMoveFileExW.Call(uintptr(unsafe.Pointer(u16(src))), uintptr(unsafe.Pointer(u16(dst))), uintptr(flags))
	return callErr(r1, e)
}

func openHandle(path string, access, share uint32, dir bool) (syscall.Handle, error) {
	var flags uint32 = syscall.FILE_ATTRIBUTE_NORMAL
	if dir {
		flags = FILE_FLAG_BACKUP_SEMANTICS
	}
	return syscall.CreateFile(u16(path), access, share, nil, syscall.OPEN_EXISTING, flags, 0)
}

func info(path string) (syscall.ByHandleFileInformation, error) {
	var fi syscall.ByHandleFileInformation
	h, err := openHandle(path, 0, FILE_SHARE_READ|FILE_SHARE_WRITE|FILE_SHARE_DELETE, true)
	if err != nil {
		return fi, err
	}
	defer syscall.CloseHandle(h)
	err = syscall.GetFileInformationByHandle(h, &fi)
	return fi, err
}

func fileID(path string) string {
	fi, err := info(path)
	if err != nil {
		return "id-err:" + errno(err)
	}
	return fmt.Sprintf("%08x-%08x%08x", fi.VolumeSerialNumber, fi.FileIndexHigh, fi.FileIndexLow)
}

func finalPath(path string) string {
	h, err := openHandle(path, 0, FILE_SHARE_READ|FILE_SHARE_WRITE|FILE_SHARE_DELETE, true)
	if err != nil {
		return "open-err:" + errno(err)
	}
	defer syscall.CloseHandle(h)
	buf := make([]uint16, 1024)
	r1, _, e := pGetFinalPath.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if r1 == 0 {
		return "final-err:" + errno(e)
	}
	return syscall.UTF16ToString(buf[:r1])
}

func content(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "<missing>"
		}
		return "<read-err " + errno(err) + ">"
	}
	return string(b)
}

func listDir(dir string) string {
	es, err := os.ReadDir(dir)
	if err != nil {
		return "list-err:" + errno(err)
	}
	var n []string
	for _, e := range es {
		n = append(n, e.Name())
	}
	return strings.Join(n, ",")
}

func getDACL(path string) string {
	var need uint32
	pGetFileSecurityW.Call(uintptr(unsafe.Pointer(u16(path))), DACL_SECURITY_INFORMATION, 0, 0, uintptr(unsafe.Pointer(&need)))
	if need == 0 {
		return "dacl-err"
	}
	buf := make([]byte, need)
	r1, _, e := pGetFileSecurityW.Call(uintptr(unsafe.Pointer(u16(path))), DACL_SECURITY_INFORMATION, uintptr(unsafe.Pointer(&buf[0])), uintptr(need), uintptr(unsafe.Pointer(&need)))
	if r1 == 0 {
		return "dacl-err:" + errno(e)
	}
	var s *uint16
	var l uint32
	r1, _, e = pSD2String.Call(uintptr(unsafe.Pointer(&buf[0])), 1, DACL_SECURITY_INFORMATION, uintptr(unsafe.Pointer(&s)), uintptr(unsafe.Pointer(&l)))
	if r1 == 0 {
		return "sddl-err:" + errno(e)
	}
	return syscall.UTF16ToString(unsafe.Slice(s, l))
}

func setDACL(path, sddl string) error {
	var sd uintptr
	r1, _, e := pString2SD.Call(uintptr(unsafe.Pointer(u16(sddl))), 1, uintptr(unsafe.Pointer(&sd)), 0)
	if r1 == 0 {
		return e
	}
	r1, _, e = pSetFileSecurityW.Call(uintptr(unsafe.Pointer(u16(path))), DACL_SECURITY_INFORMATION, sd)
	return callErr(r1, e)
}

func attrs(path string) string {
	a, err := syscall.GetFileAttributes(u16(path))
	if err != nil {
		return "attr-err:" + errno(err)
	}
	return fmt.Sprintf("0x%x", a)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

// ---------- subcommands ----------

func subFS(dir string) {
	vol := filepath.VolumeName(dir) + `\`
	name := make([]uint16, 64)
	var serial, maxlen, flags uint32
	r1, _, e := pGetVolumeInfo.Call(uintptr(unsafe.Pointer(u16(vol))), 0, 0, uintptr(unsafe.Pointer(&serial)), uintptr(unsafe.Pointer(&maxlen)), uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	if r1 == 0 {
		fmt.Println("fs", vol, errno(e))
		return
	}
	fmt.Printf("fs %s type=%s flags=0x%x maxcomp=%d\n", vol, syscall.UTF16ToString(name), flags, maxlen)
}

type method struct {
	name string
	fn   func(dir, target, tmp string) error
}

func methods() []method {
	return []method{
		{"ReplaceFileW", func(d, t, p string) error { return replaceFile(t, p) }},
		{"MoveFileExW", func(d, t, p string) error { return moveFileEx(p, t, MOVEFILE_REPLACE_EXISTING|MOVEFILE_WRITE_THROUGH) }},
		{"os.Rename", func(d, t, p string) error { return os.Rename(p, t) }},
		{"Root.Rename", func(d, t, p string) error {
			r, err := os.OpenRoot(d)
			if err != nil {
				return err
			}
			defer r.Close()
			return r.Rename(filepath.Base(p), filepath.Base(t))
		}},
	}
}

func subReplace(work string) {
	holders := []struct {
		name  string
		share uint32
		acc   uint32
	}{
		{"none", 0, 0},
		{"R", FILE_SHARE_READ, syscall.GENERIC_READ},
		{"RW", FILE_SHARE_READ | FILE_SHARE_WRITE, syscall.GENERIC_READ},
		{"RD", FILE_SHARE_READ | FILE_SHARE_DELETE, syscall.GENERIC_READ},
		{"RWD", FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE, syscall.GENERIC_READ},
		{"readonly", 0, 0},
	}
	for _, m := range methods() {
		for _, h := range holders {
			d := filepath.Join(work, "rep", m.name+"_"+h.name)
			os.RemoveAll(d)
			must(os.MkdirAll(d, 0o755))
			t := filepath.Join(d, "t.txt")
			p := filepath.Join(d, "t.tmp")
			must(os.WriteFile(t, []byte("OLD"), 0o644))
			must(os.WriteFile(p, []byte("NEW"), 0o644))
			idT, idP := fileID(t), fileID(p)
			var hd syscall.Handle = syscall.InvalidHandle
			if h.name == "readonly" {
				must(syscall.SetFileAttributes(u16(t), syscall.FILE_ATTRIBUTE_READONLY))
			} else if h.name != "none" {
				var err error
				hd, err = openHandle(t, h.acc, h.share, false)
				must(err)
			}
			err := m.fn(d, t, p)
			during := fmt.Sprintf("target=%s tmp=%s dir=[%s]", content(t), content(p), listDir(d))
			if hd != syscall.InvalidHandle {
				syscall.CloseHandle(hd)
			}
			after := fmt.Sprintf("target=%s tmp=%s dir=[%s]", content(t), content(p), listDir(d))
			idAfter := fileID(t)
			idWhich := "other"
			if idAfter == idT {
				idWhich = "orig-id"
			} else if idAfter == idP {
				idWhich = "tmp-id"
			}
			fmt.Printf("replace %-12s holder=%-8s err=%s | while-held: %s | after-close: %s | id=%s\n", m.name, h.name, errno(err), during, after, idWhich)
			if h.name == "readonly" {
				syscall.SetFileAttributes(u16(t), syscall.FILE_ATTRIBUTE_NORMAL)
			}
		}
		// attribute preservation
		d := filepath.Join(work, "rep", m.name+"_attr")
		os.RemoveAll(d)
		must(os.MkdirAll(d, 0o755))
		t := filepath.Join(d, "t.txt")
		p := filepath.Join(d, "t.tmp")
		must(os.WriteFile(t, []byte("OLD"), 0o644))
		must(os.WriteFile(t+":zone", []byte("Z"), 0o644))
		must(os.WriteFile(p, []byte("NEW"), 0o644))
		must(setDACL(t, "D:P(A;;FA;;;WD)"))
		must(syscall.SetFileAttributes(u16(t), syscall.FILE_ATTRIBUTE_HIDDEN))
		beforeT := fmt.Sprintf("attrs=%s dacl=%s", attrs(t), getDACL(t))
		beforeP := fmt.Sprintf("attrs=%s dacl=%s", attrs(p), getDACL(p))
		err := m.fn(d, t, p)
		fmt.Printf("attr    %-12s err=%s | target-before: %s | tmp-before: %s | after: attrs=%s dacl=%s ads=%s content=%s\n",
			m.name, errno(err), beforeT, beforeP, attrs(t), getDACL(t), content(t+":zone"), content(t))
		syscall.SetFileAttributes(u16(t), syscall.FILE_ATTRIBUTE_NORMAL)
	}
}

func subDirHold(work string) {
	for _, share := range []struct {
		name string
		v    uint32
	}{{"RW", FILE_SHARE_READ | FILE_SHARE_WRITE}, {"RWD", FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE}} {
		base := filepath.Join(work, "dh_"+share.name)
		os.RemoveAll(base)
		must(os.MkdirAll(filepath.Join(base, "a", "b"), 0o755))
		must(os.WriteFile(filepath.Join(base, "a", "b", "t.txt"), []byte("x"), 0o644))
		h, err := openHandle(filepath.Join(base, "a", "b"), syscall.GENERIC_READ, share.v, true)
		must(err)
		e1 := os.Rename(filepath.Join(base, "a"), filepath.Join(base, "a2"))
		e2 := os.Rename(filepath.Join(base, "a", "b"), filepath.Join(base, "a", "b2"))
		e3 := os.Rename(filepath.Join(base, "a", "b", "t.txt"), filepath.Join(base, "a", "b", "t2.txt"))
		syscall.CloseHandle(h)
		fmt.Printf("dirhold dir-handle share=%-3s rename-grandparent=%s rename-held-dir=%s rename-file-inside=%s\n", share.name, errno(e1), errno(e2), errno(e3))
	}
	// file handle held with RWD, rename ancestor
	base := filepath.Join(work, "dh_file")
	os.RemoveAll(base)
	must(os.MkdirAll(filepath.Join(base, "a", "b"), 0o755))
	f := filepath.Join(base, "a", "b", "t.txt")
	must(os.WriteFile(f, []byte("x"), 0o644))
	h, err := openHandle(f, syscall.GENERIC_READ, FILE_SHARE_READ|FILE_SHARE_WRITE|FILE_SHARE_DELETE, false)
	must(err)
	e1 := os.Rename(filepath.Join(base, "a"), filepath.Join(base, "a2"))
	syscall.CloseHandle(h)
	fmt.Printf("dirhold file-handle share=RWD rename-grandparent=%s\n", errno(e1))
}

func mklinkJ(link, target string) error {
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func subRoot(work string) {
	base := filepath.Join(work, "rt")
	os.RemoveAll(base)
	R := filepath.Join(base, "R")
	O := filepath.Join(base, "O")
	must(os.MkdirAll(filepath.Join(R, "inner"), 0o755))
	must(os.MkdirAll(O, 0o755))
	must(os.WriteFile(filepath.Join(R, "inner", "a.txt"), []byte("A"), 0o644))
	must(os.WriteFile(filepath.Join(O, "b.txt"), []byte("B"), 0o644))
	mk := func(name string, err error) {
		fmt.Printf("root mk %-12s %s\n", name, errno(err))
	}
	mk("lrel.txt", os.Symlink(`inner\a.txt`, filepath.Join(R, "lrel.txt")))
	mk("labs.txt", os.Symlink(filepath.Join(R, "inner", "a.txt"), filepath.Join(R, "labs.txt")))
	mk("dlrel", os.Symlink(`inner`, filepath.Join(R, "dlrel")))
	mk("dlabs", os.Symlink(filepath.Join(R, "inner"), filepath.Join(R, "dlabs")))
	mk("jin", mklinkJ(filepath.Join(R, "jin"), filepath.Join(R, "inner")))
	mk("jout", mklinkJ(filepath.Join(R, "jout"), O))
	mk("lout.txt", os.Symlink(`..\O\b.txt`, filepath.Join(R, "lout.txt")))
	mk("loutabs.txt", os.Symlink(filepath.Join(O, "b.txt"), filepath.Join(R, "loutabs.txt")))
	must(os.WriteFile(filepath.Join(R, "inner", "a.txt:s"), []byte("S"), 0o644))
	root, err := os.OpenRoot(R)
	must(err)
	defer root.Close()
	names := []string{"inner/a.txt", "INNER/A.TXT", "lrel.txt", "labs.txt", "dlrel/a.txt", "dlabs/a.txt", "jin/a.txt", "jout/b.txt", "lout.txt", "loutabs.txt", "inner/a.txt:s", "NUL", "inner/CON.txt", "inner/a.txt.", "../O/b.txt", "jin", "dlabs", "labs.txt"}
	for _, n := range names {
		var oerr error
		f, err := root.Open(n)
		oerr = err
		if f != nil {
			f.Close()
		}
		li, lerr := root.Lstat(n)
		lmode := "?"
		if lerr == nil {
			lmode = li.Mode().String()
		}
		full := filepath.Join(R, filepath.FromSlash(n))
		ev, everr := filepath.EvalSymlinks(full)
		if everr != nil {
			ev = "err:" + errno(everr)
		}
		ri, rerr := os.Lstat(full)
		osmode := "?"
		if rerr == nil {
			osmode = ri.Mode().String()
		}
		fmt.Printf("root %-14s root.Open=%s | root.Lstat=%s %s | os.Lstat=%s | final=%s | EvalSymlinks=%s\n", n, errno(oerr), lmode, errno(lerr), osmode, finalPath(full), ev)
	}
	// rename into a dir reached through junction / abs dir link
	must(os.WriteFile(filepath.Join(R, "inner", "x.tmp"), []byte("N"), 0o644))
	fmt.Printf("root Rename inner/x.tmp->jin/x.txt %s\n", errno(root.Rename("inner/x.tmp", "jin/x.txt")))
	fmt.Printf("root Readlink jin=%q labs=%q\n", must2(root.Readlink("jin")), must2(root.Readlink("labs.txt")))
}

func must2(s string, err error) string {
	if err != nil {
		return "err:" + errno(err)
	}
	return s
}

func subPaths() {
	forms := []string{`C:foo`, `\foo`, `/foo`, `C:\foo`, `\\?\C:\foo`, `\\.\C:\foo`, `\\server\share\foo`, `NUL`, `nul.txt`, `foo\COM1`, `foo\COM1.txt`, `a.txt:s`, `a.txt::$DATA`, `foo.`, `foo `, `..\x`, "COM\u00b9", `a/b`}
	for _, s := range forms {
		abs, err := filepath.Abs(s)
		if err != nil {
			abs = "err:" + errno(err)
		}
		fmt.Printf("path %-22q IsAbs=%-5v Vol=%-16q IsLocal=%-5v Abs=%s\n", s, filepath.IsAbs(s), filepath.VolumeName(s), filepath.IsLocal(s), abs)
	}
}

func nlink(path string) string {
	fi, err := info(path)
	if err != nil {
		return errno(err)
	}
	return fmt.Sprint(fi.NumberOfLinks)
}

func subLinks(work string) {
	d := filepath.Join(work, "ln")
	os.RemoveAll(d)
	must(os.MkdirAll(d, 0o755))
	a := filepath.Join(d, "a.txt")
	must(os.WriteFile(a, []byte("A"), 0o644))
	fmt.Printf("links nlink-before=%s\n", nlink(a))
	fmt.Printf("links os.Link=%s nlink-after=%s\n", errno(os.Link(a, filepath.Join(d, "b.txt"))), nlink(a))
	fmt.Printf("links symlink=%s\n", errno(os.Symlink("a.txt", filepath.Join(d, "s.txt"))))
	sa, _ := os.Stat(a)
	for _, n := range []string{"b.txt", "A.TXT", "s.txt"} {
		sb, err := os.Stat(filepath.Join(d, n))
		if err != nil {
			fmt.Println("links stat", n, errno(err))
			continue
		}
		fmt.Printf("links SameFile(a.txt,%s)=%v final=%s\n", n, os.SameFile(sa, sb), finalPath(filepath.Join(d, n)))
	}
	f, _ := os.Open(filepath.Join(d, "A.TXT"))
	fs, _ := f.Stat()
	f.Close()
	fmt.Printf("links SameFile(os.Stat a.txt, f.Stat A.TXT)=%v\n", os.SameFile(sa, fs))
	// rename keeps file id of moved file?
	p := filepath.Join(d, "c.tmp")
	must(os.WriteFile(p, []byte("C"), 0o644))
	idp := fileID(p)
	must(os.Rename(p, filepath.Join(d, "c.txt")))
	fmt.Printf("links rename keeps tmp id=%v\n", fileID(filepath.Join(d, "c.txt")) == idp)
}

func subExcl(work string) {
	d := filepath.Join(work, "ex")
	os.RemoveAll(d)
	must(os.MkdirAll(d, 0o755))
	t := filepath.Join(d, "t.txt")
	p := filepath.Join(d, "n.tmp")
	must(os.WriteFile(t, []byte("OLD"), 0o644))
	must(os.WriteFile(p, []byte("NEW"), 0o644))
	fmt.Printf("excl MoveFileExW-noreplace existing: %s target=%s tmp=%s\n", errno(moveFileEx(p, t, MOVEFILE_WRITE_THROUGH)), content(t), content(p))
	r, err := os.OpenRoot(d)
	must(err)
	fmt.Printf("excl Root.Link existing: %s target=%s nlink-tmp=%s\n", errno(r.Link("n.tmp", "t.txt")), content(t), nlink(p))
	_, err = r.OpenFile("t.txt", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	fmt.Printf("excl Root.OpenFile O_EXCL existing: %s\n", errno(err))
	r.Close()
	n := filepath.Join(d, "new.txt")
	fmt.Printf("excl MoveFileExW-noreplace new: %s new=%s tmp=%s\n", errno(moveFileEx(p, n, MOVEFILE_WRITE_THROUGH)), content(n), content(p))
}

func lockFile(h syscall.Handle, flags uint32) error {
	var ov syscall.Overlapped
	r1, _, e := pLockFileEx.Call(uintptr(h), uintptr(flags), 0, 1, 0, uintptr(unsafe.Pointer(&ov)))
	return callErr(r1, e)
}

func subLock(work string) {
	d := filepath.Join(work, "lk")
	os.RemoveAll(d)
	must(os.MkdirAll(d, 0o755))
	lf := filepath.Join(d, "00.lock")
	f1, err := os.OpenFile(lf, os.O_RDWR|os.O_CREATE, 0o600)
	must(err)
	f2, err := os.OpenFile(lf, os.O_RDWR|os.O_CREATE, 0o600)
	must(err)
	fmt.Printf("lock h1=%s\n", errno(lockFile(syscall.Handle(f1.Fd()), LOCKFILE_EXCLUSIVE_LOCK|LOCKFILE_FAIL_IMMEDIATELY)))
	fmt.Printf("lock h2-while-h1=%s\n", errno(lockFile(syscall.Handle(f2.Fd()), LOCKFILE_EXCLUSIVE_LOCK|LOCKFILE_FAIL_IMMEDIATELY)))
	f1.Close()
	fmt.Printf("lock h2-after-h1-close=%s\n", errno(lockFile(syscall.Handle(f2.Fd()), LOCKFILE_EXCLUSIVE_LOCK|LOCKFILE_FAIL_IMMEDIATELY)))
	f2.Close()
	exe, _ := os.Executable()
	out, err := exec.Command(exe, "lockchild", lf).CombinedOutput()
	fmt.Printf("lock child: %s %s\n", strings.TrimSpace(string(out)), errno(err))
	f3, err := os.OpenFile(lf, os.O_RDWR, 0o600)
	must(err)
	fmt.Printf("lock after-child-exit-without-unlock=%s\n", errno(lockFile(syscall.Handle(f3.Fd()), LOCKFILE_EXCLUSIVE_LOCK|LOCKFILE_FAIL_IMMEDIATELY)))
	f3.Close()
}

func subLockChild(lf string) {
	f, err := os.OpenFile(lf, os.O_RDWR, 0o600)
	must(err)
	fmt.Printf("child-lock=%s", errno(lockFile(syscall.Handle(f.Fd()), LOCKFILE_EXCLUSIVE_LOCK|LOCKFILE_FAIL_IMMEDIATELY)))
	os.Exit(0)
}

func replaceFileBak(target, repl, bak string) error {
	r1, _, e := pReplaceFileW.Call(uintptr(unsafe.Pointer(u16(target))), uintptr(unsafe.Pointer(u16(repl))), uintptr(unsafe.Pointer(u16(bak))), 0, 0, 0)
	return callErr(r1, e)
}

func subCombo(work string) {
	for _, hn := range []struct {
		name  string
		share uint32
	}{{"none", 0}, {"R", FILE_SHARE_READ}, {"RWD", FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE}} {
		d := filepath.Join(work, "combo_"+hn.name)
		os.RemoveAll(d)
		must(os.MkdirAll(d, 0o755))
		t, p, b := filepath.Join(d, "t.txt"), filepath.Join(d, "t.tmp"), filepath.Join(d, "t.bak")
		must(os.WriteFile(t, []byte("OLD"), 0o644))
		must(os.WriteFile(p, []byte("NEW"), 0o644))
		idT, idP := fileID(t), fileID(p)
		dh, err := openHandle(d, syscall.GENERIC_READ, FILE_SHARE_READ|FILE_SHARE_WRITE, true)
		must(err)
		var th syscall.Handle = syscall.InvalidHandle
		if hn.name != "none" {
			th, err = openHandle(t, syscall.GENERIC_READ, hn.share, false)
			must(err)
		}
		err = replaceFileBak(t, p, b)
		st := fmt.Sprintf("target=%s tmp=%s bak=%s dir=[%s]", content(t), content(p), content(b), listDir(d))
		bakID := fileID(b)
		if th != syscall.InvalidHandle {
			syscall.CloseHandle(th)
		}
		syscall.CloseHandle(dh)
		fmt.Printf("combo ReplaceFileW+bak dirheld holder=%-4s err=%s | %s | target-id=tmp:%v bak-id=orig:%v\n", hn.name, errno(err), st, fileID(t) == idP, bakID == idT)
	}
	// new file with dir held
	d := filepath.Join(work, "combo_new")
	os.RemoveAll(d)
	must(os.MkdirAll(d, 0o755))
	p := filepath.Join(d, "n.tmp")
	must(os.WriteFile(p, []byte("NEW"), 0o644))
	dh, err := openHandle(d, syscall.GENERIC_READ, FILE_SHARE_READ|FILE_SHARE_WRITE, true)
	must(err)
	err = moveFileEx(p, filepath.Join(d, "n.txt"), MOVEFILE_WRITE_THROUGH)
	syscall.CloseHandle(dh)
	fmt.Printf("combo MoveFileExW-new dirheld err=%s n.txt=%s\n", errno(err), content(filepath.Join(d, "n.txt")))
	// delete while held
	for _, hn := range []struct {
		name  string
		share uint32
	}{{"RW", FILE_SHARE_READ | FILE_SHARE_WRITE}, {"RWD", FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE}} {
		f := filepath.Join(d, "del_"+hn.name+".txt")
		must(os.WriteFile(f, []byte("D"), 0o644))
		th, err := openHandle(f, syscall.GENERIC_READ, hn.share, false)
		must(err)
		r, _ := os.OpenRoot(d)
		e1 := r.Remove(filepath.Base(f))
		_, serr := os.Lstat(f)
		r.Close()
		syscall.CloseHandle(th)
		_, serr2 := os.Lstat(f)
		fmt.Printf("combo Root.Remove holder=%-3s err=%s exists-while-held=%v exists-after-close=%v\n", hn.name, errno(e1), serr == nil, serr2 == nil)
	}
	// writer blocked by our share-R handle?
	f := filepath.Join(d, "w.txt")
	must(os.WriteFile(f, []byte("W"), 0o644))
	th, err := openHandle(f, syscall.GENERIC_READ, FILE_SHARE_READ|FILE_SHARE_DELETE, false)
	must(err)
	_, werr := os.OpenFile(f, os.O_WRONLY, 0)
	syscall.CloseHandle(th)
	fmt.Printf("combo external-write while held share=RD: %s\n", errno(werr))
	// OpenRoot on a file and on missing
	_, e1 := os.OpenRoot(f)
	_, e2 := os.OpenRoot(filepath.Join(d, "missing"))
	fmt.Printf("combo OpenRoot file=%s missing=%s\n", errno(e1), errno(e2))
}

func readShared(path string, share uint32) (string, error) {
	h, err := openHandle(path, syscall.GENERIC_READ, share, false)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(h)
	buf := make([]byte, 64)
	var n uint32
	err = syscall.ReadFile(h, buf, &n, nil)
	return string(buf[:n]), err
}

func subRace(work string) {
	const N = 1000
	type m2 struct {
		name string
		fn   func(d, t, p, b string) error
	}
	ms := []m2{
		{"ReplaceFileW+bak", func(d, t, p, b string) error {
			err := replaceFileBak(t, p, b)
			os.Remove(b)
			return err
		}},
		{"ReplaceFileW", func(d, t, p, b string) error { return replaceFile(t, p) }},
		{"Root.Rename", func(d, t, p, b string) error {
			r, err := os.OpenRoot(d)
			if err != nil {
				return err
			}
			defer r.Close()
			return r.Rename(filepath.Base(p), filepath.Base(t))
		}},
	}
	for _, rd := range []struct {
		name  string
		share uint32
	}{{"reader-RWD", FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE}, {"reader-RW", FILE_SHARE_READ | FILE_SHARE_WRITE}} {
		for _, m := range ms {
			d := filepath.Join(work, "race", m.name+"_"+rd.name)
			os.RemoveAll(d)
			must(os.MkdirAll(d, 0o755))
			t, p, b := filepath.Join(d, "t.txt"), filepath.Join(d, "t.tmp"), filepath.Join(d, "t.bak")
			must(os.WriteFile(t, []byte("V-0000"), 0o644))
			stop := make(chan struct{})
			done := make(chan [5]int)
			go func() {
				var c [5]int // reads ok, notfound, sharing/denied, other err, bad content
				for {
					select {
					case <-stop:
						done <- c
						return
					default:
					}
					s, err := readShared(t, rd.share)
					switch {
					case err == nil && len(s) == 6 && strings.HasPrefix(s, "V-"):
						c[0]++
					case err == nil:
						c[4]++
					case errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) || errors.Is(err, syscall.ERROR_PATH_NOT_FOUND):
						c[1]++
					case errors.Is(err, syscall.Errno(32)) || errors.Is(err, syscall.ERROR_ACCESS_DENIED):
						c[2]++
					default:
						c[3]++
					}
				}
			}()
			werr := map[string]int{}
			for i := 1; i <= N; i++ {
				must(os.WriteFile(p, []byte(fmt.Sprintf("V-%04d", i)), 0o644))
				err := m.fn(d, t, p, b)
				if err != nil {
					werr[errno(err)]++
					os.Remove(p)
				}
			}
			close(stop)
			c := <-done
			fmt.Printf("race %-16s %-10s writes=%d writer-errors=%v | reader ok=%d notfound=%d busy=%d other=%d badcontent=%d final=%s\n", m.name, rd.name, N, werr, c[0], c[1], c[2], c[3], c[4], content(t))
		}
	}
}

func subAttrCopy(work string) {
	d := filepath.Join(work, "attrcopy")
	os.RemoveAll(d)
	must(os.MkdirAll(d, 0o755))
	t, p := filepath.Join(d, "t.txt"), filepath.Join(d, "t.tmp")
	must(os.WriteFile(t, []byte("OLD"), 0o644))
	must(os.WriteFile(t+":zone", []byte("Z"), 0o644))
	must(setDACL(t, "D:P(A;;FA;;;WD)"))
	must(syscall.SetFileAttributes(u16(t), syscall.FILE_ATTRIBUTE_HIDDEN))
	fmt.Printf("attrcopy before target attrs=%s dacl=%s ads=%s\n", attrs(t), getDACL(t), content(t+":zone"))
	must(os.WriteFile(p, []byte("NEW"), 0o644))
	fmt.Printf("attrcopy temp-fresh attrs=%s dacl=%s\n", attrs(p), getDACL(p))
	a, _ := syscall.GetFileAttributes(u16(t))
	e1 := syscall.SetFileAttributes(u16(p), a&(syscall.FILE_ATTRIBUTE_HIDDEN|syscall.FILE_ATTRIBUTE_SYSTEM))
	e2 := setDACL(p, getDACL(t))
	z, e3 := os.ReadFile(t + ":zone")
	if e3 == nil {
		e3 = os.WriteFile(p+":zone", z, 0o644)
	}
	fmt.Printf("attrcopy copy attrs=%s dacl=%s ads=%s\n", errno(e1), errno(e2), errno(e3))
	r, err := os.OpenRoot(d)
	must(err)
	e4 := r.Rename("t.tmp", "t.txt")
	r.Close()
	fmt.Printf("attrcopy Root.Rename err=%s target=%s attrs=%s dacl=%s ads=%s tmp=%s\n", errno(e4), content(t), attrs(t), getDACL(t), content(t+":zone"), content(p))
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: probe <fs|replace|dirhold|root|paths|links|excl|lock> <workdir>")
		os.Exit(2)
	}
	arg := ""
	if len(os.Args) > 2 {
		arg = os.Args[2]
	}
	switch os.Args[1] {
	case "fs":
		subFS(arg)
	case "replace":
		subReplace(arg)
	case "dirhold":
		subDirHold(arg)
	case "root":
		subRoot(arg)
	case "paths":
		subPaths()
	case "links":
		subLinks(arg)
	case "excl":
		subExcl(arg)
	case "lock":
		subLock(arg)
	case "lockchild":
		subLockChild(arg)
	case "combo":
		subCombo(arg)
	case "race":
		subRace(arg)
	case "attrcopy":
		subAttrCopy(arg)
	case "direct":
		subDirect(arg)
	case "drace":
		subDirectRace(arg)
	case "stream":
		subStream(arg)
	case "vol":
		subVol(os.Args[2:])
	case "pin":
		subPin(arg)
	case "readlink":
		subReadlink(arg)
	case "all":
		subFS(arg)
		subPaths()
		subReplace(arg)
		subDirHold(arg)
		subRoot(arg)
		subLinks(arg)
		subExcl(arg)
		subLock(arg)
	}
}
