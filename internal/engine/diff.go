package engine

import "myedit/internal/codes"

const pairCells = 4000000
const countLimit = 2000

type Counts struct {
	Removed, Added int
	UpperBound     bool
	distance       int
}

type lineIDs map[string]int32

func (ids lineIDs) intern(s string) int32 {
	if id, ok := ids[s]; ok {
		return id
	}
	id := int32(len(ids))
	ids[s] = id
	return id
}

func (ids lineIDs) fromLines(lines []Line) []int32 {
	out := make([]int32, len(lines))
	for i, line := range lines {
		out[i] = ids.intern(line.Content)
	}
	return out
}

func (ids lineIDs) fromStrings(lines []string) []int32 {
	out := make([]int32, len(lines))
	for i, line := range lines {
		out[i] = ids.intern(line)
	}
	return out
}

func edges(a, b []int32) (prefix, suffix int) {
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	for suffix < len(a)-prefix && suffix < len(b)-prefix &&
		a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	return prefix, suffix
}

func sharedPositions(a, b []int32) (aPos, bPos []int) {
	if len(a) == 0 || len(b) == 0 {
		return nil, nil
	}
	aSet := make(map[int32]struct{})
	bSet := make(map[int32]struct{})
	for _, id := range a {
		aSet[id] = struct{}{}
	}
	for _, id := range b {
		bSet[id] = struct{}{}
	}
	for i, id := range a {
		if _, ok := bSet[id]; ok {
			aPos = append(aPos, i)
		}
	}
	for i, id := range b {
		if _, ok := aSet[id]; ok {
			bPos = append(bPos, i)
		}
	}
	return aPos, bPos
}

func pairLines(original []Line, newContent []string, term string, ids lineIDs, block int) ([]Line, *Error) {
	result := make([]Line, len(newContent))
	for i, content := range newContent {
		result[i] = Line{content, term}
	}
	mixed := false
	for _, line := range original {
		if line.Term != "" && line.Term != term {
			mixed = true
			break
		}
	}
	if !mixed {
		return result, nil
	}

	a, b := ids.fromLines(original), ids.fromStrings(newContent)
	p, s := edges(a, b)
	inherit := func(from, to int) {
		if original[from].Term != "" {
			result[to].Term = original[from].Term
		}
	}
	for i := 0; i < p; i++ {
		inherit(i, i)
	}
	for i := 1; i <= s; i++ {
		inherit(len(a)-i, len(b)-i)
	}

	aMid, bMid := a[p:len(a)-s], b[p:len(b)-s]
	aPos, bPos := sharedPositions(aMid, bMid)
	if len(aPos) == 0 || len(bPos) == 0 {
		return result, nil
	}
	if int64(len(aPos))*int64(len(bPos)) > pairCells {
		for _, i := range aPos {
			if end := original[p+i].Term; end != "" && end != term {
				return nil, &Error{Code: codes.ChangeTooLarge, Block: block}
			}
		}
		return result, nil
	}

	width := len(bPos) + 1
	lcs := make([]int32, (len(aPos)+1)*width)
	equal := func(i, j int) bool { return aMid[aPos[i]] == bMid[bPos[j]] }
	for i := len(aPos) - 1; i >= 0; i-- {
		for j := len(bPos) - 1; j >= 0; j-- {
			at := i*width + j
			if equal(i, j) {
				lcs[at] = 1 + lcs[at+width+1]
			} else {
				lcs[at] = max(lcs[at+1], lcs[at+width])
			}
		}
	}
	for i, j := 0, 0; i < len(aPos) && j < len(bPos); {
		at := i*width + j
		if equal(i, j) {
			inherit(p+aPos[i], p+bPos[j])
			i++
			j++
		} else if lcs[at+1] >= lcs[at+width] {
			j++
		} else {
			i++
		}
	}
	return result, nil
}

// Count compares only line contents. Undo may pass byte strings that are not UTF-8.
func Count(before, after []byte) Counts {
	ids := make(lineIDs)
	a, b := ids.fromLines(Parse(before).Lines), ids.fromLines(Parse(after).Lines)
	p, s := edges(a, b)
	a, b = a[p:len(a)-s], b[p:len(b)-s]
	aPos, bPos := sharedPositions(a, b)
	aShared, bShared := selectIDs(a, aPos), selectIDs(b, bPos)
	d, exact := myers(aShared, bShared, countLimit)
	if !exact {
		return Counts{Removed: len(a), Added: len(b), UpperBound: true}
	}
	common := (len(aShared) + len(bShared) - d) / 2
	return Counts{Removed: len(a) - common, Added: len(b) - common, distance: d}
}

func selectIDs(all []int32, positions []int) []int32 {
	out := make([]int32, len(positions))
	for i, p := range positions {
		out[i] = all[p]
	}
	return out
}

func myers(a, b []int32, limit int) (int, bool) {
	n, m := len(a), len(b)
	if n == 0 || m == 0 {
		return n + m, n+m <= limit
	}
	if n-m > limit || m-n > limit {
		return 0, false
	}
	off := limit + 1
	v := make([]int, 2*limit+3)
	for d := 0; d <= limit; d++ {
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || k != d && v[off+k-1] < v[off+k+1] {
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
