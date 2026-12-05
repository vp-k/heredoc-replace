package engine

import (
	"fmt"
	"strings"
	"testing"
)

func TestBlockScale(t *testing.T) {
	const rows = 4000
	lines := make([]string, rows)
	for i := range lines {
		lines[i] = fmt.Sprintf("line %04d", i+1)
	}
	original := []byte(strings.Join(lines, "\n") + "\n")
	for _, count := range []int{1, 10, 100, 1000} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			want := append([]string(nil), lines...)
			blocks := make([]Block, count)
			for i := range blocks {
				pos := i * (rows / count)
				want[pos] = "replacement " + want[pos]
				blocks[i] = Block{Anchor: []string{lines[pos]}, Repl: []string{want[pos]}}
			}
			r, err := Replace(original, blocks)
			if err != nil || r.Same || string(r.Bytes) != strings.Join(want, "\n")+"\n" {
				t.Fatalf("replace failed or produced different bytes: %v", err)
			}
			if r.Counts.Removed != count || r.Counts.Added != count || r.Counts.UpperBound {
				t.Fatalf("got counts %+v, want %d each", r.Counts, count)
			}
		})
	}
}

func TestByteIdenticalEdits(t *testing.T) {
	original := []byte("\xef\xbb\xbfa\r\nb\n")
	replace, err := Replace(original, []Block{{Anchor: []string{"a"}, Repl: []string{"a"}}})
	if err != nil || !replace.Same || replace.Counts != (Counts{}) {
		t.Fatalf("replace: %+v, %v", replace, err)
	}
	overwrite, err := Write(original, []string{"a", "b"}, false, true)
	if err != nil || !overwrite.Same || overwrite.Counts != (Counts{}) {
		t.Fatalf("overwrite: %+v, %v", overwrite, err)
	}
	create, err := Write(nil, nil, false, false)
	if err != nil || create.Same || create.Counts != (Counts{}) {
		t.Fatalf("create empty: %+v, %v", create, err)
	}
}
