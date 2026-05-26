package pb

import (
	"io"
)

// It's proxy reader, implement io.Reader
type Reader struct {
	io.Reader
	bar *ProgressBar
}

func (r *Reader) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Close the reader when it implements io.Closer
func (r *Reader) Close() (err error) { _ = "STUB: not implemented"; return nil }
