package check

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	"myedit/internal/fault"
)

const pipeGrace = 2 * time.Second

func execute(cmd *exec.Cmd, ts bool, timeout time.Duration, inj *fault.Injector) execution {
	var output execution
	stdout, outPipe, err := os.Pipe()
	if err != nil {
		return output
	}
	defer stdout.Close()
	defer outPipe.Close()
	stderr, errPipe, err := os.Pipe()
	if err != nil {
		return output
	}
	defer stderr.Close()
	defer errPipe.Close()
	cmd.Stdout, cmd.Stderr = outPipe, errPipe
	group, err := startGroup(cmd)
	if err != nil {
		return output
	}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	defer func() {
		group.terminate()
		group.close()
	}()
	output.started = true
	outPipe.Close()
	errPipe.Close()

	var frozen atomic.Bool
	out := make(chan streamResult, 1)
	errs := make(chan streamResult, 1)
	go readOutput(stdout, out, ts, &frozen, inj)
	go readOutput(stderr, errs, ts, &frozen, inj)

	wait := make(chan any, 1)
	go func() {
		defer func() { wait <- recover() }()
		cmd.Wait()
	}()

	processDone := false
	for !processDone && !output.timeout && output.out.panicValue == nil && output.err.panicValue == nil {
		select {
		case value := <-wait:
			output.abnormal = value != nil
			processDone = true
		case <-deadline.C:
			select {
			case value := <-wait:
				output.abnormal = value != nil
				processDone = true
			default:
				output.timeout = true
			}
		case result := <-out:
			output.out = result
			out = nil
		case result := <-errs:
			output.err = result
			errs = nil
		}
	}

	if !processDone {
		frozen.Store(true)
		group.terminate()
		select {
		case value := <-wait:
			output.abnormal = value != nil
			processDone = true
		case <-time.After(pipeGrace):
			output.abnormal = true
		}
	}
	if processDone && cmd.ProcessState != nil {
		output.exit = cmd.ProcessState.ExitCode()
		output.abnormal = output.abnormal || abnormalExit(cmd.ProcessState)
	}
	grace := time.NewTimer(pipeGrace)
	defer grace.Stop()
	for out != nil || errs != nil {
		select {
		case result := <-out:
			output.out = result
			out = nil
			if result.panicValue != nil {
				group.terminate()
			}
		case result := <-errs:
			output.err = result
			errs = nil
			if result.panicValue != nil {
				group.terminate()
			}
		case <-grace.C:
			frozen.Store(true)
			group.terminate()
			if out != nil {
				stdout.Close()
				output.out = <-out
				output.out.readFailed = true
			}
			if errs != nil {
				stderr.Close()
				output.err = <-errs
				output.err.readFailed = true
			}
			return output
		}
	}
	return output
}

func readOutput(file *os.File, result chan<- streamResult, ts bool, frozen *atomic.Bool, injector *fault.Injector) {
	var s streamResult
	defer func() {
		s.panicValue = recover()
		result <- s
	}()
	if injector.Hit("check.reader", "before") != nil {
		s.readFailed = true
		return
	}
	read := bufio.NewReader(file)
	var line []byte
	length := 0
	for {
		piece, err := read.ReadSlice('\n')
		length += len(piece)
		if keep := min(len(piece), captureLimit-len(line)); keep > 0 {
			line = append(line, piece[:keep]...)
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case err == nil || errors.Is(err, io.EOF):
			if length > 0 && !frozen.Load() {
				s.add(line, length, ts)
			}
			line = line[:0]
			length = 0
		default:
			s.readFailed = true
			return
		}
		if err != nil {
			return
		}
	}
}
