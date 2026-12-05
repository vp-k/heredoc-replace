// Probe for 07: cross compile with x/sys, SIGPIPE handling, buildinfo.
package main

import (
	"fmt"
	"os"
	"time"
)

var version = "dev"

func main() {
	stopSigpipe()
	if len(os.Args) > 1 && os.Args[1] == "rename" {
		fmt.Println(renameNoReplace(os.Args[2], os.Args[3]))
		return
	}
	time.Sleep(300 * time.Millisecond)
	_, err := fmt.Fprintln(os.Stdout, "fail - - written=no check=skipped code=bad-command version="+version)
	fmt.Fprintln(os.Stderr, "write err:", err)
	os.Exit(21)
}
