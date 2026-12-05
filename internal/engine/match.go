package engine

import (
	"container/heap"
	"slices"

	"myedit/internal/codes"
)

type span struct {
	start, end, block int
}

func Replace(orig []byte, blocks []Block) (Edit, *Error) {
	if len(blocks) == 0 {
		return Edit{}, &Error{Code: codes.InternalError}
	}
	doc := Parse(orig)
	ids := make(lineIDs)
	original := ids.fromLines(doc.Lines)
	replacements := make([][]Line, len(blocks))
	spans := make([]span, 0, len(blocks))
	index := make(map[int32]matches)
	for i, id := range original {
		found := index[id]
		found.record(i + 1)
		index[id] = found
	}

	for i, block := range blocks {
		if block.Line < 0 || block.Line > 999999999 || !validLines(block.Anchor) || !validLines(block.Repl) {
			return Edit{}, &Error{Code: codes.InternalError}
		}
		if len(block.Anchor) == 0 {
			return Edit{}, &Error{Code: codes.AnchorEmpty, Block: i + 1}
		}
		found := search(original, ids.fromStrings(block.Anchor), index, block.Line)
		start, problem := found.choose(i+1, block.Line)
		if problem != nil {
			if problem.Code == codes.AnchorNotFound {
				var limited bool
				problem.Candidates, limited = diagnoseAnchor(doc, block)
				if len(problem.Candidates) != 0 {
					problem.Detail = "near matches are diagnostic only; no edit was applied"
				}
				if limited {
					problem.Detail = "diagnostic scan limited; near matches are advisory only; no edit was applied"
				}
			}
			return Edit{}, problem
		}
		spans = append(spans, span{start - 1, start - 1 + len(block.Anchor), i})
	}

	ordered := slices.Clone(spans)
	slices.SortFunc(ordered, func(a, b span) int { return a.start - b.start })
	if block := firstOverlap(ordered); block != 0 {
		return Edit{}, &Error{Code: codes.BlocksOverlap, Block: block}
	}

	term := newline(doc)
	for _, s := range spans {
		newLines, problem := pairLines(doc.Lines[s.start:s.end], blocks[s.block].Repl, term, ids, s.block+1)
		if problem != nil {
			return Edit{}, problem
		}
		replacements[s.block] = newLines
	}

	var lines []Line
	cursor := 0
	for _, s := range ordered {
		lines = append(lines, doc.Lines[cursor:s.start]...)
		lines = append(lines, replacements[s.block]...)
		cursor = s.end
	}
	lines = append(lines, doc.Lines[cursor:]...)
	noEOL := len(doc.Lines) > 0 && doc.Lines[len(doc.Lines)-1].Term == ""
	return finish(orig, doc.BOM, lines, noEOL, true)
}

type matches struct {
	count    int
	first    [5]int
	selected bool
}

func (m *matches) record(start int) {
	if m.count < len(m.first) {
		m.first[m.count] = start
	}
	m.count++
}

func (m matches) choose(block, wanted int) (int, *Error) {
	switch {
	case m.count == 0:
		return 0, &Error{Code: codes.AnchorNotFound, Block: block}
	case m.selected:
		return wanted, nil
	case wanted != 0:
		return 0, &Error{Code: codes.LineMismatch, Block: block, Count: m.count, Line: wanted, Lines: m.first[:min(m.count, 5)]}
	case m.count > 1:
		return 0, &Error{Code: codes.AnchorAmbiguous, Block: block, Count: m.count, Lines: m.first[:min(m.count, 5)]}
	default:
		return m.first[0], nil
	}
}

func search(original, anchor []int32, index map[int32]matches, wanted int) matches {
	var m matches
	if len(anchor) == 1 {
		m = index[anchor[0]]
		m.selected = wanted > 0 && wanted <= len(original) && original[wanted-1] == anchor[0]
		return m
	}
	if len(anchor) > len(original) {
		return m
	}
	fail := make([]int, len(anchor))
	for i, j := 1, 0; i < len(anchor); i++ {
		j = acceptID(anchor, fail, j, anchor[i])
		fail[i] = j
	}
	j := 0
	for i, id := range original {
		j = acceptID(anchor, fail, j, id)
		if j == len(anchor) {
			start := i - len(anchor) + 2
			m.record(start)
			m.selected = m.selected || start == wanted
			j = fail[j-1]
		}
	}
	return m
}

func acceptID(anchor []int32, fail []int, j int, id int32) int {
	for j > 0 && anchor[j] != id {
		j = fail[j-1]
	}
	if anchor[j] == id {
		j++
	}
	return j
}

// Spans are sorted by start. The lowest-numbered span still crossing the
// current start determines the earliest overlap that this span can report.
func firstOverlap(ordered []span) int {
	var active spanHeap
	first := len(ordered)
	for _, s := range ordered {
		for len(active) > 0 && active[0].end <= s.start {
			heap.Pop(&active)
		}
		if len(active) > 0 {
			first = min(first, max(s.block, active[0].block))
		}
		heap.Push(&active, s)
	}
	if first == len(ordered) {
		return 0
	}
	return first + 1
}

type spanHeap []span

func (h spanHeap) Len() int           { return len(h) }
func (h spanHeap) Less(i, j int) bool { return h[i].block < h[j].block }
func (h spanHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *spanHeap) Push(s any)        { *h = append(*h, s.(span)) }
func (h *spanHeap) Pop() any {
	last := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return last
}
