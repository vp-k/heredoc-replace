package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	mode := os.Getenv("PROBE_MODE")
	switch mode {
	case "panic":
		panic("probe panic")
	case "exit":
		n, _ := strconv.Atoi(os.Getenv("PROBE_EXIT"))
		os.Exit(n)
	case "lf":
		// full 3-byte char before LF, then truncated 2-byte and 1-byte lead sequences before LF
		os.Stdout.Write([]byte("A\xed\x95\x9c\nB\xed\x95\nC\xed\nD\n"))
		return
	case "json":
		b, _ := json.Marshal(map[string]string{"p": "\xed\x95\x9c<>& \x01\xff"})
		os.Stdout.Write(append(b, '\n'))
		fmt.Println(strconv.QuoteToASCII("\xed\x95\x9c \"q\" \\ \x01\xff\U0001F600"))
		return
	case "utf8":
		os.Stdout.Write([]byte("A\xed\x95\x9c\"B=\"\xed\x95\x9c\"\n"))
		return
	case "stdin":
		if os.Stdin == nil {
			fmt.Println("stdin-nil")
			return
		}
		fmt.Printf("fd=%d" + string(rune(10)), os.Stdin.Fd())
		fi, err := os.Stdin.Stat()
		if err != nil {
			fmt.Println("stat-err", err)
			return
		}
		m := fi.Mode()
		fmt.Printf("mode=%v chardev=%v namedpipe=%v regular=%v size=%d\n", m, m&os.ModeCharDevice != 0, m&os.ModeNamedPipe != 0, m.IsRegular(), fi.Size())
		if os.Getenv("PROBE_READ") == "1" {
			b, _ := io.ReadAll(os.Stdin)
			fmt.Printf("read=%d\n", len(b))
		}
		return
	}
	for i, a := range os.Args[1:] {
		fmt.Printf("%d [%s] %x\n", i, a, a)
	}
}
