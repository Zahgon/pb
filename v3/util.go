package pb

import (
	"bytes"
	"regexp"
	//"unicode/utf8"
)

const (
	_KiB = 1024
	_MiB = 1048576
	_GiB = 1073741824
	_TiB = 1099511627776

	_kB = 1e3
	_MB = 1e6
	_GB = 1e9
	_TB = 1e12
)

var ctrlFinder = regexp.MustCompile("\x1b\x5b[0-9;]+\x6d")

func CellCount(s string) int { _ = "STUB: not implemented"; return 0 }

func StripString(s string, w int) string { _ = "STUB: not implemented"; return "" }

func StripStringToBuffer(s string, w int, buf *bytes.Buffer) { _ = "STUB: not implemented"; return }

func round(val float64) (newVal float64) { _ = "STUB: not implemented"; return 0 }

// Convert bytes to human readable string. Like a 2 MiB, 64.2 KiB, or 2 MB, 64.2 kB
// if useSIPrefix is set to true
func formatBytes(i int64, useSIPrefix bool) (result string) { _ = "STUB: not implemented"; return "" }
