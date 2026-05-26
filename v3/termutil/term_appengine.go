//go:build appengine
// +build appengine

package termutil

// terminalWidth returns width of the terminal, which is not supported
// and should always failed on appengine classic which is a sandboxed PaaS.
func TerminalWidth() (int, error) { _ = "STUB: not implemented"; return 0, nil }
