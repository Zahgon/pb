package termutil

import (
	"errors"
	"sync"
)

var echoLocked bool
var echoLockMutex sync.Mutex
var errLocked = errors.New("terminal locked")
var autoTerminate = true

// AutoTerminate enables or disables automatic terminate signal catching.
// It's needed to restore the terminal state after the pool was used.
// By default, it's enabled.
func AutoTerminate(enable bool) { _ = "STUB: not implemented"; return }

// RawModeOn switches terminal to raw mode
func RawModeOn() (quit chan struct{}, err error) { _ = "STUB: not implemented"; return nil, nil }

// RawModeOff restore previous terminal state
func RawModeOff() (err error) { _ = "STUB: not implemented"; return nil }

// listen exit signals and restore terminal state
func catchTerminate(quit chan struct{}) { _ = "STUB: not implemented"; return }
