//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
)

// execBin runs claude as a child process and exits with its status. Windows
// has no exec(2), so cpm stays alive as a thin parent: it shares the console,
// passes stdio straight through, and swallows Ctrl+C / Ctrl+Break so that
// only claude reacts to them (both processes receive console signals).
func execBin(bin string, args, env []string) error {
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)

	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = env
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		os.Exit(ee.ExitCode())
	}
	return err
}
