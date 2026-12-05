package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

func hx(b []byte) string {
	var s []string
	for _, c := range b {
		s = append(s, fmt.Sprintf("%02X", c))
	}
	return strings.Join(s, " ")
}

func q(b []byte) string { return fmt.Sprintf("%q", b) }

func L(ss ...string) [][]byte {
	var r [][]byte
	for _, s := range ss {
		r = append(r, []byte(s))
	}
	return r
}

func show(name string, orig []byte, blocks []Block) {
	fmt.Printf("== %s\n  before %s\n  before hex %s\n", name, q(orig), hx(orig))
	out, err := Replace(orig, blocks)
	if err != nil {
		fmt.Printf("  ERR code=%s block=%d count=%d line=%d lines=%v\n", err.Code, err.Block, err.Count, err.Line, err.Lines)
		return
	}
	c := Count(orig, out, CAP)
	fmt.Printf("  after  %s\n  after hex  %s\n  removed=%d added=%d exact=%v\n", q(out), hx(out), c.Removed, c.Added, c.Exact)
}

func crosscheck() {
	r := rand.New(rand.NewSource(1))
	alpha := []string{"a", "b", "c", ""}
	mk := func(n int, crlf bool) []byte {
		var buf bytes.Buffer
		for i := 0; i < n; i++ {
			buf.WriteString(alpha[r.Intn(len(alpha))])
			if i == n-1 && r.Intn(3) == 0 {
				break
			}
			if crlf && r.Intn(2) == 0 {
				buf.WriteString("\r\n")
			} else {
				buf.WriteString("\n")
			}
		}
		return buf.Bytes()
	}
	bad := 0
	trials := 20000
	for t := 0; t < trials; t++ {
		a := mk(r.Intn(25), t%2 == 0)
		b := mk(r.Intn(25), t%3 == 0)
		c := Count(a, b, CAP)
		l := lcsDP(Parse(a).Lines, Parse(b).Lines)
		na, nb := len(Parse(a).Lines), len(Parse(b).Lines)
		c2 := Count(a, b, 1) // forced fallback in most cases
		eq := na == nb && l == na
		if c2.Removed < na-l || c2.Added < nb-l || (c2.Removed+c2.Added == 0) != eq {
			bad++
			if bad < 5 {
				fmt.Printf("  FALLBACK BAD %q %q got %d/%d exact %d/%d\n", a, b, c2.Removed, c2.Added, na-l, nb-l)
			}
		}
		if !c.Exact || c.Removed != na-l || c.Added != nb-l {
			bad++
			if bad < 5 {
				fmt.Printf("  MISMATCH %q %q got %d/%d want %d/%d\n", a, b, c.Removed, c.Added, na-l, nb-l)
			}
		}
	}
	fmt.Printf("== crosscheck Count vs DP LCS: trials=%d mismatches=%d\n", trials, bad)

	// Pair: increasing in both sides, equal contents, number of pairs == LCS.
	bad = 0
	for t := 0; t < trials; t++ {
		a := Parse(mk(r.Intn(25), true)).Lines
		b := Parse(mk(r.Intn(25), false)).Lines
		pr, _ := Pair(contents(a), contents(b))
		last, n := -1, 0
		for j, i := range pr {
			if i < 0 {
				continue
			}
			if i <= last || !bytes.Equal(a[i].Content, b[j].Content) {
				bad++
			}
			last = i
			n++
		}
		if n != lcsDP(a, b) {
			bad++
		}
	}
	fmt.Printf("== crosscheck Pair order and size vs DP LCS: trials=%d mismatches=%d\n", trials, bad)

	// Overwrite with the same contents and the same final newline keeps bytes.
	bad = 0
	for t := 0; t < trials; t++ {
		o := mk(r.Intn(25), true)
		d := Parse(o)
		fin := len(d.Lines) > 0 && len(d.Lines[len(d.Lines)-1].Term) > 0
		out, err := Overwrite(o, contents(d.Lines), fin)
		if err != nil || !bytes.Equal(out, o) {
			bad++
			if bad < 5 {
				fmt.Printf("  OVERWRITE SAME %q -> %q\n", o, out)
			}
		}
	}
	fmt.Printf("== crosscheck overwrite same text keeps bytes: trials=%d mismatches=%d\n", trials, bad)

	// Verify never rejects plain text without CR, U+FEFF or NUL.
	bad = 0
	for t := 0; t < trials; t++ {
		o := mk(1+r.Intn(20), t%2 == 0)
		d := Parse(o)
		var rep [][]byte
		for i := 0; i < r.Intn(4); i++ {
			rep = append(rep, []byte(alpha[r.Intn(len(alpha))]))
		}
		if len(d.Lines) == 0 {
			continue
		}
		s := r.Intn(len(d.Lines))
		_, err := Replace(o, []Block{{Anchor: contents(d.Lines[s : s+1]), Repl: rep, Line: s + 1}})
		if err != nil && err.Code == "content-unrepresentable" {
			bad++
		}
	}
	fmt.Printf("== crosscheck no false content-unrepresentable: trials=%d mismatches=%d\n", trials, bad)

	// Replace property: lines outside spans unchanged, result content == expected.
	bad = 0
	absorbedN := 0
	defer func() { fmt.Printf("   absorbed empty last line cases=%d\n", absorbedN) }()
	for t := 0; t < trials; t++ {
		orig := mk(1+r.Intn(20), t%2 == 0)
		d := Parse(orig)
		if len(d.Lines) == 0 {
			continue
		}
		s := r.Intn(len(d.Lines))
		e := s + 1 + r.Intn(len(d.Lines)-s)
		var anc [][]byte
		for _, l := range d.Lines[s:e] {
			anc = append(anc, l.Content)
		}
		var rep [][]byte
		for i := 0; i < r.Intn(4); i++ {
			rep = append(rep, []byte(alpha[r.Intn(len(alpha))]))
		}
		out, err := Replace(orig, []Block{{Anchor: anc, Repl: rep, Line: s + 1}})
		if err != nil {
			bad++
			continue
		}
		var want [][]byte
		for _, l := range d.Lines[:s] {
			want = append(want, l.Content)
		}
		want = append(want, rep...)
		for _, l := range d.Lines[e:] {
			want = append(want, l.Content)
		}
		origEOF0 := len(d.Lines[len(d.Lines)-1].Term) > 0
		absorbed := false
		// Rule: an empty last line rendered without terminator leaves no bytes.
		if !origEOF0 && len(want) > 0 && len(want[len(want)-1]) == 0 {
			want = want[:len(want)-1]
			absorbed = true
		}
		got := Parse(out).Lines
		ok := len(got) == len(want)
		for i := 0; ok && i < len(got); i++ {
			ok = bytes.Equal(got[i].Content, want[i])
		}
		// untouched prefix lines keep their bytes
		for i := 0; ok && i < s && i < len(got); i++ {
			ok = bytes.Equal(got[i].Term, d.Lines[i].Term) || (i == len(got)-1)
		}
		wantEOF := origEOF0 || absorbed
		if len(got) > 0 {
			ok = ok && (len(got[len(got)-1].Term) > 0) == wantEOF
		}
		if absorbed {
			absorbedN++
		}
		if !ok {
			bad++
			if bad < 5 {
				fmt.Printf("  REPLACE MISMATCH orig=%q s=%d e=%d rep=%q out=%q\n", orig, s, e, rep, out)
			}
		}
	}
	fmt.Printf("== crosscheck Replace content and EOF rule: trials=%d mismatches=%d\n", trials, bad)

	// Multi-block: random spans given with line numbers, request order shuffled.
	bad, ovl, okN := 0, 0, 0
	for t := 0; t < trials; t++ {
		orig := mk(2+r.Intn(20), t%2 == 0)
		if len(orig) > 0 && orig[len(orig)-1] != '\n' {
			orig = append(orig, '\n')
		}
		d := Parse(orig)
		nb := 1 + r.Intn(3)
		type sp struct{ s, e int }
		var sps []sp
		var bl []Block
		for i := 0; i < nb; i++ {
			s := r.Intn(len(d.Lines))
			e := s + 1 + r.Intn(min(3, len(d.Lines)-s))
			var anc [][]byte
			for _, l := range d.Lines[s:e] {
				anc = append(anc, l.Content)
			}
			sps = append(sps, sp{s, e})
			bl = append(bl, Block{Anchor: anc, Repl: L(fmt.Sprintf("R%d", i)), Line: s + 1})
		}
		overl := false
		for i := range sps {
			for j := 0; j < i; j++ {
				if sps[i].s < sps[j].e && sps[j].s < sps[i].e {
					overl = true
				}
			}
		}
		out, err := Replace(orig, bl)
		if overl {
			if err == nil || err.Code != "blocks-overlap" {
				bad++
			}
			ovl++
			continue
		}
		if err != nil {
			bad++
			continue
		}
		okN++
		var want []string
		for i := 0; i < len(d.Lines); {
			hit := -1
			for k, s := range sps {
				if s.s == i {
					hit = k
				}
			}
			if hit >= 0 {
				want = append(want, fmt.Sprintf("R%d", hit))
				i = sps[hit].e
				continue
			}
			want = append(want, string(d.Lines[i].Content))
			i++
		}
		got := Parse(out).Lines
		same := len(got) == len(want)
		for i := 0; same && i < len(got); i++ {
			same = string(got[i].Content) == want[i]
		}
		if !same {
			bad++
		}
	}
	fmt.Printf("== crosscheck multi-block: trials=%d applied=%d overlap=%d mismatches=%d\n", trials, okN, ovl, bad)
}

func examples() {
	// E2: file without trailing newline, last line replaced.
	e2 := []byte("a = 1\nb = 2")
	show("E2a replace last line", e2, []Block{{Anchor: L("b = 2"), Repl: L("b = 3")}})
	show("E2b last line -> two lines", e2, []Block{{Anchor: L("b = 2"), Repl: L("b = 3", "c = 4")}})
	show("E2c delete last line (anchor 2 lines)", e2, []Block{{Anchor: L("a = 1", "b = 2"), Repl: L("a = 1")}})
	show("E2d delete last line (empty repl)", e2, []Block{{Anchor: L("b = 2"), Repl: nil}})
	show("E2e delete all", e2, []Block{{Anchor: L("a = 1", "b = 2"), Repl: nil}})
	show("E2f file with EOF newline, replace last", []byte("a = 1\nb = 2\n"), []Block{{Anchor: L("b = 2"), Repl: L("b = 3")}})
	show("E2g BOM file deleted to empty", []byte("\xEF\xBB\xBFa\n"), []Block{{Anchor: L("a"), Repl: nil}})
	show("E2h insert after last line", e2, []Block{{Anchor: L("b = 2"), Repl: L("b = 2", "c = 3")}})
	show("E2i last line -> [b, empty]", e2, []Block{{Anchor: L("b = 2"), Repl: L("b = 2", "")}})
	show("E2j crlf no eol last line", []byte("a\r\nb"), []Block{{Anchor: L("b"), Repl: L("b", "c")}})

	// E3: Korean, CRLF, two blocks given out of file order.
	e3 := []byte("제목: 회의록\r\n참석: 김, 이\r\n\r\n결정: 보류\r\n다음: 월요일\r\n")
	show("E3 korean crlf two blocks", e3, []Block{
		{Anchor: L("결정: 보류"), Repl: L("결정: 승인", "담당: 박")},
		{Anchor: L("참석: 김, 이"), Repl: L("참석: 김, 이, 최")},
	})
	show("E3 with BOM", append([]byte("\xEF\xBB\xBF"), e3...), []Block{
		{Anchor: L("제목: 회의록"), Repl: L("제목: 주간 회의록")},
	})

	// E7: mixed newlines.
	e7 := []byte("a\r\nb\nc\r\nd\r\n")
	fmt.Printf("== E7 file newline (majority) of %q = %q\n", e7, FileNewline(Parse(e7)))
	show("E7a insert between b and c", e7, []Block{{Anchor: L("b", "c"), Repl: L("b", "x", "c")}})
	show("E7b change LF line b", e7, []Block{{Anchor: L("b"), Repl: L("B")}})
	show("E7c tie 1:1", []byte("a\r\nb\n"), []Block{{Anchor: L("a"), Repl: L("a", "n")}})
	show("E7d no terminator at all", []byte("only"), []Block{{Anchor: L("only"), Repl: L("x", "y")}})

	// Lone CR is content.
	lcr := []byte("a\rb\nc\n")
	d := Parse(lcr)
	fmt.Printf("== lone CR %q -> %d lines, line1=%q\n", lcr, len(d.Lines), d.Lines[0].Content)
	show("lone CR anchor a only", lcr, []Block{{Anchor: L("a"), Repl: L("z")}})
	show("lone CR anchor exact", lcr, []Block{{Anchor: L("a\rb"), Repl: L("z")}})

	// Errors and multi-block.
	f := []byte("x\ny\nx\ny\nx\nz\n")
	show("ambiguous no line", f, []Block{{Anchor: L("x"), Repl: L("X")}})
	show("line pick", f, []Block{{Anchor: L("x"), Repl: L("X"), Line: 3}})
	show("line mismatch multi", f, []Block{{Anchor: L("x"), Repl: L("X"), Line: 2}})
	show("line mismatch single", f, []Block{{Anchor: L("z"), Repl: L("Z"), Line: 5}})
	show("not found beats line", f, []Block{{Anchor: L("q"), Repl: L("Q"), Line: 1}})
	show("overlapping occurrences x,y,x", f, []Block{{Anchor: L("x", "y", "x"), Repl: L("-")}})
	show("overlap", f, []Block{{Anchor: L("y", "x", "z"), Repl: L("-")}, {Anchor: L("x", "z"), Repl: L("+")}})
	show("adjacent ok", f, []Block{{Anchor: L("x", "y"), Repl: L("A"), Line: 1}, {Anchor: L("x", "y"), Repl: L("B"), Line: 3}})
	show("same occurrence twice", f, []Block{{Anchor: L("z"), Repl: L("1")}, {Anchor: L("z"), Repl: L("2")}})
	show("empty anchor", f, []Block{{Anchor: nil, Repl: L("1")}})
	show("empty-line anchor", []byte("a\n\nb\n"), []Block{{Anchor: L(""), Repl: L("-")}})
	show("empty-line anchor ambiguous", []byte("a\n\nb\n\n"), []Block{{Anchor: L(""), Repl: L("-")}})
	show("empty file", []byte(""), []Block{{Anchor: L(""), Repl: L("x")}})
	show("noop block", f, []Block{{Anchor: L("z"), Repl: L("z")}})
	show("anchor with trailing space", []byte("a \nb\n"), []Block{{Anchor: L("a"), Repl: L("A")}})
	show("BOM line1 anchor", []byte("\xEF\xBB\xBFhead\nbody\n"), []Block{{Anchor: L("head"), Repl: L("HEAD")}})
	show("anchor CR inside from bad request", []byte("a\r\nb\r\n"), []Block{{Anchor: L("a\r"), Repl: L("A")}})
	show("many occurrences lines cap", []byte("k\nk\nk\nk\nk\nk\nk\n"), []Block{{Anchor: L("k"), Repl: L("K"), Line: 9}})

	// Counting rules.
	cnt := func(name string, a, b string) {
		c := Count([]byte(a), []byte(b), CAP)
		fmt.Printf("== count %s: %q -> %q removed=%d added=%d exact=%v\n", name, a, b, c.Removed, c.Added, c.Exact)
	}
	cnt("same", "a\nb\n", "a\nb\n")
	cnt("eol only added", "a\nb", "a\nb\n")
	cnt("crlf to lf", "a\r\nb\r\n", "a\nb\n")
	cnt("bom added", "a\n", "\xEF\xBB\xBFa\n")
	cnt("blank line added", "a\n", "a\n\n")
	cnt("dup lines", "x\nx\nx\n", "x\nx\n")
	cnt("dup insert", "x\ny\nx\n", "x\ny\nx\ny\nx\n")
	cnt("move", "1\n2\n3\n4\n", "3\n4\n1\n2\n")
	cnt("new file", "", "a\nb\nc\n")
	cnt("delete file", "a\nb\nc\n", "")
	cnt("empty new file", "", "")
	cnt("only newline", "", "\n")
	cnt("lone CR", "a\rb\n", "a\nb\n")
	cnt("invalid utf8 both", "\xff\xfe\n", "\xff\n")
}

func encodings() {
	cases := []struct {
		name string
		b    []byte
	}{
		{"ascii", []byte("abc\n")},
		{"utf8 bom", []byte("\xEF\xBB\xBFabc\n")},
		{"korean", []byte("한글\n")},
		{"empty", []byte("")},
		{"utf16le bom", []byte("\xFF\xFEa\x00\n\x00")},
		{"utf16be bom", []byte("\xFE\xFF\x00a\x00\n")},
		{"utf32le bom", []byte("\xFF\xFE\x00\x00a\x00\x00\x00")},
		{"utf32be bom", []byte("\x00\x00\xFE\xFF\x00\x00\x00a")},
		{"utf16le no bom 61 00 0a 00", []byte("a\x00\n\x00")},
		{"utf16le no bom korean", []byte("\x5C\xD5\x00\xAE")},
		// U+C3A9 in UTF-16BE without BOM: no NUL and valid UTF-8 ("é"). Not detectable.
		{"utf16be no bom U+C3A9", []byte{0xC3, 0xA9}},
		{"nul only", []byte("\x00")},
		{"latin1 e9", []byte("caf\xE9\n")},
		{"cp949 han", []byte("\xC7\xD1\xB1\xDB\n")},
		{"overlong nul C0 80", []byte("\xC0\x80")},
		{"surrogate ED A0 80", []byte("\xED\xA0\x80")},
		{"above 10FFFF F4 90 80 80", []byte("\xF4\x90\x80\x80")},
		{"truncated EA B2", []byte("\xEA\xB2")},
		{"U+FFFD EF BF BD", []byte("\xEF\xBF\xBD")},
		{"U+FEFF mid", []byte("a\xEF\xBB\xBFb")},
		{"U+2028", []byte("a\xE2\x80\xA8b")},
	}
	for _, c := range cases {
		ok, why := CheckEncoding(c.b)
		fmt.Printf("== enc %-30s hex=%-28s utf8.Valid=%-5v accept=%-5v %s\n", c.name, hx(c.b), utf8.Valid(c.b), ok, why)
	}
}

func timeit(name string, f func()) time.Duration {
	t := time.Now()
	f()
	d := time.Since(t)
	fmt.Printf("== time %-55s %8.1f ms\n", name, float64(d.Microseconds())/1000)
	return d
}

func perf() {
	const N = 1000000
	var buf bytes.Buffer
	for i := 0; i < N; i++ {
		fmt.Fprintf(&buf, "line %07d some ordinary source text\r\n", i)
	}
	big := buf.Bytes()
	fmt.Printf("== big file bytes=%d lines=%d\n", len(big), N)
	var d Doc
	timeit("parse 1M lines", func() { d = Parse(big) })
	_ = d
	timeit("utf8.Valid + NUL scan 1M lines", func() { CheckEncoding(big) })
	blocks := []Block{
		{Anchor: L("line 0000001 some ordinary source text"), Repl: L("changed first", "added")},
		{Anchor: L("line 0999998 some ordinary source text", "line 0999999 some ordinary source text"), Repl: L("changed last")},
	}
	var out []byte
	timeit("replace 2 blocks at both ends of 1M", func() {
		var err *EngineErr
		out, err = Replace(big, blocks)
		if err != nil {
			panic(err.Code)
		}
	})
	var c CountInfo
	timeit("count after replace 1M", func() { c = Count(big, out, CAP) })
	fmt.Printf("   removed=%d added=%d exact=%v D=%d elim=%d p=%d s=%d\n", c.Removed, c.Added, c.Exact, c.D, c.Elim, c.P, c.S)

	// Many scattered edits on 1M: every 1000th line changed (1000 edits).
	var b2 bytes.Buffer
	for i := 0; i < N; i++ {
		if i%1000 == 500 {
			fmt.Fprintf(&b2, "edited %07d\r\n", i)
		} else {
			fmt.Fprintf(&b2, "line %07d some ordinary source text\r\n", i)
		}
	}
	timeit("count 1M with 1000 scattered edits", func() { c = Count(big, b2.Bytes(), CAP) })
	fmt.Printf("   removed=%d added=%d exact=%v D=%d elim=%d\n", c.Removed, c.Added, c.Exact, c.D, c.Elim)

	// Shuffled overwrite: all lines shared, order changed. Worst case for LCS.
	for _, n := range []int{10000, 100000, 1000000} {
		r := rand.New(rand.NewSource(2))
		perm := r.Perm(n)
		var a, b bytes.Buffer
		for i := 0; i < n; i++ {
			fmt.Fprintf(&a, "row %07d\n", i)
			fmt.Fprintf(&b, "row %07d\n", perm[i])
		}
		for _, capD := range []int{1000, 2000, 5000} {
			timeit(fmt.Sprintf("count shuffled n=%d cap=%d", n, capD), func() { c = Count(a.Bytes(), b.Bytes(), capD) })
			fmt.Printf("   removed=%d added=%d exact=%v D=%d\n", c.Removed, c.Added, c.Exact, c.D)
		}
	}

	// Adversarial repeated lines: a^n b^n vs b^n a^n.
	for _, n := range []int{5000, 50000, 500000} {
		a := []byte(strings.Repeat("a\n", n) + strings.Repeat("b\n", n))
		b := []byte(strings.Repeat("b\n", n) + strings.Repeat("a\n", n))
		for _, capD := range []int{1000, 2000, 5000} {
			timeit(fmt.Sprintf("count a^n b^n vs b^n a^n n=%d cap=%d", n, capD), func() { c = Count(a, b, capD) })
			fmt.Printf("   removed=%d added=%d exact=%v D=%d\n", c.Removed, c.Added, c.Exact, c.D)
		}
	}

	// Realistic overwrite: 5000-line source-like file, 30% lines edited, 3 chunks moved.
	{
		r := rand.New(rand.NewSource(3))
		common := []string{"}", "", "\treturn nil", "\tif err != nil {", "\t\treturn err", "\t}", "// ---"}
		var a, bl []string
		for i := 0; i < 5000; i++ {
			if r.Intn(3) == 0 {
				a = append(a, common[r.Intn(len(common))])
			} else {
				a = append(a, fmt.Sprintf("\tx%d := f(%d)", i, i))
			}
		}
		for _, l := range a {
			if r.Intn(10) < 3 {
				bl = append(bl, l+" // edited")
			} else {
				bl = append(bl, l)
			}
		}
		for k := 0; k < 3; k++ {
			s := r.Intn(4500)
			chunk := append([]string{}, bl[s:s+200]...)
			bl = append(bl[:s], bl[s+200:]...)
			t := r.Intn(len(bl))
			bl = append(bl[:t], append(chunk, bl[t:]...)...)
		}
		ab := []byte(strings.Join(a, "\n") + "\n")
		bb := []byte(strings.Join(bl, "\n") + "\n")
		dp := lcsDP(Parse(ab).Lines, Parse(bb).Lines)
		for _, capD := range []int{1000, 2000, 5000} {
			timeit(fmt.Sprintf("count realistic overwrite 5000 lines cap=%d", capD), func() { c = Count(ab, bb, capD) })
			fmt.Printf("   removed=%d added=%d exact=%v D=%d elim=%d (dp exact removed=%d added=%d)\n", c.Removed, c.Added, c.Exact, c.D, c.Elim, 5000-dp, len(bl)-dp)
		}
	}

	// Pathological find: 1M identical lines, anchor of 1000 identical lines.
	same := []byte(strings.Repeat("x\n", N))
	var occ []int
	timeit("find 1000-line anchor in 1M identical lines", func() {
		dd := Parse(same)
		anc := make([][]byte, 1000)
		for i := range anc {
			anc[i] = []byte("x")
		}
		occ = find(dd.Lines, anc)
	})
	fmt.Printf("   occurrences=%d first5=%v\n", len(occ), first5(occ))

	// Very long single line (no bufio.Scanner limit).
	long := append(bytes.Repeat([]byte("y"), 50*1024*1024), '\n')
	timeit("parse 50MiB single line", func() { d = Parse(long) })
	fmt.Printf("   lines=%d len=%d\n", len(d.Lines), len(d.Lines[0].Content))
}

func main() {
	which := "all"
	if len(os.Args) > 1 {
		which = os.Args[1]
	}
	if which == "all" || which == "check" {
		crosscheck()
	}
	if which == "all" || which == "ex" {
		examples()
	}
	if which == "all" || which == "enc" {
		encodings()
	}
	if which == "all" || which == "perf" {
		perf()
	}
	if which == "worst" {
		worst()
	}
	if which == "cap" {
		capcases()
	}
	if which == "doc" {
		docex()
	}
	if which == "mem" {
		memcase(os.Args[2])
	}
}

// worst: Myers worst case. Long runs of a shared line on every diagonal,
// with differing lines that appear on both sides so elimination keeps them.
func worst() {
	for _, R := range []int{900, 1000} {
		const K = 1000
		var a, b bytes.Buffer
		for i := 0; i < R; i++ {
			a.WriteString(strings.Repeat("x\n", K))
			a.WriteString("w\n")
			b.WriteString(strings.Repeat("x\n", K))
			b.WriteString("v\n")
		}
		a.WriteString("v\n")
		b.WriteString("w\n")
		var c CountInfo
		timeit(fmt.Sprintf("count worst K=%d R=%d lines=%d", K, R, R*(K+1)+1), func() { c = Count(a.Bytes(), b.Bytes(), CAP) })
		fmt.Printf("   removed=%d added=%d exact=%v D=%d\n", c.Removed, c.Added, c.Exact, c.D)
	}
}
