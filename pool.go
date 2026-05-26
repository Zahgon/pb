//go:build linux || darwin || freebsd || netbsd || openbsd || solaris || dragonfly || windows || plan9 || aix || zos
// +build linux darwin freebsd netbsd openbsd solaris dragonfly windows plan9 aix zos

package pb

import (
	"io"
	"sync"
	"time"
)

// Create and start new pool with given bars
// You need call pool.Stop() after work
func StartPool(pbs ...*ProgressBar) (pool *Pool, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewPool initialises a pool with progress bars, but
// doesn't start it. You need to call Start manually
func NewPool(pbs ...*ProgressBar) (pool *Pool) { _ = "STUB: not implemented"; return nil }

type Pool struct {
	Output        io.Writer
	RefreshRate   time.Duration
	bars          []*ProgressBar
	lastBarsCount int
	shutdownCh    chan struct{}
	workerCh      chan struct{}
	m             sync.Mutex
	finishOnce    sync.Once
}

// Add progress bars.
func (p *Pool) Add(pbs ...*ProgressBar) { _ = "STUB: not implemented"; return }

func (p *Pool) Start() (err error) { _ = "STUB: not implemented"; return nil }

func (p *Pool) writer() { _ = "STUB: not implemented"; return }

// Stop Restore terminal state and close pool
func (p *Pool) Stop() error { _ = "STUB: not implemented"; return nil }

// Wait for the worker to complete
