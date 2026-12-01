//go:build !windows

package main

import "syscall"

// execBin replaces the cpm process with claude, so signals, the tty and the
// exit status all belong to claude directly.
func execBin(bin string, args, env []string) error {
	return syscall.Exec(bin, append([]string{"claude"}, args...), env)
}
