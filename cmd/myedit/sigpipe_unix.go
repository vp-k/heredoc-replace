//go:build unix

package main

import (
	"os"
	"os/signal"
	"syscall"
)

func stopSigpipe() {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
}
