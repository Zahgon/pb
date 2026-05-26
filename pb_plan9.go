package pb

import (
	"errors"
	"os"
	"sync"
)

var ErrPoolWasStarted = errors.New("Bar pool was started")

var (
	echoLockMutex sync.Mutex
	consctl       *os.File
)

// terminalWidth returns width of the terminal.
func terminalWidth() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func lockEcho() (shutdownCh chan struct{}, err error) { _ = "STUB: not implemented"; return nil, nil }

func unlockEcho() error { _ = "STUB: not implemented"; return nil }

// listen exit signals and restore terminal state
func catchTerminate(shutdownCh chan struct{}) { _ = "STUB: not implemented"; return }
