package main

import (
	"bytes"
	"sort"
	"unicode/utf8"
	"unsafe"
)

// Reference engine for docs/03_edit_engine_v1.md (probe only).

var bom = []byte{0xEF, 0xBB, 0xBF}

type Line struct {
	Content []byte
	Term    []byte // "", "\n", "\r\n"
}

type Doc struct {
	BOM   bool
	Lines []Line
}

// Parse splits bytes into lines. Only LF and CRLF end a line. A lone CR is content.
// Uses bytes.IndexByte, not bufio.Scanner (64 KiB token limit).
func Parse(b []byte) Doc {
	d := Doc{}
	if bytes.HasPrefix(b, bom) {
		d.BOM = true
		b = b[3:]
	}
	d.Lines = make([]Line, 0, bytes.Count(b, []byte{'\n'})+1)
	for len(b) > 0 {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			d.Lines = append(d.Lines, Line{Content: b, Term: nil})
			break
		}
		if i > 0 && b[i-1] == '\r' {
			d.Lines = append(d.Lines, Line{Content: b[:i-1], Term: []byte("\r\n")})
		} else {
			d.Lines = append(d.Lines, Line{Content: b[:i], Term: []byte("\n")})
		}
		b = b[i+1:]
	}
	return d
}

// CheckEncoding: UTF-8 validity and no NUL byte. BOM handled by caller semantics.
func CheckEncoding(b []byte) (bool, string) {
	if !utf8.Valid(b) {
		return false, "invalid-utf8"
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return false, "nul"
	}
	return true, ""
}

func FileNewline(d Doc) []byte {
	crlf, lf := 0, 0
	for _, l := range d.Lines {
		switch string(l.Term) {
		case "\r\n":
			crlf++
		case "\n":
			lf++
		}
	}
	if crlf > lf {
		return []byte("\r\n")
	}
	return []byte("\n")
}

type Block struct {
	Anchor [][]byte
	Repl   [][]byte
	Line   int // 0 = not given
}

type EngineErr struct {
	Code  string
	Block int
	Count int
	Line  int
	Lines []int
}

// find returns 0-based start indices of every (possibly overlapping) match. KMP over lines.
func find(lines []Line, anchor [][]byte) []int {
	k := len(anchor)
	if k == 0 || k > len(lines) {
		return nil
	}
	fail := make([]int, k)
	for i, j := 1, 0; i < k; i++ {
		for j > 0 && !bytes.Equal(anchor[i], anchor[j]) {
			j = fail[j-1]
		}
		if bytes.Equal(anchor[i], anchor[j]) {
			j++
		}
		fail[i] = j
	}
	var occ []int
	for i, j := 0, 0; i < len(lines); i++ {
		for j > 0 && !bytes.Equal(lines[i].Content, anchor[j]) {
			j = fail[j-1]
		}
		if bytes.Equal(lines[i].Content, anchor[j]) {
			j++
		}
		if j == k {
			occ = append(occ, i-k+1)
			j = fail[j-1]
		}
	}
	return occ
}

func first5(occ []int) []int {
	var r []int
	for i, o := range occ {
		if i == 5 {
			break
		}
		r = append(r, o+1)
	}
	return r
}

type span struct{ idx, s, e int }

// PairCells caps the middle table of Pair (lines x lines).
var PairCells = 4000000

// Pair aligns B to A by content. Returns for each B index the paired A index or -1.
// 1) common prefix, 2) common suffix, 3) drop middle lines whose content is absent
// on the other side, 4) suffix-LCS table on what is left; walk from the front:
// equal -> pair; else if L[i][j+1] >= L[i+1][j] skip B[j]; else skip A[i].
// If the table would exceed PairCells, the middle stays unpaired and the
// pairable middle A indices are returned as over (the caller decides).
func Pair(A, B [][]byte) ([]int, []int) {
	n, m := len(A), len(B)
	res := make([]int, m)
	for j := range res {
		res[j] = -1
	}
	p := 0
	for p < n && p < m && bytes.Equal(A[p], B[p]) {
		res[p] = p
		p++
	}
	s := 0
	for s < n-p && s < m-p && bytes.Equal(A[n-1-s], B[m-1-s]) {
		res[m-1-s] = n - 1 - s
		s++
	}
	inA := map[string]bool{}
	inB := map[string]bool{}
	for _, x := range A[p : n-s] {
		inA[string(x)] = true
	}
	for _, x := range B[p : m-s] {
		inB[string(x)] = true
	}
	var ai, bi []int
	for i := p; i < n-s; i++ {
		if inB[string(A[i])] {
			ai = append(ai, i)
		}
	}
	for j := p; j < m-s; j++ {
		if inA[string(B[j])] {
			bi = append(bi, j)
		}
	}
	N, M := len(ai), len(bi)
	if N == 0 || M == 0 {
		return res, nil
	}
	if int64(N)*int64(M) > int64(PairCells) {
		return res, ai
	}
	w := M + 1
	Lt := make([]int32, (N+1)*w)
	eq := func(i, j int) bool { return bytes.Equal(A[ai[i]], B[bi[j]]) }
	for i := N - 1; i >= 0; i-- {
		for j := M - 1; j >= 0; j-- {
			if eq(i, j) {
				Lt[i*w+j] = Lt[(i+1)*w+j+1] + 1
			} else if Lt[i*w+j+1] >= Lt[(i+1)*w+j] {
				Lt[i*w+j] = Lt[i*w+j+1]
			} else {
				Lt[i*w+j] = Lt[(i+1)*w+j]
			}
		}
	}
	i, j := 0, 0
	for i < N && j < M {
		if eq(i, j) {
			res[bi[j]] = ai[i]
			i++
			j++
		} else if Lt[i*w+j+1] >= Lt[(i+1)*w+j] {
			j++
		} else {
			i++
		}
	}
	return res, nil
}

func contents(ls []Line) [][]byte {
	r := make([][]byte, len(ls))
	for i, l := range ls {
		r[i] = l.Content
	}
	return r
}

// termsFor gives each new line its terminator: paired -> original term, else T.
// An original term that was empty (old last line) becomes T; the EOF rule runs later.
// Over the pairing cap: if a pairable middle original line has a terminator
// other than T, pairing would change bytes, so reject instead of guessing.
func termsFor(A []Line, R [][]byte, T []byte) ([]Line, *EngineErr) {
	pr, over := Pair(contents(A), R)
	for _, i := range over {
		if len(A[i].Term) > 0 && !bytes.Equal(A[i].Term, T) {
			return nil, &EngineErr{Code: "change-too-large"}
		}
	}
	out := make([]Line, len(R))
	for j, r := range R {
		t := T
		if pr[j] >= 0 && len(A[pr[j]].Term) > 0 {
			t = A[pr[j]].Term
		}
		out[j] = Line{Content: r, Term: t}
	}
	return out, nil
}

// Verify: the result must pass the encoding check and re-read as the same lines.
// An empty last line without terminator has no bytes; it is dropped before comparing.
func Verify(withBOM bool, lines []Line, out []byte) *EngineErr {
	if ok, _ := CheckEncoding(out); !ok {
		return &EngineErr{Code: "content-unrepresentable"}
	}
	want := lines
	if n := len(want); n > 0 && len(want[n-1].Content) == 0 && len(want[n-1].Term) == 0 {
		want = want[:n-1]
	}
	d := Parse(out)
	if d.BOM != withBOM || len(d.Lines) != len(want) {
		return &EngineErr{Code: "content-unrepresentable"}
	}
	for i := range want {
		if !bytes.Equal(d.Lines[i].Content, want[i].Content) {
			return &EngineErr{Code: "content-unrepresentable"}
		}
	}
	return nil
}

func Replace(orig []byte, blocks []Block) ([]byte, *EngineErr) {
	d := Parse(orig)
	var spans []span
	for bi, b := range blocks {
		if len(b.Anchor) == 0 {
			// 02 passes a zero-line anchor through; 03 rejects it here (proposal).
			return nil, &EngineErr{Code: "anchor-empty", Block: bi + 1}
		}
		occ := find(d.Lines, b.Anchor)
		if len(occ) == 0 {
			return nil, &EngineErr{Code: "anchor-not-found", Block: bi + 1}
		}
		start := -1
		if b.Line == 0 {
			if len(occ) > 1 {
				return nil, &EngineErr{Code: "anchor-ambiguous", Block: bi + 1, Count: len(occ), Lines: first5(occ)}
			}
			start = occ[0]
		} else {
			for _, o := range occ {
				if o+1 == b.Line {
					start = o
				}
			}
			if start < 0 {
				return nil, &EngineErr{Code: "line-mismatch", Block: bi + 1, Count: len(occ), Line: b.Line, Lines: first5(occ)}
			}
		}
		spans = append(spans, span{bi, start, start + len(b.Anchor)})
	}
	for i := range spans {
		for j := 0; j < i; j++ {
			if spans[i].s < spans[j].e && spans[j].s < spans[i].e {
				return nil, &EngineErr{Code: "blocks-overlap", Block: i + 1}
			}
		}
	}
	T := FileNewline(d)
	// Pair in request order so the reported block is the first in request order.
	newLines := make([][]Line, len(blocks))
	for _, sp := range spans {
		ls, e := termsFor(d.Lines[sp.s:sp.e], blocks[sp.idx].Repl, T)
		if e != nil {
			e.Block = sp.idx + 1
			return nil, e
		}
		newLines[sp.idx] = ls
	}
	sort.Slice(spans, func(a, b int) bool { return spans[a].s < spans[b].s })
	var out []Line
	pos := 0
	for _, sp := range spans {
		out = append(out, d.Lines[pos:sp.s]...)
		out = append(out, newLines[sp.idx]...)
		pos = sp.e
	}
	out = append(out, d.Lines[pos:]...)
	// A kept old last line that is no longer last needs a terminator.
	for i := 0; i+1 < len(out); i++ {
		if len(out[i].Term) == 0 {
			out[i].Term = T
		}
	}
	// EOF rule: result ends with a newline iff the original did.
	if n := len(d.Lines); n > 0 && len(d.Lines[n-1].Term) == 0 && len(out) > 0 {
		out[len(out)-1].Term = nil
	}
	res := render(d.BOM, out)
	if e := Verify(d.BOM, out, res); e != nil {
		return nil, e
	}
	return res, nil
}

func render(withBOM bool, lines []Line) []byte {
	var buf bytes.Buffer
	if withBOM {
		buf.Write(bom)
	}
	for _, l := range lines {
		buf.Write(l.Content)
		buf.Write(l.Term)
	}
	return buf.Bytes()
}

// Overwrite: BOM and file newline from the original. Lines paired with the original
// keep their terminators. Final newline from the request (02).
func Overwrite(orig []byte, content [][]byte, finalNL bool) ([]byte, *EngineErr) {
	d := Parse(orig)
	T := FileNewline(d)
	ls, e := termsFor(d.Lines, content, T)
	if e != nil {
		return nil, e
	}
	return finish(d.BOM, ls, T, finalNL)
}

func NewFile(content [][]byte, finalNL bool) ([]byte, *EngineErr) {
	ls := make([]Line, len(content))
	for i, c := range content {
		ls[i] = Line{c, []byte{'\n'}}
	}
	return finish(false, ls, []byte{'\n'}, finalNL)
}

func finish(withBOM bool, ls []Line, T []byte, finalNL bool) ([]byte, *EngineErr) {
	if n := len(ls); n > 0 {
		if finalNL {
			if len(ls[n-1].Term) == 0 {
				ls[n-1].Term = T
			}
		} else {
			ls[n-1].Term = nil
		}
	}
	res := render(withBOM, ls)
	if e := Verify(withBOM, ls, res); e != nil {
		return nil, e
	}
	return res, nil
}

// ---- change counts ----

var CAP = 2000

type CountInfo struct {
	Removed, Added int
	Exact          bool
	P, S, Elim, D  int
}

// Count compares line contents (terminator excluded, BOM excluded).
func Count(before, after []byte, capD int) CountInfo {
	a := Parse(before).Lines
	b := Parse(after).Lines
	n, m := len(a), len(b)
	p := 0
	for p < n && p < m && bytes.Equal(a[p].Content, b[p].Content) {
		p++
	}
	s := 0
	for s < n-p && s < m-p && bytes.Equal(a[n-1-s].Content, b[m-1-s].Content) {
		s++
	}
	am, bm := a[p:n-s], b[p:m-s]
	ids := make(map[string]int32, len(am)+len(bm))
	ai := make([]int32, len(am))
	bi := make([]int32, len(bm))
	id := func(x []byte) int32 {
		if v, ok := ids[string(x)]; ok { // lookup does not allocate
			return v
		}
		v := int32(len(ids))
		if len(x) == 0 {
			ids[""] = v
		} else {
			ids[unsafe.String(&x[0], len(x))] = v // zero-copy; buffers outlive the map
		}
		return v
	}
	for i, l := range am {
		ai[i] = id(l.Content)
	}
	for i, l := range bm {
		bi[i] = id(l.Content)
	}
	cA := make([]int32, len(ids))
	cB := make([]int32, len(ids))
	for _, x := range ai {
		cA[x]++
	}
	for _, x := range bi {
		cB[x]++
	}
	// Bag difference: lower bound, used when the exact value is too costly.
	bagR, bagA := 0, 0
	for i := range cA {
		if cA[i] > cB[i] {
			bagR += int(cA[i] - cB[i])
		} else {
			bagA += int(cB[i] - cA[i])
		}
	}
	ae := make([]int32, 0, len(ai))
	be := make([]int32, 0, len(bi))
	for _, x := range ai {
		if cB[x] > 0 {
			ae = append(ae, x)
		}
	}
	for _, x := range bi {
		if cA[x] > 0 {
			be = append(be, x)
		}
	}
	elim := (len(ai) - len(ae)) + (len(bi) - len(be))
	ci := CountInfo{P: p, S: s, Elim: elim}
	if dd, ok := myersD(ae, be, capD); ok {
		lcs := (len(ae) + len(be) - dd) / 2
		ci.Removed = len(am) - lcs
		ci.Added = len(bm) - lcs
		ci.Exact = true
		ci.D = dd
		return ci
	}
	_, _ = bagR, bagA
	// Upper bound: every middle line counts. removed+added==0 iff contents equal.
	ci.Removed = len(am)
	ci.Added = len(bm)
	return ci
}

// myersD returns the minimal edit distance if it is <= maxD.
func myersD(a, b []int32, maxD int) (int, bool) {
	n, m := len(a), len(b)
	if n+m == 0 {
		return 0, true
	}
	if maxD < 0 {
		return 0, false
	}
	off := maxD + 1
	v := make([]int, 2*maxD+3)
	for d := 0; d <= maxD; d++ {
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = v[off+k+1]
			} else {
				x = v[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = x
			if x >= n && y >= m {
				return d, true
			}
		}
	}
	return 0, false
}

// lcsDP is the plain O(nm) LCS used to cross-check Count.
func lcsDP(a, b []Line) int {
	n, m := len(a), len(b)
	prev := make([]int, m+1)
	cur := make([]int, m+1)
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if bytes.Equal(a[i-1].Content, b[j-1].Content) {
				cur[j] = prev[j-1] + 1
			} else if prev[j] >= cur[j-1] {
				cur[j] = prev[j]
			} else {
				cur[j] = cur[j-1]
			}
		}
		prev, cur = cur, prev
	}
	return prev[m]
}
