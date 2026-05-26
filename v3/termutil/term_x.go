//go:build (linux || darwin || freebsd || netbsd || openbsd || solaris || dragonfly) && !appengine
// +build linux darwin freebsd netbsd openbsd solaris dragonfly
// +build !appengine

package termutil

import (
	"os"
	"syscall"
)

var (
	tty *os.File

	unlockSignals = []os.Signal{
		os.Interrupt, syscall.SIGQUIT, syscall.SIGTERM, syscall.SIGKILL,
	}
	oldState syscall.Termios
)

type window struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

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
func TerminalSize() (rows, cols int, err error) { _ = "STUB: not implemented"; return 0, 0, nil }

func lockEcho() error { _ = "STUB: not implemented"; return nil }

func unlockEcho() error { _ = "STUB: not implemented"; return nil }
