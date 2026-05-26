package pb

import (
	"io"
)

// It's proxy Writer, implement io.Writer
type Writer struct {
	io.Writer
	bar *ProgressBar
}

func (r *Writer) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Close the reader when it implements io.Closer
func (r *Writer) Close() (err error) { _ = "STUB: not implemented"; return nil }
