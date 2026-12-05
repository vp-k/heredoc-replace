package diagnostic

import (
	"strconv"
	"strings"
)

// Candidate is an advisory location, never an instruction to apply an edit.
type Candidate struct {
	Line       int    `json:"line"`
	AnchorLine int    `json:"anchor_line"`
	Reason     string `json:"reason"`
	Expected   string `json:"expected"`
	Actual     string `json:"actual"`
}

// PreviewPair keeps the first differing rune visible in aligned previews.
// Omission marks count toward the 80-rune limit. Bounded pairs pass through
// unchanged, so an output guard can safely process an engine preview again.
func PreviewPair(expected, actual string) (string, string) {
	const limit = 80
	a, b := []rune(expected), []rune(actual)
	if max(len(a), len(b)) <= limit {
		return expected, actual
	}
	difference := 0
	for difference < min(len(a), len(b)) && a[difference] == b[difference] {
		difference++
	}
	start := max(0, difference-24)
	capacity := limit
	if start > 0 {
		capacity -= 3
	}
	if max(len(a), len(b)) > start+capacity {
		capacity -= 3
	}
	end := start + capacity
	clip := func(text []rune) string {
		prefix, suffix := "", ""
		if start > 0 {
			prefix = "..."
		}
		if len(text) > end {
			suffix = "..."
		}
		return prefix + string(text[start:min(end, len(text))]) + suffix
	}
	return clip(a), clip(b)
}

func Clip(s string, runes int) string {
	n := 0
	for index := range s {
		if n == runes {
			return s[:index] + "..."
		}
		n++
	}
	return s
}

// Quote bounds the escaped ASCII preview, including the surrounding quotes.
func Quote(s string, limit int) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range s {
		part := strconv.QuoteToASCII(string(r))
		part = part[1 : len(part)-1]
		if out.Len()+len(part)+4 > limit {
			out.WriteString("...")
			break
		}
		out.WriteString(part)
	}
	out.WriteByte('"')
	return out.String()
}
