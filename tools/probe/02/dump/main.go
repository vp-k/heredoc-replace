// dump reads stdin to EOF, saves the raw bytes to os.Args[1], and prints
// the stdin kind, the byte count, and a hex dump.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	kind := "unknown"
	if fi, err := os.Stdin.Stat(); err == nil {
		m := fi.Mode()
		switch {
		case m&os.ModeNamedPipe != 0:
			kind = "pipe"
		case m&os.ModeCharDevice != 0:
			kind = "char"
		case m.IsRegular():
			kind = "file"
		default:
			kind = m.String()
		}
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Println("read error:", err)
		os.Exit(1)
	}
	if len(os.Args) > 1 {
		if err := os.WriteFile(os.Args[1], b, 0o644); err != nil {
			fmt.Println("save error:", err)
			os.Exit(1)
		}
	}
	var sb strings.Builder
	for i, c := range b {
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "%02X", c)
	}
	fmt.Printf("kind=%s len=%d\n%s\n", kind, len(b), sb.String())
}
