//go:build myedit_long

package engine

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"myedit/internal/codes"
)

func TestLongEngineResources(t *testing.T) {
	const key = "MYEDIT_TEST_ENGINE_RESOURCES"
	if name := os.Getenv(key); name != "" {
		start := time.Now()
		runResourceExample(t, name)
		elapsed := time.Since(start)
		peak, unit, err := peakMemory()
		if err != nil {
			fmt.Printf("MEASURE\t%.3f\tunavailable\t%s\n", float64(elapsed.Microseconds())/1000, unit)
		} else {
			fmt.Printf("MEASURE\t%.3f\t%d\t%s\n", float64(elapsed.Microseconds())/1000, peak, unit)
		}
		return
	}

	log, err := os.CreateTemp("", "myedit-engine-resources-*.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	t.Logf("measurements: %s", log.Name())
	fmt.Fprintln(log, "case\telapsed_ms\tpeak_memory\tunit\trepetition")
	for _, name := range []string{"max-bytes", "1000-blocks", "diff-at-2000", "mixed-pair-below", "mixed-pair-equal", "mixed-pair-above"} {
		t.Run(name, func(t *testing.T) {
			for i := 1; i <= 5; i++ {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
				cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLongEngineResources$")
				cmd.Env = append(os.Environ(), key+"="+name)
				out, err := cmd.CombinedOutput()
				timeout := ctx.Err() == context.DeadlineExceeded
				cancel()
				if timeout {
					fmt.Fprintf(log, "%s\t>600000\tunavailable\t-\t%d\n", name, i)
					return
				}
				if err != nil {
					t.Fatalf("%v\n%s", err, out)
				}
				for _, line := range strings.Split(string(out), "\n") {
					if value, ok := strings.CutPrefix(strings.TrimSuffix(line, "\r"), "MEASURE\t"); ok {
						fmt.Fprintf(log, "%s\t%s\t%d\n", name, value, i)
					}
				}
			}
		})
	}
	if err := log.Sync(); err != nil {
		t.Fatal(err)
	}
}

func runResourceExample(t *testing.T, name string) {
	t.Helper()
	switch name {
	case "max-bytes":
		raw := append(bytes.Repeat([]byte{'a'}, (32<<20)-2), '\n', 'z')
		checkCode(t, Validate(raw), "")
		r, err := Replace(raw, []Block{{Anchor: []string{"z"}, Repl: []string{"y"}}})
		if err != nil || len(r.Bytes) != 32<<20 || r.Bytes[len(r.Bytes)-1] != 'y' {
			t.Fatalf("size limit edit: %v", err)
		}
	case "1000-blocks":
		var source strings.Builder
		source.Grow(8000000)
		var blocks []Block
		for i := 0; i < 1000000; i++ {
			line := fmt.Sprintf("%06d", i)
			source.WriteString(line)
			source.WriteString("\r\n")
			if i%1000 == 0 {
				blocks = append(blocks, Block{Anchor: []string{line}, Repl: []string{"x" + line}})
			}
		}
		r, err := Replace([]byte(source.String()), blocks)
		if err != nil || r.Counts.Removed != 1000 || r.Counts.Added != 1000 || r.Counts.UpperBound {
			t.Fatalf("1000 blocks: %+v, %v", r.Counts, err)
		}
	case "diff-at-2000":
		a, b := strings.Repeat("a\n", 1000), strings.Repeat("b\n", 1000)
		if got := Count([]byte(a+b), []byte(b+a)); got.Removed != 1000 || got.Added != 1000 || got.UpperBound {
			t.Fatalf("diff result %+v", got)
		}
	case "mixed-pair-below":
		checkPairCap(t, 1999, 2001, true, "")
	case "mixed-pair-equal":
		checkPairCap(t, 2000, 2000, true, "")
	case "mixed-pair-above":
		checkPairCap(t, 41, 97561, true, codes.ChangeTooLarge)
	default:
		t.Fatalf("unknown resource case %q", name)
	}
}
