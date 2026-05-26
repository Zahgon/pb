//go:build appengine || js
// +build appengine js

package pb

// terminalWidth returns width of the terminal, which is not supported
// and should always failed on appengine classic which is a sandboxed PaaS.
func terminalWidth() (int, error) { _ = "STUB: not implemented"; return 0, nil }
