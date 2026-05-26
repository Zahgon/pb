//go:build (linux || darwin || freebsd || netbsd || openbsd || solaris || dragonfly || aix || zos) && (!appengine || !js)
// +build linux darwin freebsd netbsd openbsd solaris dragonfly aix zos
// +build !appengine !js

package pb

import (
	"errors"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

var ErrPoolWasStarted = errors.New("Bar pool was started")

var (
	echoLockMutex    sync.Mutex
	origTermStatePtr *unix.Termios
	tty              *os.File
	istty            bool
)

func init() {
	echoLockMutex.Lock()
	defer echoLockMutex.Unlock()

	var err error
	tty, err = os.Open("/dev/tty")
	istty = true
	if err != nil {
		tty = os.Stdin
		istty = false
	}
}

// terminalWidth returns width of the terminal.
func terminalWidth() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func lockEcho() (shutdownCh chan struct{}, err error) { _ = "STUB: not implemented"; return nil, nil }

func unlockEcho() error { _ = "STUB: not implemented"; return nil }

// listen exit signals and restore terminal state
func catchTerminate(shutdownCh chan struct{}) { _ = "STUB: not implemented"; return }
