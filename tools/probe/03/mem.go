//go:build windows

package main

import (
	"bytes"
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type pmc struct {
	cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

func peak() (ws, commit float64) {
	var c pmc
	c.cb = uint32(unsafe.Sizeof(c))
	h, _ := syscall.GetCurrentProcess()
	p := syscall.NewLazyDLL("psapi.dll").NewProc("GetProcessMemoryInfo")
	r, _, e := p.Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.cb))
	if r == 0 {
		panic(e)
	}
	return float64(c.PeakWorkingSetSize) / (1 << 20), float64(c.PeakPagefileUsage) / (1 << 20)
}

func bigCRLF(n int) []byte {
	var buf bytes.Buffer
	for i := 0; i < n; i++ {
		fmt.Fprintf(&buf, "line %07d some ordinary source text\r\n", i)
	}
	return buf.Bytes()
}

// memcase runs one case per process so the OS peak belongs to that case alone.
func memcase(name string) {
	var in, outN int
	t := time.Now()
	switch name {
	case "base":
	case "replace40":
		big := bigCRLF(1000000)
		in = len(big)
		out, err := Replace(big, []Block{
			{Anchor: L("line 0000001 some ordinary source text"), Repl: L("changed first", "added")},
			{Anchor: L("line 0999998 some ordinary source text", "line 0999999 some ordinary source text"), Repl: L("changed last")},
		})
		if err != nil {
			panic(err.Code)
		}
		c := Count(big, out, CAP)
		outN = len(out)
		fmt.Printf("   removed=%d added=%d exact=%v\n", c.Removed, c.Added, c.Exact)
	case "overwrite40":
		big := bigCRLF(1000000)
		in = len(big)
		body := contents(Parse(big).Lines)
		body[500000] = []byte("changed middle")
		out, err := Overwrite(big, body, true)
		if err != nil {
			panic(err.Code)
		}
		c := Count(big, out, CAP)
		outN = len(out)
		fmt.Printf("   removed=%d added=%d exact=%v same-size=%v\n", c.Removed, c.Added, c.Exact, len(out) == len(big)-24)
	case "overwrite40shuffled":
		big := bigCRLF(1000000)
		in = len(big)
		body := contents(Parse(big).Lines)
		for i := 0; i+1 < len(body); i += 2 {
			body[i], body[i+1] = body[i+1], body[i]
		}
		out, err := Overwrite(big, body, true)
		if err != nil {
			panic(err.Code)
		}
		c := Count(big, out, CAP)
		outN = len(out)
		fmt.Printf("   removed=%d added=%d exact=%v\n", c.Removed, c.Added, c.Exact)
	case "longline50":
		long := append(bytes.Repeat([]byte("y"), 50<<20), []byte("\ntail\n")...)
		in = len(long)
		out, err := Replace(long, []Block{{Anchor: L("tail"), Repl: L("TAIL")}})
		if err != nil {
			panic(err.Code)
		}
		c := Count(long, out, CAP)
		outN = len(out)
		fmt.Printf("   removed=%d added=%d exact=%v\n", c.Removed, c.Added, c.Exact)
	case "longanchor50":
		line := bytes.Repeat([]byte("y"), 50<<20)
		long := append(append([]byte{}, line...), []byte("\ntail\n")...)
		in = len(long)
		out, err := Replace(long, []Block{{Anchor: [][]byte{line}, Repl: L("z")}})
		if err != nil {
			panic(err.Code)
		}
		c := Count(long, out, CAP)
		outN = len(out)
		fmt.Printf("   removed=%d added=%d exact=%v\n", c.Removed, c.Added, c.Exact)
	case "blocks1000":
		big := bigCRLF(1000000)
		in = len(big)
		var bl []Block
		for i := 0; i < 1000; i++ {
			bl = append(bl, Block{Anchor: L(fmt.Sprintf("line %07d some ordinary source text", i*1000+500)), Repl: L(fmt.Sprintf("edited %d", i))})
		}
		out, err := Replace(big, bl)
		if err != nil {
			panic(err.Code)
		}
		c := Count(big, out, CAP)
		outN = len(out)
		fmt.Printf("   removed=%d added=%d exact=%v\n", c.Removed, c.Added, c.Exact)
	case "pair2000":
		// Pair middle table at the cap edge: 2000 x 2000 cells, all lines shared.
		var a, b strings.Builder
		for i := 0; i < 2000; i++ {
			fmt.Fprintf(&a, "r%d\n", i)
			fmt.Fprintf(&b, "r%d\n", (i*7)%2000)
		}
		A, B := []byte(a.String()), []byte(b.String())
		in = len(A)
		out, err := Overwrite(A, contents(Parse(B).Lines), true)
		if err != nil {
			panic(err.Code)
		}
		outN = len(out)
		fmt.Printf("   pairs=%d\n", countPairs(contents(Parse(A).Lines), contents(Parse(B).Lines)))
	case "short1m":
		// Line cap edge with short lines: 1,000,000 lines of 7 bytes, adjacent swaps.
		var a bytes.Buffer
		for i := 0; i < 1000000; i++ {
			fmt.Fprintf(&a, "%06d\n", i)
		}
		big := a.Bytes()
		in = len(big)
		body := contents(Parse(big).Lines)
		for i := 0; i+1 < len(body); i += 2 {
			body[i], body[i+1] = body[i+1], body[i]
		}
		out, err := Overwrite(big, body, true)
		if err != nil {
			panic(err.Code)
		}
		c := Count(big, out, CAP)
		outN = len(out)
		fmt.Printf("   removed=%d added=%d exact=%v\n", c.Removed, c.Added, c.Exact)
	default:
		panic("unknown mem case " + name)
	}
	ws, cm := peak()
	fmt.Printf("== mem %-20s in=%6.1f MiB out=%6.1f MiB peakWS=%7.1f MiB peakCommit=%7.1f MiB time=%7.1f ms\n",
		name, float64(in)/(1<<20), float64(outN)/(1<<20), ws, cm, float64(time.Since(t).Microseconds())/1000)
}

func countPairs(A, B [][]byte) int {
	n := 0
	pr, _ := Pair(A, B)
	for _, x := range pr {
		if x >= 0 {
			n++
		}
	}
	return n
}
