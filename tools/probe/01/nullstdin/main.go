package main

import (
	"fmt"
	"os"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// Launch child with STARTF_USESTDHANDLES and a chosen stdin handle value.
func main() {
	child := os.Args[1]
	mode := os.Args[2] // "null" -> 0, "invalid" -> INVALID_HANDLE_VALUE
	out, err := os.Create(os.Args[3])
	if err != nil {
		panic(err)
	}
	oh := syscall.Handle(out.Fd())
	if err := syscall.SetHandleInformation(oh, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); err != nil {
		panic(err)
	}
	var in syscall.Handle
	if mode == "invalid" {
		in = syscall.InvalidHandle
	}
	var flags uint32 = 0x08000000
	if len(os.Args) > 4 && os.Args[4] == "detached" {
		flags = 0x00000008
	}
	si := new(syscall.StartupInfo)
	si.Cb = uint32(unsafe.Sizeof(*si))
	si.Flags = syscall.STARTF_USESTDHANDLES
	si.StdInput = in
	si.StdOutput = oh
	si.StdErr = oh
	pi := new(syscall.ProcessInformation)
	argv, _ := syscall.UTF16PtrFromString(`"` + child + `"`)
	env := "PROBE_MODE=stdin\x00SystemRoot=" + os.Getenv("SystemRoot") + "\x00\x00"
	envp := utf16.Encode([]rune(env))
	if err := syscall.CreateProcess(nil, argv, nil, nil, true, syscall.CREATE_UNICODE_ENVIRONMENT|flags, &envp[0], nil, si, pi); err != nil {
		panic(err)
	}
	syscall.WaitForSingleObject(pi.Process, syscall.INFINITE)
	var code uint32
	syscall.GetExitCodeProcess(pi.Process, &code)
	fmt.Println("exit", code)
}
