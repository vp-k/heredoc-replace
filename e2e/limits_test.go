package e2e

import (
	"bytes"
	"context"
	"io"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRequestLimitsBeforeEOF(t *testing.T) {
	for _, tc := range []struct {
		limit, repeated string
		over            int
	}{
		{"bytes", "x", (64 << 20) + 1},
		{"lines", "\n", 2100001},
	} {
		t.Run(tc.limit, func(t *testing.T) {
			f := newFixture(t)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			cmd := f.command(ctx, release, nil, "", []string{"write", "large.txt"})
			cmd.Stdin = nil
			input, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer input.Close()
			var out, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			_, writeErr := io.Copy(input, strings.NewReader(strings.Repeat(tc.repeated, tc.over)))
			err = cmd.Wait() // Leave the writing end open until myedit exits.
			if writeErr != nil {
				t.Fatal(writeErr)
			}
			if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 21 || stderr.Len() != 0 ||
				!strings.Contains(out.String(), "\"code\":\"request-too-large\",\"detail\":\""+tc.limit+"\"") {
				t.Fatalf("exit %v, stdout %s, stderr %s", err, &out, &stderr)
			}
		})
	}
}
