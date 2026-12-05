package engine

import (
	"slices"
	"strings"
	"testing"

	"myedit/internal/codes"
)

func TestDiagnosticSearchUsesHintBeforeBudget(t *testing.T) {
	large := func(candidateLine int) string {
		lines := make([]string, 12000)
		filler := strings.Repeat("x", 1000)
		for i := range lines {
			lines[i] = filler
		}
		lines[candidateLine-1] = "\tvalue = 1"
		return strings.Join(lines, "\n") + "\n"
	}
	quality := strings.Split(strings.Repeat("other\n", 10), "\n")
	quality[0], quality[5] = "value = 1  ", "value = 9"
	outside := strings.Split(strings.Repeat("other\n", 20), "\n")
	outside[14] = "\tvalue = 1"
	for _, tc := range []struct {
		name, source, anchor string
		hint                 int
		want                 []int
		limited              bool
	}{
		{"explicit-line-budget", large(6001), "    value = 1", 6001, []int{6001}, true},
		{"nearby-line-budget", large(6002), "    value = 1", 6001, []int{6002}, true},
		{"equal-quality-distance", strings.Repeat("\tvalue = 1\n", 10), "    value = 1", 8, []int{8, 7, 9}, false},
		{"quality-before-distance", strings.Join(quality, "\n"), "value = 1", 6, []int{1, 6}, false},
		{"out-of-range-hint", strings.Join(outside, "\n"), "    value = 1", 999999999, []int{15}, false},
		{"no-hint-order", strings.Repeat("\tvalue = 1\n", 10), "    value = 1", 0, []int{1, 2, 3}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := []byte(tc.source)
			edit, problem := Replace(original, []Block{{Anchor: []string{tc.anchor}, Repl: []string{"changed"}, Line: tc.hint}})
			if problem == nil || problem.Code != codes.AnchorNotFound || len(edit.Bytes) != 0 || string(original) != tc.source {
				t.Fatalf("diagnostic applied an edit or changed the failure: %+v / %+v", edit, problem)
			}
			var lines []int
			for _, candidate := range problem.Candidates {
				lines = append(lines, candidate.Line)
			}
			if !slices.Equal(lines, tc.want) || strings.Contains(problem.Detail, "limited") != tc.limited {
				t.Fatalf("diagnostic locations = %v, want %v; detail=%q", lines, tc.want, problem.Detail)
			}
		})
	}
}

func TestNearMatchesNeverApply(t *testing.T) {
	for _, tc := range []struct {
		name, source, anchor, reason string
		line, anchorLine             int
	}{
		{"indentation", "header\n\tvalue = 1\n", "    value = 1", "indentation", 2, 1},
		{"trailing-space", "value = 1  \n", "value = 1", "trailing-whitespace", 1, 1},
		{"bom-in-anchor", "\xef\xbb\xbfvalue = 1\n", "\ufeffvalue = 1", "leading-bom", 1, 1},
		{"small-text-change", "timeout = 15\n", "timeout = 10", "similar-text", 1, 1},
		{"later-anchor-line", "header\n\tvalue = 1\n", "header\n    value = 1", "indentation", 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := []byte(tc.source)
			edit, problem := Replace(original, []Block{{Anchor: strings.Split(tc.anchor, "\n"), Repl: []string{"changed"}}})
			if problem == nil || problem.Code != codes.AnchorNotFound || len(edit.Bytes) != 0 || string(original) != tc.source || len(problem.Candidates) == 0 {
				t.Fatalf("near match applied or missing: %+v / %+v", edit, problem)
			}
			c := problem.Candidates[0]
			if c.Line != tc.line || c.AnchorLine != tc.anchorLine || c.Reason != tc.reason {
				t.Fatalf("wrong candidate: %+v", c)
			}
		})
	}
}

func TestDiagnosticBoundsAndLineHint(t *testing.T) {
	_, problem := Replace([]byte(strings.Repeat("\tvalue = 1\n", 10)), []Block{{Anchor: []string{"    value = 1"}, Repl: []string{"x"}}})
	if problem == nil || len(problem.Candidates) != 3 || problem.Candidates[0].Line != 1 || problem.Candidates[2].Line != 3 {
		t.Fatalf("unbounded or unstable candidates: %+v", problem)
	}
	_, problem = Replace([]byte(strings.Repeat("other\n", 20000)+"\tvalue = 1\n"), []Block{{Anchor: []string{"    value = 1"}, Repl: []string{"x"}, Line: 20001}})
	if problem == nil || len(problem.Candidates) == 0 || problem.Candidates[0].Line != 20001 || !strings.Contains(problem.Detail, "limited") {
		t.Fatalf("line hint was not used: %+v", problem)
	}
	_, problem = Replace([]byte(strings.Repeat("\tvalue = 1\n", 20000)), []Block{{Anchor: []string{"    value = 1"}, Repl: []string{"x"}}})
	if problem == nil || len(problem.Candidates) != 3 || !strings.Contains(problem.Detail, "limited") {
		t.Fatalf("scan limit missing: %+v", problem)
	}
	_, problem = Replace([]byte("x\n"), []Block{{Anchor: []string{strings.Repeat("a", diagnosticLineLimit+1)}, Repl: []string{"x"}}})
	if problem == nil || len(problem.Candidates) != 0 || !strings.Contains(problem.Detail, "limited") {
		t.Fatalf("oversized diagnostic input: %+v", problem)
	}
}
