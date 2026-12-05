package main

import "golang.org/x/sys/unix"

func renameNoReplace(a, b string) error {
	return unix.RenameatxNp(unix.AT_FDCWD, a, unix.AT_FDCWD, b, unix.RENAME_EXCL)
}
