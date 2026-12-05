// Direct NT calls for 04 round 2. Windows only.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	ntdll                    = syscall.NewLazyDLL("ntdll.dll")
	pNtCreateFile            = ntdll.NewProc("NtCreateFile")
	pNtSetInformationFile    = ntdll.NewProc("NtSetInformationFile")
	pNtQueryVolumeInfo       = ntdll.NewProc("NtQueryVolumeInformationFile")
	pRtlNtStatusToDosError   = ntdll.NewProc("RtlNtStatusToDosErrorNoTeb")
	pGetVolumeInfoByHandle   = k32.NewProc("GetVolumeInformationByHandleW")
	pGetFileInfoByHandleEx   = k32.NewProc("GetFileInformationByHandleEx")
	pGetDriveTypeW           = k32.NewProc("GetDriveTypeW")
)

type unicodeString struct {
	Length        uint16
	MaximumLength uint16
	Buffer        *uint16
}

type objectAttributes struct {
	Length             uint32
	RootDirectory      syscall.Handle
	ObjectName         *unicodeString
	Attributes         uint32
	SecurityDescriptor uintptr
	SecurityQoS        uintptr
}

type ioStatusBlock struct {
	Status      uintptr
	Information uintptr
}

const (
	nDELETE                  = 0x10000
	nSYNCHRONIZE             = 0x100000
	nFILE_READ_DATA          = 0x1
	nFILE_WRITE_DATA         = 0x2
	nFILE_READ_ATTRIBUTES    = 0x80
	nGENERIC_READ            = 0x80000000
	nGENERIC_WRITE           = 0x40000000
	nFILE_OPEN               = 1
	nFILE_CREATE             = 2
	nFILE_NON_DIRECTORY_FILE = 0x40
	nFILE_SYNC_NONALERT      = 0x20
	nFILE_OPEN_REPARSE_POINT = 0x200000
	nOBJ_CASE_INSENSITIVE    = 0x40
	shareAll                 = FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE

	renReplace      = 0x1
	renPosix        = 0x2
	renIgnoreRO     = 0x40
	classRename     = 10
	classRenameEx   = 65
)

func st(r uintptr) string {
	if r == 0 {
		return "ok"
	}
	d, _, _ := pRtlNtStatusToDosError.Call(r)
	return fmt.Sprintf("0x%08X(dos=%d)", uint32(r), uint32(d))
}

func ntOpen(root syscall.Handle, name string, access, share, disp, opts uint32) (syscall.Handle, uintptr) {
	p, _ := syscall.UTF16FromString(name)
	us := unicodeString{Length: uint16((len(p) - 1) * 2), MaximumLength: uint16(len(p) * 2), Buffer: &p[0]}
	oa := objectAttributes{RootDirectory: root, ObjectName: &us, Attributes: nOBJ_CASE_INSENSITIVE}
	oa.Length = uint32(unsafe.Sizeof(oa))
	var h syscall.Handle
	var iosb ioStatusBlock
	r, _, _ := pNtCreateFile.Call(uintptr(unsafe.Pointer(&h)), uintptr(access|nSYNCHRONIZE),
		uintptr(unsafe.Pointer(&oa)), uintptr(unsafe.Pointer(&iosb)), 0, 0,
		uintptr(share), uintptr(disp), uintptr(opts|nFILE_SYNC_NONALERT), 0, 0)
	runtime.KeepAlive(p)
	return h, r
}

func ntRename(src, dir syscall.Handle, newName string, flags uint32, class uint32) uintptr {
	p, _ := syscall.UTF16FromString(newName)
	n := len(p) - 1
	buf := make([]byte, 24+n*2)
	*(*uint32)(unsafe.Pointer(&buf[0])) = flags
	*(*uintptr)(unsafe.Pointer(&buf[8])) = uintptr(dir)
	*(*uint32)(unsafe.Pointer(&buf[16])) = uint32(n * 2)
	for i := 0; i < n; i++ {
		*(*uint16)(unsafe.Pointer(&buf[20+i*2])) = p[i]
	}
	var iosb ioStatusBlock
	r, _, _ := pNtSetInformationFile.Call(uintptr(src), uintptr(unsafe.Pointer(&iosb)),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(class))
	runtime.KeepAlive(buf)
	return r
}

func handleID(h syscall.Handle) string {
	var fi syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &fi); err != nil {
		return "id-err"
	}
	return fmt.Sprintf("%08x-%08x%08x", fi.VolumeSerialNumber, fi.FileIndexHigh, fi.FileIndexLow)
}

func handlePath(h syscall.Handle) string {
	buf := make([]uint16, 1024)
	r1, _, e := pGetFinalPath.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if r1 == 0 {
		return "final-err:" + errno(e)
	}
	return syscall.UTF16ToString(buf[:r1])
}

// parentHandle gets the parent directory handle the way the design says:
// os.Root for the root, a sub-Root for the parent, then the parent opened as a file.
func parentHandle(work, sub string) (*os.Root, *os.Root, *os.File, syscall.Handle, error) {
	r, err := os.OpenRoot(work)
	if err != nil {
		return nil, nil, nil, 0, err
	}
	s, err := r.OpenRoot(sub)
	if err != nil {
		r.Close()
		return nil, nil, nil, 0, err
	}
	f, err := s.Open(".")
	if err != nil {
		s.Close()
		r.Close()
		return nil, nil, nil, 0, err
	}
	return r, s, f, syscall.Handle(f.Fd()), nil
}

func subDirect(work string) {
	base := filepath.Join(work, "direct")
	os.RemoveAll(base)
	must(os.MkdirAll(filepath.Join(base, "p"), 0o755))
	r, s, f, dh, err := parentHandle(base, "p")
	fmt.Printf("direct handle-from-os.Root err=%s path=%s\n", errno(err), handlePath(dh))
	if err != nil {
		return
	}
	// pin check: rename the parent dir by path while the Root handles are open
	e1 := os.Rename(filepath.Join(base, "p"), filepath.Join(base, "p2"))
	fmt.Printf("direct pin rename-parent-by-path-while-held=%s\n", errno(e1))
	if e1 == nil {
		os.Rename(filepath.Join(base, "p2"), filepath.Join(base, "p"))
	}
	d := filepath.Join(base, "p")
	holders := []struct {
		name  string
		share uint32
		acc   uint32
	}{
		{"none", 0, 0},
		{"R", FILE_SHARE_READ, syscall.GENERIC_READ},
		{"RW", FILE_SHARE_READ | FILE_SHARE_WRITE, syscall.GENERIC_READ},
		{"RD", FILE_SHARE_READ | FILE_SHARE_DELETE, syscall.GENERIC_READ},
		{"RWD", shareAll, syscall.GENERIC_READ},
		{"readonly", 0, 0},
	}
	type variant struct {
		name  string
		flags uint32
		class uint32
		exist bool
	}
	vs := []variant{
		{"Ex-replace-posix", renReplace | renPosix, classRenameEx, true},
		{"Ex-replace-posix-ignoreRO", renReplace | renPosix | renIgnoreRO, classRenameEx, true},
		{"Ex-noreplace-posix", renPosix, classRenameEx, true},
		{"Ex-noreplace-0", 0, classRenameEx, true},
		{"legacy-noreplace", 0, classRename, true},
		{"Ex-noreplace-posix-new", renPosix, classRenameEx, false},
		{"legacy-noreplace-new", 0, classRename, false},
	}
	for _, v := range vs {
		for _, h := range holders {
			if !v.exist && h.name != "none" {
				continue
			}
			t := filepath.Join(d, "t.txt")
			p := filepath.Join(d, "t.tmp")
			syscall.SetFileAttributes(u16(t), syscall.FILE_ATTRIBUTE_NORMAL)
			os.Remove(t)
			os.Remove(p)
			if v.exist {
				must(os.WriteFile(t, []byte("OLD"), 0o644))
			}
			must(os.WriteFile(p, []byte("NEW"), 0o644))
			idT, idP := fileID(t), fileID(p)
			var hd syscall.Handle = syscall.InvalidHandle
			if h.name == "readonly" {
				must(syscall.SetFileAttributes(u16(t), syscall.FILE_ATTRIBUTE_READONLY))
			} else if h.name != "none" {
				hd, err = openHandle(t, h.acc, h.share, false)
				must(err)
			}
			sh, so := ntOpen(dh, "t.tmp", nDELETE|nFILE_READ_ATTRIBUTES, shareAll, nFILE_OPEN, nFILE_NON_DIRECTORY_FILE|nFILE_OPEN_REPARSE_POINT)
			res := "src-open-" + st(so)
			if so == 0 {
				res = st(ntRename(sh, dh, "t.txt", v.flags, v.class))
				syscall.CloseHandle(sh)
			}
			during := fmt.Sprintf("t=%s tmp=%s", content(t), content(p))
			if hd != syscall.InvalidHandle {
				syscall.CloseHandle(hd)
			}
			idA := fileID(t)
			which := "other"
			if idA == idT {
				which = "orig-id"
			} else if idA == idP {
				which = "tmp-id"
			}
			fmt.Printf("direct %-26s holder=%-8s status=%s | while-held %s | after t=%s tmp=%s id=%s attrs=%s\n",
				v.name, h.name, res, during, content(t), content(p), which, attrs(t))
		}
	}
	// exclusive create relative to the parent handle
	os.Remove(filepath.Join(d, "x.tmp"))
	h1, s1 := ntOpen(dh, "x.tmp", nGENERIC_WRITE|nDELETE, FILE_SHARE_READ, nFILE_CREATE, nFILE_NON_DIRECTORY_FILE)
	_, s2 := ntOpen(dh, "x.tmp", nGENERIC_WRITE|nDELETE, FILE_SHARE_READ, nFILE_CREATE, nFILE_NON_DIRECTORY_FILE)
	fmt.Printf("direct create-excl first=%s second=%s\n", st(s1), st(s2))
	if s1 == 0 {
		syscall.CloseHandle(h1)
	}
	runtime.KeepAlive(f)
	f.Close()
	s.Close()
	r.Close()
}

func subDirectRace(work string) {
	const N = 1000
	base := filepath.Join(work, "drace")
	for _, rd := range []struct {
		name  string
		share uint32
	}{{"reader-RWD", shareAll}, {"reader-RW", FILE_SHARE_READ | FILE_SHARE_WRITE}} {
		for _, mode := range []string{"replace", "noreplace"} {
			sub := mode + "_" + rd.name
			os.RemoveAll(filepath.Join(base, sub))
			must(os.MkdirAll(filepath.Join(base, sub), 0o755))
			r, s, f, dh, err := parentHandle(base, sub)
			must(err)
			d := filepath.Join(base, sub)
			t, p := filepath.Join(d, "t.txt"), filepath.Join(d, "t.tmp")
			must(os.WriteFile(t, []byte("V-0000"), 0o644))
			stop := make(chan struct{})
			done := make(chan [5]int)
			go func() {
				var c [5]int
				for {
					select {
					case <-stop:
						done <- c
						return
					default:
					}
					v, err := readShared(t, rd.share)
					switch {
					case err == nil && len(v) == 6 && strings.HasPrefix(v, "V-"):
						c[0]++
					case err == nil:
						c[4]++
					case err == syscall.ERROR_FILE_NOT_FOUND || err == syscall.ERROR_PATH_NOT_FOUND:
						c[1]++
					case err == syscall.Errno(32) || err == syscall.ERROR_ACCESS_DENIED:
						c[2]++
					default:
						c[3]++
					}
				}
			}()
			werr := map[string]int{}
			delErr := map[string]int{}
			for i := 1; i <= N; i++ {
				must(os.WriteFile(p, []byte(fmt.Sprintf("V-%04d", i)), 0o644))
				if mode == "noreplace" {
					// remove the current name first, by handle, so the no-replace rename creates it
					th, so := ntOpen(dh, "t.txt", nDELETE, shareAll, nFILE_OPEN, nFILE_NON_DIRECTORY_FILE|nFILE_OPEN_REPARSE_POINT)
					if so == 0 {
						if e := os.Remove(t); e != nil {
							delErr[errno(e)]++
						}
						syscall.CloseHandle(th)
					} else {
						delErr["open-"+st(so)]++
					}
				}
				sh, so := ntOpen(dh, "t.tmp", nDELETE|nFILE_READ_ATTRIBUTES, shareAll, nFILE_OPEN, nFILE_NON_DIRECTORY_FILE|nFILE_OPEN_REPARSE_POINT)
				if so != 0 {
					werr["src-"+st(so)]++
					continue
				}
				flags := uint32(renReplace | renPosix)
				if mode == "noreplace" {
					flags = renPosix
				}
				rs := ntRename(sh, dh, "t.txt", flags, classRenameEx)
				syscall.CloseHandle(sh)
				if rs != 0 {
					werr[st(rs)]++
					os.Remove(p)
				}
			}
			close(stop)
			c := <-done
			fmt.Printf("drace %-9s %-10s writes=%d writer-status=%v delete-errs=%v | reader ok=%d notfound=%d busy=%d other=%d badcontent=%d final=%s\n",
				mode, rd.name, N, werr, delErr, c[0], c[1], c[2], c[3], c[4], content(t))
			runtime.KeepAlive(f)
			f.Close()
			s.Close()
			r.Close()
		}
	}
}

func subStream(work string) {
	base := filepath.Join(work, "stream")
	os.RemoveAll(base)
	must(os.MkdirAll(filepath.Join(base, "p"), 0o755))
	d := filepath.Join(base, "p")
	t := filepath.Join(d, "t.txt")
	must(os.WriteFile(t, []byte("OLD"), 0o644))
	must(os.WriteFile(t+":zone", []byte("ZZ"), 0o644))
	r, s, f, dh, err := parentHandle(base, "p")
	must(err)
	h1, s1 := ntOpen(dh, "t.txt:zone", nFILE_READ_DATA, shareAll, nFILE_OPEN, nFILE_NON_DIRECTORY_FILE)
	got1 := ""
	if s1 == 0 {
		buf := make([]byte, 16)
		var n uint32
		syscall.ReadFile(h1, buf, &n, nil)
		got1 = string(buf[:n])
		syscall.CloseHandle(h1)
	}
	fmt.Printf("stream open-relative-to-dir name=t.txt:zone status=%s data=%q\n", st(s1), got1)
	fh, sf := ntOpen(dh, "t.txt", nFILE_READ_DATA|nFILE_READ_ATTRIBUTES, shareAll, nFILE_OPEN, nFILE_NON_DIRECTORY_FILE|nFILE_OPEN_REPARSE_POINT)
	fmt.Printf("stream open-file status=%s\n", st(sf))
	h2, s2 := ntOpen(fh, ":zone", nFILE_READ_DATA, shareAll, nFILE_OPEN, nFILE_NON_DIRECTORY_FILE)
	got2 := ""
	if s2 == 0 {
		buf := make([]byte, 16)
		var n uint32
		syscall.ReadFile(h2, buf, &n, nil)
		got2 = string(buf[:n])
		syscall.CloseHandle(h2)
	}
	fmt.Printf("stream open-relative-to-file name=:zone status=%s data=%q\n", st(s2), got2)
	// list streams by handle (FileStreamInfo = 7)
	buf := make([]byte, 4096)
	r1, _, e := pGetFileInfoByHandleEx.Call(uintptr(fh), 7, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	var names []string
	if r1 != 0 {
		off := 0
		for {
			next := *(*uint32)(unsafe.Pointer(&buf[off]))
			nl := *(*uint32)(unsafe.Pointer(&buf[off+4]))
			sz := *(*int64)(unsafe.Pointer(&buf[off+8]))
			nm := unsafe.Slice((*uint16)(unsafe.Pointer(&buf[off+24])), nl/2)
			names = append(names, fmt.Sprintf("%s(%d)", syscall.UTF16ToString(nm), sz))
			if next == 0 {
				break
			}
			off += int(next)
		}
	}
	fmt.Printf("stream list-by-handle ok=%v err=%s streams=%v\n", r1 != 0, errno(e), names)
	// create a stream on a temp file relative to the temp handle
	th, ts := ntOpen(dh, "t.tmp", nGENERIC_WRITE|nDELETE, shareAll, nFILE_CREATE, nFILE_NON_DIRECTORY_FILE)
	fmt.Printf("stream create-temp status=%s\n", st(ts))
	if ts == 0 {
		zh, zs := ntOpen(th, ":zone", nGENERIC_WRITE, shareAll, nFILE_CREATE, nFILE_NON_DIRECTORY_FILE)
		var n uint32
		var we error
		if zs == 0 {
			we = syscall.WriteFile(zh, []byte("ZZ"), &n, nil)
			syscall.CloseHandle(zh)
		}
		fmt.Printf("stream create-stream-relative-to-temp status=%s write=%s readback=%q\n", st(zs), errno(we), content(filepath.Join(d, "t.tmp")+":zone"))
		syscall.CloseHandle(th)
	}
	if sf == 0 {
		syscall.CloseHandle(fh)
	}
	runtime.KeepAlive(f)
	f.Close()
	s.Close()
	r.Close()
}

func subVol(paths []string) {
	for _, p := range paths {
		h, err := openHandle(p, 0, shareAll, true)
		if err != nil {
			fmt.Printf("vol %-30s open=%s\n", p, errno(err))
			continue
		}
		name := make([]uint16, 64)
		var serial, maxlen, flags uint32
		r1, _, e := pGetVolumeInfoByHandle.Call(uintptr(h), 0, 0, uintptr(unsafe.Pointer(&serial)), uintptr(unsafe.Pointer(&maxlen)), uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
		fs := "err:" + errno(e)
		if r1 != 0 {
			fs = syscall.UTF16ToString(name)
		}
		var dev [2]uint32
		var iosb ioStatusBlock
		rs, _, _ := pNtQueryVolumeInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&iosb)), uintptr(unsafe.Pointer(&dev[0])), 8, 4)
		vol := filepath.VolumeName(p) + `\`
		dt, _, _ := pGetDriveTypeW.Call(uintptr(unsafe.Pointer(u16(vol))))
		fmt.Printf("vol %-30s fs=%s flags=0x%x devquery=%s devtype=0x%x characteristics=0x%x remote=%v drivetype=%d\n",
			p, fs, flags, st(rs), dev[0], dev[1], dev[1]&0x10 != 0, dt)
		syscall.CloseHandle(h)
	}
}

func subReadlink(work string) {
	base := filepath.Join(work, "rl")
	os.RemoveAll(base)
	must(os.MkdirAll(filepath.Join(base, "inner"), 0o755))
	must(os.WriteFile(filepath.Join(base, "inner", "a.txt"), []byte("A"), 0o644))
	fmt.Printf("readlink mk junction=%s\n", errno(mklinkJ(filepath.Join(base, "j"), filepath.Join(base, "inner"))))
	fmt.Printf("readlink mk abs-symlink=%s\n", errno(os.Symlink(filepath.Join(base, "inner", "a.txt"), filepath.Join(base, "labs.txt"))))
	fmt.Printf("readlink mk rel-symlink=%s\n", errno(os.Symlink(`inner\a.txt`, filepath.Join(base, "lrel.txt"))))
	for _, n := range []string{"j", "labs.txt", "lrel.txt", "inner"} {
		full := filepath.Join(base, n)
		v, err := os.Readlink(full)
		fi, lerr := os.Lstat(full)
		mode := "?"
		if lerr == nil {
			mode = fi.Mode().String()
		}
		h, he := ntOpen(0, `\??\`+full, nFILE_READ_ATTRIBUTES, shareAll, nFILE_OPEN, nFILE_OPEN_REPARSE_POINT)
		tag := "open-" + st(he)
		if he == 0 {
			var ti [2]uint32 // FileAttributes, ReparseTag
			r1, _, e := pGetFileInfoByHandleEx.Call(uintptr(h), 9, uintptr(unsafe.Pointer(&ti[0])), 8)
			if r1 != 0 {
				tag = fmt.Sprintf("attrs=0x%x tag=0x%08X", ti[0], ti[1])
			} else {
				tag = "taginfo-err:" + errno(e)
			}
			syscall.CloseHandle(h)
		}
		fmt.Printf("readlink %-9s os.Readlink=%q err=%s lstat=%s %s\n", n, v, errno(err), mode, tag)
	}
}

var pReOpenFile = k32.NewProc("ReOpenFile")

func subPin(work string) {
	base := filepath.Join(work, "pin")
	os.RemoveAll(base)
	must(os.MkdirAll(filepath.Join(base, "g", "p"), 0o755))
	must(os.WriteFile(filepath.Join(base, "g", "p", "a.txt"), []byte("A"), 0o644))
	r, s, f, dh, err := parentHandle(base, filepath.Join("g", "p"))
	must(err)
	pin, ps := ntOpen(dh, "", nFILE_READ_DATA|nFILE_READ_ATTRIBUTES|0x20, FILE_SHARE_READ|FILE_SHARE_WRITE, nFILE_OPEN, 0x1)
	fmt.Printf("pin reopen-empty-name-no-share-delete status=%s same-id=%v path=%s\n", st(ps), handleID(pin) == handleID(dh), handlePath(pin))
	e1 := os.Rename(filepath.Join(base, "g", "p"), filepath.Join(base, "g", "p2"))
	e2 := os.Rename(filepath.Join(base, "g"), filepath.Join(base, "g2"))
	fmt.Printf("pin rename-parent=%s rename-grandparent=%s\n", errno(e1), errno(e2))
	sh, so := ntOpen(pin, "a.txt", nDELETE|nFILE_READ_ATTRIBUTES, shareAll, nFILE_OPEN, nFILE_NON_DIRECTORY_FILE|nFILE_OPEN_REPARSE_POINT)
	rs := uintptr(1)
	if so == 0 {
		rs = ntRename(sh, pin, "b.txt", renPosix, classRenameEx)
		syscall.CloseHandle(sh)
	}
	th, ts := ntOpen(pin, "c.tmp", nGENERIC_WRITE|nDELETE, FILE_SHARE_READ, nFILE_CREATE, nFILE_NON_DIRECTORY_FILE)
	if ts == 0 {
		syscall.CloseHandle(th)
	}
	fmt.Printf("pin inside rename-open=%s rename=%s create=%s list=[%s]\n", st(so), st(rs), st(ts), listDir(filepath.Join(base, "g", "p")))
	syscall.CloseHandle(pin)
	e3 := os.Rename(filepath.Join(base, "g", "p"), filepath.Join(base, "g", "p2"))
	fmt.Printf("pin after-close-of-pin rename-parent-with-go-root-handles-open=%s\n", errno(e3))
	runtime.KeepAlive(f)
	f.Close()
	s.Close()
	r.Close()
}
