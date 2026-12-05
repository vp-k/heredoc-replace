package engine

import (
	"fmt"
	"strings"
)

func hx(b []byte) string {
	var s []string
	for _, c := range b {
		s = append(s, fmt.Sprintf("%02X", c))
	}
	return strings.Join(s, " ")
}

func q(b []byte) string      { return fmt.Sprintf("%q", b) }
func L(s ...string) []string { return s }

func runExamples() string {
	var log strings.Builder
	show := func(name string, orig []byte, blocks []Block) {
		fmt.Fprintf(&log, "== %s\n  before %s\n  before hex %s\n", name, q(orig), hx(orig))
		r, err := Replace(orig, blocks)
		if err != nil {
			fmt.Fprintf(&log, "  ERR code=%s block=%d count=%d line=%d lines=%v\n", err.Code, err.Block, err.Count, err.Line, err.Lines)
			return
		}
		c := Count(orig, r.Bytes)
		fmt.Fprintf(&log, "  after  %s\n  after hex  %s\n  removed=%d added=%d exact=%v\n", q(r.Bytes), hx(r.Bytes), c.Removed, c.Added, !c.UpperBound)
	}
	wr := func(name string, orig []byte, isNew bool, body []string, finalNL bool) {
		kind := "overwrite"
		if isNew {
			kind = "new file"
		} else {
			fmt.Fprintln(&log, "  overwrite orig hex", hx(orig))
		}
		r, err := Write(orig, body, !finalNL, !isNew)
		if err != nil {
			fmt.Fprintf(&log, "  %s %-28s ERR code=%s\n", kind, name, err.Code)
			return
		}
		c := Count(orig, r.Bytes)
		fmt.Fprintf(&log, "  %s %-28s %s removed %d added %d\n", kind, name, hx(r.Bytes), c.Removed, c.Added)
	}
	fmt.Fprintln(&log, "#### parse")
	for _, s := range []string{"", "a\n", "a\nb", "\n", "a\r\n\r\n", "a\rb\n", "\xEF\xBB\xBFa", "\xEF\xBB\xBF"} {
		d := Parse([]byte(s))
		fmt.Fprintf(&log, "  %-22s hex=[%s] bom=%v lines=%d:", q([]byte(s)), hx([]byte(s)), d.BOM, len(d.Lines))
		for _, l := range d.Lines {
			fmt.Fprintf(&log, " [%q+%q]", l.Content, l.Term)
		}
		fmt.Fprintln(&log)
	}

	F := []byte("x\ny\nx\ny\nx\nz\n")
	fmt.Fprintln(&log, "#### errors on", q(F))
	show("amb [x]", F, []Block{{Anchor: L("x"), Repl: L("X")}})
	show("[x]@3", F, []Block{{Anchor: L("x"), Repl: L("X"), Line: 3}})
	show("[x]@2", F, []Block{{Anchor: L("x"), Repl: L("X"), Line: 2}})
	show("[x]@9", F, []Block{{Anchor: L("x"), Repl: L("X"), Line: 9}})
	show("[z]@5", F, []Block{{Anchor: L("z"), Repl: L("Z"), Line: 5}})
	show("[q]@1", F, []Block{{Anchor: L("q"), Repl: L("Q"), Line: 1}})
	show("[x,y,x]", F, []Block{{Anchor: L("x", "y", "x"), Repl: L("X")}})
	show("2nd block fails", F, []Block{{Anchor: L("z"), Repl: L("Z")}, {Anchor: L("q"), Repl: L("Q")}})
	show("overlap then not-found: [x,y]@1 [y,x]@2 [q]", F, []Block{{Anchor: L("x", "y"), Repl: L("A"), Line: 1}, {Anchor: L("y", "x"), Repl: L("B"), Line: 2}, {Anchor: L("q"), Repl: L("Q")}})

	fmt.Fprintln(&log, "#### multi-block on", q(F))
	show("overlap [x,y]@1 + [y,x]@2", F, []Block{{Anchor: L("x", "y"), Repl: L("A"), Line: 1}, {Anchor: L("y", "x"), Repl: L("B"), Line: 2}})
	show("adjacent [x,y]@1 + [x,y]@3", F, []Block{{Anchor: L("x", "y"), Repl: L("A"), Line: 1}, {Anchor: L("x", "y"), Repl: L("B"), Line: 3}})
	show("same occurrence [z] twice", F, []Block{{Anchor: L("z"), Repl: L("Z")}, {Anchor: L("z"), Repl: L("W")}})
	show("3 blocks, 3 overlaps 1", F, []Block{{Anchor: L("x", "y"), Repl: L("A"), Line: 1}, {Anchor: L("z"), Repl: L("Z")}, {Anchor: L("y"), Repl: L("B"), Line: 2}})
	show("whole file + [z] + [y]@2", F, []Block{{Anchor: L("x", "y", "x", "y", "x", "z"), Repl: L("A")}, {Anchor: L("z"), Repl: L("Z")}, {Anchor: L("y"), Repl: L("B"), Line: 2}})
	show("order A: [z] then [x,y]@1", F, []Block{{Anchor: L("z"), Repl: L("Z")}, {Anchor: L("x", "y"), Repl: L("A"), Line: 1}})
	show("order B: [x,y]@1 then [z]", F, []Block{{Anchor: L("x", "y"), Repl: L("A"), Line: 1}, {Anchor: L("z"), Repl: L("Z")}})
	show("insert via context [z]->[z,w]", F, []Block{{Anchor: L("z"), Repl: L("z", "w")}})
	show("delete [y]@2 -> []", F, []Block{{Anchor: L("y"), Repl: nil, Line: 2}})
	show("no-op [z]->[z]", F, []Block{{Anchor: L("z"), Repl: L("z")}})
	show("empty anchor", F, []Block{{Anchor: nil, Repl: L("A")}})
	show("empty anchor on empty file", []byte(""), []Block{{Anchor: nil, Repl: L("A")}})
	show("not-found then empty anchor", F, []Block{{Anchor: L("q"), Repl: L("Q")}, {Anchor: nil, Repl: L("A")}})
	show("ok then empty anchor", F, []Block{{Anchor: L("z"), Repl: L("Z")}, {Anchor: nil, Repl: L("A")}})
	show("02 E2 print(x)", []byte("x = 1\nprint(x)"), []Block{{Anchor: L("print(x)"), Repl: L("print(x + 1)")}})
	show("same-gap insert A: [x]@5->[x,P] + [z]->[Q,z]", F, []Block{{Anchor: L("x"), Repl: L("x", "P"), Line: 5}, {Anchor: L("z"), Repl: L("Q", "z")}})
	show("same-gap insert B: [z]->[Q,z] + [x]@5->[x,P]", F, []Block{{Anchor: L("z"), Repl: L("Q", "z")}, {Anchor: L("x"), Repl: L("x", "P"), Line: 5}})
	show("same context twice: [z]->[P,z] + [z]->[z,Q]", F, []Block{{Anchor: L("z"), Repl: L("P", "z")}, {Anchor: L("z"), Repl: L("z", "Q")}})

	G := []byte("a\n\nb\n\nc\n")
	show("empty-line anchor", G, []Block{{Anchor: L(""), Repl: L("-")}})
	show("empty-line anchor @4", G, []Block{{Anchor: L(""), Repl: L("-"), Line: 4}})
	show("indent mismatch", []byte("    return a - b\n"), []Block{{Anchor: L("return a - b"), Repl: L("x")}})
	show("trailing space", []byte("a \n"), []Block{{Anchor: L("a"), Repl: L("x")}})
	show("anchor ends CR on CRLF", []byte("a\r\nb\r\n"), []Block{{Anchor: L("a\r"), Repl: L("x")}})
	show("anchor ends CR on CR CR LF", []byte("a\r\r\nb\r\n"), []Block{{Anchor: L("a\r"), Repl: L("x")}})
	show("empty file", []byte(""), []Block{{Anchor: L(""), Repl: L("x")}})
	show("bom only", []byte("\xEF\xBB\xBF"), []Block{{Anchor: L(""), Repl: L("x")}})
	show("bom line1", []byte("\xEF\xBB\xBFa\nb\n"), []Block{{Anchor: L("a"), Repl: L("A")}})
	show("bom in anchor", []byte("\xEF\xBB\xBFa\nb\n"), []Block{{Anchor: L("\xEF\xBB\xBFa"), Repl: L("A")}})
	show("7 occurrences @9", []byte("k\nk\nk\nk\nk\nk\nk\n"), []Block{{Anchor: L("k"), Repl: L("K"), Line: 9}})
	show("lone CR file [a\\rb]", []byte("a\rb\nc\n"), []Block{{Anchor: L("c"), Repl: L("C"), Line: 2}})

	fmt.Fprintln(&log, "#### unrepresentable (C1 C2)")
	show("C1 delete line before FEFF line", []byte("a\n\xEF\xBB\xBFb\n"), []Block{{Anchor: L("a"), Repl: nil}})
	show("C1 BOM file, delete line before FEFF line", []byte("\xEF\xBB\xBFa\n\xEF\xBB\xBFb\n"), []Block{{Anchor: L("a"), Repl: nil}})
	show("C1 FEFF line moved to front by replace", []byte("a\nb\n"), []Block{{Anchor: L("a"), Repl: L("\xEF\xBB\xBFa")}})
	show("C2 lone CR end + LF term", []byte("a\r"), []Block{{Anchor: L("a\r"), Repl: L("a\r", "b")}})
	show("C2 CR CR LF keeps", []byte("a\r\r\n"), []Block{{Anchor: L("a\r"), Repl: L("a\r", "b")}})
	show("C2 new CR-ending line in LF file", []byte("a\nb\n"), []Block{{Anchor: L("a"), Repl: L("a\r")}})
	show("NUL in replacement", []byte("a\nb\n"), []Block{{Anchor: L("a"), Repl: L("a\x00")}})

	fmt.Fprintln(&log, "#### pairing (C3)")
	show("C3 mixed inner line kept", []byte("a\r\nb\nc\r\n"), []Block{{Anchor: L("a", "b", "c"), Repl: L("A", "b", "C")}})
	show("C3 dup tie-break", []byte("p\r\nx\nx\r\nq\r\n"), []Block{{Anchor: L("p", "x", "x", "q"), Repl: L("P", "x", "Q")}})
	show("C3 moved line keeps term", []byte("a\nb\r\nc\n"), []Block{{Anchor: L("a", "b", "c"), Repl: L("b", "a", "c")}})

	E2 := []byte("a = 1\nb = 2")
	fmt.Fprintln(&log, "#### E2")
	show("E2a", E2, []Block{{Anchor: L("b = 2"), Repl: L("b = 3")}})
	show("E2b", E2, []Block{{Anchor: L("b = 2"), Repl: L("b = 3", "c = 4")}})
	show("E2c", E2, []Block{{Anchor: L("a = 1", "b = 2"), Repl: L("a = 1")}})
	show("E2d", E2, []Block{{Anchor: L("b = 2"), Repl: nil}})
	show("E2e", E2, []Block{{Anchor: L("a = 1", "b = 2"), Repl: nil}})
	show("E2f", []byte("a = 1\nb = 2\n"), []Block{{Anchor: L("b = 2"), Repl: L("b = 3")}})
	show("E2g", []byte("\xEF\xBB\xBFa\n"), []Block{{Anchor: L("a"), Repl: nil}})
	show("E2h", E2, []Block{{Anchor: L("b = 2"), Repl: L("b = 2", "c = 3")}})
	show("E2i", E2, []Block{{Anchor: L("b = 2"), Repl: L("b = 2", "")}})
	show("E2j", []byte("a\r\nb"), []Block{{Anchor: L("b"), Repl: L("b", "c")}})
	show("E2k ends NL, [b]->[b,\"\"]", []byte("a\nb\n"), []Block{{Anchor: L("b"), Repl: L("b", "")}})
	show("E2l [a]->[\"\"] on a", []byte("a"), []Block{{Anchor: L("a"), Repl: L("")}})
	show("E2m delete all of a\\n", []byte("a\n"), []Block{{Anchor: L("a"), Repl: nil}})
	show("E2n [b]->[\"\"] on a\\nb", []byte("a\nb"), []Block{{Anchor: L("b"), Repl: L("")}})

	E3 := []byte("제목: 회의록\r\n참석: 김, 이\r\n\r\n결정: 보류\r\n다음: 월요일\r\n")
	fmt.Fprintln(&log, "#### E3")
	e3 := []Block{
		{Anchor: L("결정: 보류"), Repl: L("결정: 승인", "담당: 박")},
		{Anchor: L("참석: 김, 이"), Repl: L("참석: 김, 이, 최")},
	}
	show("E3a", E3, e3)
	show("E3b BOM", append([]byte("\xEF\xBB\xBF"), E3...), e3)
	show("E3c title", E3, []Block{{Anchor: L("제목: 회의록"), Repl: L("제목: 주간 회의록"), Line: 1}})
	show("E3d LF anchor of 2 lines", E3, []Block{{Anchor: L("", "결정: 보류"), Repl: L("", "결정: 승인")}})

	E7 := []byte("a\r\nb\nc\r\nd\r\n")
	fmt.Fprintln(&log, "#### E7")
	show("E7a", E7, []Block{{Anchor: L("b", "c"), Repl: L("b", "x", "c")}})
	show("E7b", E7, []Block{{Anchor: L("b"), Repl: L("B")}})
	show("E7c tie", []byte("a\r\nb\n"), []Block{{Anchor: L("a"), Repl: L("a", "n")}})
	show("E7d none", []byte("only"), []Block{{Anchor: L("only"), Repl: L("x", "y")}})
	show("E7e LF-majority, change CRLF line", []byte("a\nb\r\nc\n"), []Block{{Anchor: L("b"), Repl: L("B")}})

	fmt.Fprintln(&log, "#### write")
	o := []byte("\xEF\xBB\xBFa\r\nb\r\n")
	wr("bom crlf, NL", o, false, L("x", "y"), true)
	wr("bom crlf, noNL", o, false, L("x", "y"), false)
	wr("bom, empty body NL", o, false, nil, true)
	wr("bom, empty body noNL", o, false, nil, false)
	wr("plain, empty body NL", []byte("a\n"), false, nil, true)
	wr("NL", nil, true, L("x", "y"), true)
	wr("noNL", nil, true, L("x", "y"), false)
	wr("empty body NL", nil, true, nil, true)
	wr("one empty line NL", nil, true, L(""), true)
	wr("one empty line noNL", nil, true, L(""), false)
	wr("FEFF first line", nil, true, L("\xEF\xBB\xBFx"), true)
	wr("NUL", nil, true, L("a\x00b"), true)
	wr("CR end, NL", nil, true, L("a\r", "b"), true)
	wr("02 abc CR noeol", nil, true, L("abc\r"), false)
	wr("02 abc CR eol", nil, true, L("abc\r"), true)
	wr("02 abc empty noeol", nil, true, L("abc", ""), false)
	wr("02 abc empty eol", nil, true, L("abc", ""), true)
	wr("02 abc noeol", nil, true, L("abc"), false)
	wr("02 abc eol", nil, true, L("abc"), true)
	wr("02 empty line noeol crlf", []byte("a\r\nb\r\n"), false, L(""), false)
	mixed := []byte("a\r\nb\nc\r\n")
	wr("mixed same text", mixed, false, L("a", "b", "c"), true)
	wr("mixed change b", mixed, false, L("a", "B", "c"), true)
	wr("mixed insert after a", mixed, false, L("a", "n", "b", "c"), true)
	wr("mixed same text noNL", mixed, false, L("a", "b", "c"), false)
	wr("no NL orig, same text NL", []byte("a\r\nb"), false, L("a", "b"), true)

	fmt.Fprintln(&log, "#### count")
	cs := []struct{ name, a, b string }{
		{"same", "a\nb\n", "a\nb\n"},
		{"final NL only", "a\nb", "a\nb\n"},
		{"CRLF to LF", "a\r\nb\r\n", "a\nb\n"},
		{"BOM added", "a\n", "\xEF\xBB\xBFa\n"},
		{"blank line added", "a\nb\n", "a\n\nb\n"},
		{"x3 to x2", "x\nx\nx\n", "x\nx\n"},
		{"dup b added twice", "a\nb\n", "a\nb\nb\nb\n"},
		{"move", "1\n2\n3\n4\n", "3\n4\n1\n2\n"},
		{"new 3 lines", "", "a\nb\nc\n"},
		{"delete 3 lines", "a\nb\nc\n", ""},
		{"empty to empty", "", ""},
		{"empty to NL", "", "\n"},
		{"lone CR to LF", "a\rb\n", "a\nb\n"},
		{"invalid utf8", "\xff\xfe\n", "\xff\n"},
	}
	for _, c := range cs {
		r := Count([]byte(c.a), []byte(c.b))
		fmt.Fprintf(&log, "  %-20s %-16s -> %-16s removed=%d added=%d exact=%v\n", c.name, q([]byte(c.a)), q([]byte(c.b)), r.Removed, r.Added, !r.UpperBound)
	}
	for _, n := range []int{1000, 1001} {
		a := strings.Repeat("a\n", n) + strings.Repeat("b\n", n)
		b := strings.Repeat("b\n", n) + strings.Repeat("a\n", n)
		r := Count([]byte(a), []byte(b))
		fmt.Fprintf(&log, "  swap a^%d b^%d  removed=%d added=%d exact=%v D=%d\n", n, n, r.Removed, r.Added, !r.UpperBound, r.distance)
	}
	return log.String()
}
