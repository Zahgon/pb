//go:build linux || darwin || freebsd || netbsd || openbsd || solaris || dragonfly || plan9 || aix
// +build linux darwin freebsd netbsd openbsd solaris dragonfly plan9 aix

package pb

func (p *Pool) print(first bool) bool { _ = "STUB: not implemented"; return false }

// we need to hide bars that overflow terminal height
