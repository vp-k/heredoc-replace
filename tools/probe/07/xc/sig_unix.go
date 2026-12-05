//go:build unix

package main

import (
	"os"
	"os/signal"
	"syscall"
)

// Notify, not Ignore: Ignore sets SIG_IGN, which exec'd children inherit.
func stopSigpipe() { signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE) }
