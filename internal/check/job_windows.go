package check

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type processGroup struct{ handle windows.Handle }

func startGroup(cmd *exec.Cmd) (processGroup, error) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_SUSPENDED | windows.CREATE_NO_WINDOW
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return processGroup{}, err
	}
	fail := func(err error) (processGroup, error) {
		windows.CloseHandle(job)
		return processGroup{}, err
	}
	var rules windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	rules.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&rules)), uint32(unsafe.Sizeof(rules))); err != nil {
		return fail(err)
	}
	if err := cmd.Start(); err != nil {
		return fail(err)
	}
	pid := uint32(cmd.Process.Pid)
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, pid)
	if err == nil {
		err = windows.AssignProcessToJobObject(job, process)
		windows.CloseHandle(process)
	}
	if err != nil {
		cmd.Process.Kill()
		cmd.Wait()
		return fail(err)
	}
	if err := resume(pid); err != nil {
		windows.TerminateJobObject(job, 1)
		cmd.Wait()
		return fail(err)
	}
	return processGroup{job}, nil
}

func resume(pid uint32) error {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(snap)
	var info windows.ThreadEntry32
	info.Size = uint32(unsafe.Sizeof(info))
	err = windows.Thread32First(snap, &info)
	for err == nil {
		if info.OwnerProcessID == pid {
			thread, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, info.ThreadID)
			if err != nil {
				return err
			}
			_, err = windows.ResumeThread(thread)
			windows.CloseHandle(thread)
			return err
		}
		info.Size = uint32(unsafe.Sizeof(info))
		err = windows.Thread32Next(snap, &info)
	}
	if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return errors.New("checker thread not found")
	}
	return err
}

func (g processGroup) terminate() { windows.TerminateJobObject(g.handle, 1) }

func (g processGroup) close() {
	defer windows.CloseHandle(g.handle)
	type accounting struct {
		times                             [4]int64
		faults, total, active, terminated uint32
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		var current accounting
		err := windows.QueryInformationJobObject(g.handle, windows.JobObjectBasicAccountingInformation,
			uintptr(unsafe.Pointer(&current)), uint32(unsafe.Sizeof(current)), nil)
		if err != nil || current.active == 0 || time.Now().After(deadline) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}
