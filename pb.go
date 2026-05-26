// Simple console progress bars
package pb

import (
	"io"
	"sync"
	"time"
)

// Current version
const Version = "1.0.29"

const (
	// Default refresh rate - 200ms
	DEFAULT_REFRESH_RATE = time.Millisecond * 200
	FORMAT               = "[=>-]"
)

// DEPRECATED
// variables for backward compatibility, from now do not work
// use pb.Format and pb.SetRefreshRate
var (
	DefaultRefreshRate                         = DEFAULT_REFRESH_RATE
	BarStart, BarEnd, Empty, Current, CurrentN string
)

// Create new progress bar object
func New(total int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Create new progress bar object using int64 as total
func New64(total int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Create new object and start
func StartNew(total int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Callback for custom output
// For example:
//
//	bar.Callback = func(s string) {
//	    mySuperPrint(s)
//	}
type Callback func(out string)

type ProgressBar struct {
	current  int64 // current must be first member of struct (https://code.google.com/p/go/issues/detail?id=5278)
	previous int64

	Total                            int64
	RefreshRate                      time.Duration
	ShowPercent, ShowCounters        bool
	ShowSpeed, ShowTimeLeft, ShowBar bool
	ShowFinalTime, ShowElapsedTime   bool
	HideCountersTotal                bool
	Output                           io.Writer
	Callback                         Callback
	NotPrint                         bool
	Units                            Units
	Width                            int
	ForceWidth                       bool
	ManualUpdate                     bool
	AutoStat                         bool

	// Default width for the time box.
	UnitsWidth   int
	TimeBoxWidth int

	finishOnce sync.Once //Guards isFinish
	finish     chan struct{}
	isFinish   bool

	startTime  time.Time
	startValue int64

	changeTime time.Time

	prefix, postfix string

	mu        sync.Mutex
	lastPrint string

	BarStart string
	BarEnd   string
	Empty    string
	Current  string
	CurrentN string

	AlwaysUpdate bool
}

// Start print
func (pb *ProgressBar) Start() *ProgressBar { _ = "STUB: not implemented"; return nil }

// Initial printing of the bar before running the bar refresher.

// Increment current value
func (pb *ProgressBar) Increment() int {
	_ = "STUB: not implemented"

	// Get current value
	return 0
}

func (pb *ProgressBar) Get() int64 { _ = "STUB: not implemented"; return 0 }

// Set current value
func (pb *ProgressBar) Set(current int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Set64 sets the current value as int64
func (pb *ProgressBar) Set64(current int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Add to current value
func (pb *ProgressBar) Add(add int) int { _ = "STUB: not implemented"; return 0 }

func (pb *ProgressBar) Add64(add int64) int64 { _ = "STUB: not implemented"; return 0 }

// Set prefix string
func (pb *ProgressBar) Prefix(prefix string) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Set postfix string
func (pb *ProgressBar) Postfix(postfix string) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Set custom format for bar
// Example: bar.Format("[=>_]")
// Example: bar.Format("[\x00=\x00>\x00-\x00]") // \x00 is the delimiter
func (pb *ProgressBar) Format(format string) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Set bar refresh rate
func (pb *ProgressBar) SetRefreshRate(rate time.Duration) *ProgressBar {
	_ = "STUB: not implemented"
	return nil
}

// Set units
// bar.SetUnits(U_NO) - by default
// bar.SetUnits(U_BYTES) - for Mb, Kb, etc
func (pb *ProgressBar) SetUnits(units Units) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Set max width, if width is bigger than terminal width, will be ignored
func (pb *ProgressBar) SetMaxWidth(width int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Set bar width
func (pb *ProgressBar) SetWidth(width int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// End print
func (pb *ProgressBar) Finish() {
	_ = "STUB: not implemented"
	// Protect multiple calls
	return
}

// IsFinished return boolean
func (pb *ProgressBar) IsFinished() bool { _ = "STUB: not implemented"; return false }

// End print and write string 'str'
func (pb *ProgressBar) FinishPrint(str string) { _ = "STUB: not implemented"; return }

// implement io.Writer
func (pb *ProgressBar) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// implement io.Reader
func (pb *ProgressBar) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Create new proxy reader over bar
// Takes io.Reader or io.ReadCloser
func (pb *ProgressBar) NewProxyReader(r io.Reader) *Reader { _ = "STUB: not implemented"; return nil }

// Create new proxy writer over bar
// Takes io.Writer or io.WriteCloser
func (pb *ProgressBar) NewProxyWriter(r io.Writer) *Writer { _ = "STUB: not implemented"; return nil }

func (pb *ProgressBar) write(total, current int64) { _ = "STUB: not implemented"; return }

// percents

// counters

// time left

// speed

// bar

// check len

// and print!

// GetTerminalWidth - returns terminal width for all platforms.
func GetTerminalWidth() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (pb *ProgressBar) GetWidth() int { _ = "STUB: not implemented"; return 0 }

// Write the current state of the progressbar
func (pb *ProgressBar) Update() { _ = "STUB: not implemented"; return }

// String return the last bar print
func (pb *ProgressBar) String() string { _ = "STUB: not implemented"; return "" }

// SetTotal atomically sets new total count
func (pb *ProgressBar) SetTotal(total int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// SetTotal64 atomically sets new total count
func (pb *ProgressBar) SetTotal64(total int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Reset bar and set new total count
// Does effect only on finished bar
func (pb *ProgressBar) Reset(total int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Internal loop for refreshing the progressbar
func (pb *ProgressBar) refresher() { _ = "STUB: not implemented"; return }
