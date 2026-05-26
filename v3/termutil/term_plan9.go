package termutil

import (
	"os"
	"syscall"
)

var (
	consctl *os.File

	// Plan 9 doesn't have syscall.SIGQUIT
	unlockSignals = []os.Signal{
		os.Interrupt, syscall.SIGTERM, syscall.SIGKILL,
	}
)

// TerminalWidth returns width of the terminal.
func TerminalWidth() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func lockEcho() error { _ = "STUB: not implemented"; return nil }

func unlockEcho() error { _ = "STUB: not implemented"; return nil }
