//go:build aix

package termutil

import (
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

var (
	tty *os.File

	unlockSignals = []os.Signal{
		os.Interrupt, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGKILL,
	}
)

func init() {
	var err error
	tty, err = os.Open("/dev/tty")
	if err != nil {
		tty = os.Stdin
	}
}

// TerminalWidth returns width of the terminal.
func TerminalWidth() (int, error) { _ = "STUB: not implemented"; return 0, nil }

// TerminalSize returns size of the terminal.
func TerminalSize() (int, int, error) { _ = "STUB: not implemented"; return 0, 0, nil }

var oldState unix.Termios

func lockEcho() error { _ = "STUB: not implemented"; return nil }

func unlockEcho() (err error) { _ = "STUB: not implemented"; return nil }
