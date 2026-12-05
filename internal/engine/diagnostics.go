package engine

import (
	"slices"
	"strings"

	"myedit/internal/diagnostic"
)

const diagnosticStartLimit = 10000
const diagnosticWorkLimit = 1 << 20
const diagnosticAnchorLimit = 16
const diagnosticLineLimit = 4096

// This bounded search only explains failures. Its locations never enter the
// exact-match spans used to build the replacement.
func diagnoseAnchor(doc Doc, block Block) ([]diagnostic.Candidate, bool) {
	if len(block.Anchor) > diagnosticAnchorLimit {
		return nil, true
	}
	last := len(doc.Lines) - len(block.Anchor)
	if last < 0 {
		return nil, false
	}
	for _, line := range block.Anchor {
		if len(line) > diagnosticLineLimit {
			return nil, true
		}
	}
	first := 0
	if block.Line > 0 {
		first = min(max(0, block.Line-1-diagnosticStartLimit/2), max(0, last+1-diagnosticStartLimit))
	}
	end := min(last+1, first+diagnosticStartLimit)
	limited := first != 0 || end != last+1
	type ranked struct {
		candidate diagnostic.Candidate
		score     int
	}
	var best []ranked
	finish := func() []diagnostic.Candidate {
		var candidates []diagnostic.Candidate
		for _, item := range best {
			candidate := item.candidate
			candidate.Expected, candidate.Actual = diagnostic.PreviewPair(candidate.Expected, candidate.Actual)
			candidates = append(candidates, candidate)
		}
		return candidates
	}
	work := 0
	center := first
	if block.Line > 0 {
		center = min(max(block.Line-1, first), end-1)
	}
	// Visit the hint before spending the budget on more distant locations.
	// With no hint, starting at first keeps the original ascending traversal.
	left, right := center, center+1
	for left >= first || right < end {
		start := left
		if left < first || right < end && right-center < center-left {
			start = right
			right++
		} else {
			left--
		}
		mismatch, score, reason := -1, 0, ""
		for offset, expected := range block.Anchor {
			actual := doc.Lines[start+offset].Content
			if len(actual) > diagnosticLineLimit {
				limited = true
				mismatch = -1
				break
			}
			work += len(expected) + len(actual) + 1
			if work > diagnosticWorkLimit {
				return finish(), true
			}
			if expected == actual {
				continue
			}
			normalExpected, normalActual := diagnosticWhitespace(expected), diagnosticWhitespace(actual)
			kind := whitespaceReason(expected, actual)
			if normalExpected != normalActual {
				cost, close := closeText(normalExpected, normalActual)
				if !close {
					mismatch = -1
					break
				}
				score += cost
				kind = "similar-text"
			}
			if mismatch < 0 {
				mismatch = offset
				reason = kind
			}
		}
		if mismatch < 0 {
			continue
		}
		candidate := diagnostic.Candidate{Line: start + 1, AnchorLine: mismatch + 1, Reason: reason,
			Expected: block.Anchor[mismatch], Actual: doc.Lines[start+mismatch].Content}
		best = append(best, ranked{candidate, score})
		slices.SortFunc(best, func(a, b ranked) int {
			if a.score != b.score {
				return a.score - b.score
			}
			if block.Line > 0 {
				aDistance := lineDistance(a.candidate.Line, block.Line)
				bDistance := lineDistance(b.candidate.Line, block.Line)
				if aDistance != bDistance {
					return aDistance - bDistance
				}
			}
			return a.candidate.Line - b.candidate.Line
		})
		best = best[:min(len(best), 3)]
	}
	return finish(), limited
}

func lineDistance(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func diagnosticWhitespace(s string) string {
	s = strings.TrimPrefix(s, "\ufeff")
	return strings.Join(strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\t' }), " ")
}

func whitespaceReason(expected, actual string) string {
	switch {
	case strings.HasPrefix(expected, "\ufeff") || strings.HasPrefix(actual, "\ufeff"):
		return "leading-bom"
	case strings.TrimLeft(expected, " \t") == strings.TrimLeft(actual, " \t"):
		return "indentation"
	case strings.TrimRight(expected, " \t") == strings.TrimRight(actual, " \t"):
		return "trailing-whitespace"
	default:
		return "whitespace"
	}
}

func closeText(expected, actual string) (int, bool) {
	a, b := []rune(expected), []rune(actual)
	if min(len(a), len(b)) < 8 || max(len(a), len(b)) > 256 {
		return 0, false
	}
	prefix := 0
	for prefix < min(len(a), len(b)) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < min(len(a), len(b))-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}
	cost := max(len(a), len(b)) - prefix - suffix
	return cost, cost <= min(4, max(len(a), len(b))/5)
}
