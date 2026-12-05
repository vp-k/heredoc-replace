//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	k32                       = syscall.NewLazyDLL("kernel32.dll")
	pCreateJobObjectW         = k32.NewProc("CreateJobObjectW")
	pSetInformationJobObject  = k32.NewProc("SetInformationJobObject")
	pAssignProcessToJobObject = k32.NewProc("AssignProcessToJobObject")
	pTerminateJobObject       = k32.NewProc("TerminateJobObject")
	pOpenProcess              = k32.NewProc("OpenProcess")
	pGetExitCodeProcess       = k32.NewProc("GetExitCodeProcess")
	pCreateToolhelp32Snapshot = k32.NewProc("CreateToolhelp32Snapshot")
	pThread32First            = k32.NewProc("Thread32First")
	pThread32Next             = k32.NewProc("Thread32Next")
	pOpenThread               = k32.NewProc("OpenThread")
	pResumeThread             = k32.NewProc("ResumeThread")
)

type basicLimit struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type ioCounters struct {
	ReadOps, WriteOps, OtherOps, ReadBytes, WriteBytes, OtherBytes uint64
}

type extLimit struct {
	Basic                 basicLimit
	Io                    ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

type threadEntry32 struct {
	Size, Usage, ThreadID, OwnerProcessID uint32
	BasePri, DeltaPri                     int32
	Flags                                 uint32
}

// startInJob starts cmd suspended, puts it in a kill-on-close job, then resumes it.
func startInJob(cmd *exec.Cmd) (syscall.Handle, error) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= 0x00000004 // CREATE_SUSPENDED
	h, _, e := pCreateJobObjectW.Call(0, 0)
	if h == 0 {
		return 0, e
	}
	job := syscall.Handle(h)
	var info extLimit
	info.Basic.LimitFlags = 0x2000 // JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if r, _, e := pSetInformationJobObject.Call(h, 9, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info)); r == 0 {
		syscall.CloseHandle(job)
		return 0, fmt.Errorf("SetInformationJobObject: %v", e)
	}
	if err := cmd.Start(); err != nil {
		syscall.CloseHandle(job)
		return 0, err
	}
	pid := uint32(cmd.Process.Pid)
	ph, _, e := pOpenProcess.Call(0x0100|0x0001, 0, uintptr(pid)) // SET_QUOTA | TERMINATE
	if ph == 0 {
		cmd.Process.Kill()
		return job, fmt.Errorf("OpenProcess: %v", e)
	}
	r, _, e := pAssignProcessToJobObject.Call(h, ph)
	syscall.CloseHandle(syscall.Handle(ph))
	if r == 0 {
		cmd.Process.Kill()
		return job, fmt.Errorf("AssignProcessToJobObject: %v", e)
	}
	resumeThreads(pid)
	return job, nil
}

func resumeThreads(pid uint32) {
	snap, _, _ := pCreateToolhelp32Snapshot.Call(0x4, 0) // TH32CS_SNAPTHREAD
	if snap == uintptr(syscall.InvalidHandle) {
		return
	}
	defer syscall.CloseHandle(syscall.Handle(snap))
	var te threadEntry32
	te.Size = uint32(unsafe.Sizeof(te))
	r, _, _ := pThread32First.Call(snap, uintptr(unsafe.Pointer(&te)))
	for r != 0 {
		if te.OwnerProcessID == pid {
			th, _, _ := pOpenThread.Call(0x2, 0, uintptr(te.ThreadID)) // THREAD_SUSPEND_RESUME
			if th != 0 {
				pResumeThread.Call(th)
				syscall.CloseHandle(syscall.Handle(th))
			}
		}
		te.Size = uint32(unsafe.Sizeof(te))
		r, _, _ = pThread32Next.Call(snap, uintptr(unsafe.Pointer(&te)))
	}
}

func terminateJob(job syscall.Handle) error {
	if r, _, e := pTerminateJobObject.Call(uintptr(job), 1); r == 0 {
		return e
	}
	return nil
}

func closeJob(job syscall.Handle) { syscall.CloseHandle(job) }

// aliveCmd reads PIDs from a file and prints whether each one still runs.
func aliveCmd(a []string) {
	b, err := os.ReadFile(a[0])
	if err != nil {
		fmt.Println("pidfile:", err)
		return
	}
	for _, f := range strings.Fields(string(b)) {
		pid, _ := strconv.Atoi(f)
		h, _, _ := pOpenProcess.Call(0x1000, 0, uintptr(pid)) // QUERY_LIMITED_INFORMATION
		if h == 0 {
			fmt.Printf("pid %d gone\n", pid)
			continue
		}
		var code uint32
		pGetExitCodeProcess.Call(h, uintptr(unsafe.Pointer(&code)))
		syscall.CloseHandle(syscall.Handle(h))
		if code == 259 {
			fmt.Printf("pid %d ALIVE\n", pid)
		} else {
			fmt.Printf("pid %d exited %d\n", pid, code)
		}
	}
}

func setCmdline(cmd *exec.Cmd, line string) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CmdLine = line
}
