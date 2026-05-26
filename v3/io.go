package pb

import (
	"io"
)

// Reader it's a wrapper for given reader, but with progress handle
type Reader struct {
	io.Reader
	bar *ProgressBar
}

// Read reads bytes from wrapped reader and add amount of bytes to progress bar
func (r *Reader) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Close the wrapped reader when it implements io.Closer
func (r *Reader) Close() (err error) { _ = "STUB: not implemented"; return nil }

// Writer it's a wrapper for given writer, but with progress handle
type Writer struct {
	io.Writer
	bar *ProgressBar
}

// Write writes bytes to wrapped writer and add amount of bytes to progress bar
func (r *Writer) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Close the wrapped reader when it implements io.Closer
func (r *Writer) Close() (err error) { _ = "STUB: not implemented"; return nil }
