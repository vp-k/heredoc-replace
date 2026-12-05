package main

import (
	"bytes"
	"fmt"
	"strings"
)

// capcases: r2 checks. Count at D=2001, pairing cap edges, request-order
// block report, and the "earlier line pairs first" claim.
func capcases() {
	a := strings.Repeat("a\n", 1000) + strings.Repeat("b\n", 1000)
	b := strings.Repeat("b\n", 1000) + strings.Repeat("a\n", 1001)
	r := Count([]byte(a), []byte(b), CAP)
	x := Count([]byte(a), []byte(b), 1<<30)
	fmt.Printf("== count a^1000 b^1000 -> b^1000 a^1001: cap removed=%d added=%d exact=%v D=%d | nocap removed=%d added=%d exact=%v D=%d\n",
		r.Removed, r.Added, r.Exact, r.D, x.Removed, x.Added, x.Exact, x.D)

	pr, _ := Pair(L("x", "y", "x", "z"), L("y", "x", "z", "x"))
	fmt.Printf("== pair [x y x z] -> [y x z x]: B->A (0-based) %v\n", pr)

	// Overwrite with a changed first and last line so the middle is N x M.
	mk := func(m int, crlfAt int) ([]byte, [][]byte) {
		var o bytes.Buffer
		o.WriteString("HEAD\n")
		for i := 0; i < 2000; i++ {
			if i == crlfAt {
				fmt.Fprintf(&o, "r%d\r\n", i)
			} else {
				fmt.Fprintf(&o, "r%d\n", i)
			}
		}
		o.WriteString("TAIL\n")
		body := [][]byte{[]byte("head")}
		for j := 0; j < 2000; j++ {
			body = append(body, []byte(fmt.Sprintf("r%d", (j+1)%2000)))
		}
		for j := 2000; j < m; j++ {
			body = append(body, []byte("r1"))
		}
		body = append(body, []byte("tail"))
		return o.Bytes(), body
	}
	for _, c := range []struct {
		name   string
		m, at  int
	}{
		{"2000x2000 one CRLF", 2000, 5},
		{"2000x2001 one CRLF", 2001, 5},
		{"2000x2001 all LF", 2001, -1},
	} {
		orig, body := mk(c.m, c.at)
		out, e := Overwrite(orig, body, true)
		code := ""
		if e != nil {
			code = e.Code
		}
		keep := bytes.Contains(out, []byte("\nr5\r\n"))
		save := PairCells
		PairCells = 1 << 30
		full, _ := Overwrite(orig, body, true)
		PairCells = save
		fmt.Printf("== cap %-20s err=%q r5CRLFkept=%v sameAsUncapped=%v\n", c.name, code, keep, e == nil && bytes.Equal(out, full))
	}

	// Small edit, big file: change only the first and last of 5000 lines.
	{
		var o bytes.Buffer
		var body [][]byte
		for i := 0; i < 5000; i++ {
			t := "\n"
			if i == 2500 {
				t = "\r\n"
			}
			fmt.Fprintf(&o, "s%d%s", i, t)
			body = append(body, []byte(fmt.Sprintf("s%d", i)))
		}
		body[0], body[4999] = []byte("FIRST"), []byte("LAST")
		_, e := Overwrite(o.Bytes(), body, true)
		code := ""
		if e != nil {
			code = e.Code
		}
		fmt.Printf("== cap 5000 lines, first and last changed, one CRLF: err=%q\n", code)
	}

	// Two over-cap blocks, each with one CRLF line in an LF file.
	// Block 1 sits after block 2 in the file.
	var o bytes.Buffer
	var anc1, anc2 [][]byte
	for _, pre := range []string{"p", "q"} {
		for i := 0; i < 2101; i++ {
			t := "\n"
			if i == 5 {
				t = "\r\n"
			}
			fmt.Fprintf(&o, "%s%d%s", pre, i, t)
			l := []byte(fmt.Sprintf("%s%d", pre, i))
			if pre == "p" {
				anc2 = append(anc2, l)
			} else {
				anc1 = append(anc1, l)
			}
		}
	}
	rep1 := append(append([][]byte{[]byte("Q")}, anc1[1:2100]...), []byte("QQ"))
	rep2 := append(append([][]byte{[]byte("P")}, anc2[1:2100]...), []byte("PP"))
	_, e := Replace(o.Bytes(), []Block{{Anchor: anc1, Repl: rep1}, {Anchor: anc2, Repl: rep2}})
	if e != nil {
		fmt.Printf("== two blocks over cap: err=%s block=%d\n", e.Code, e.Block)
	} else {
		fmt.Printf("== two blocks over cap: ok\n")
	}
}
