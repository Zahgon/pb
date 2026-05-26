package pb

import (
	"bytes"
	"io"
	"sync"
	"text/template"
	"time"

	"github.com/mattn/go-isatty"

	"github.com/cheggaaa/pb/v3/termutil"
)

// Version of ProgressBar library
const Version = "3.0.8"

type key int

const (
	// Bytes means we're working with byte sizes. Numbers will print as Kb, Mb, etc
	// bar.Set(pb.Bytes, true)
	Bytes key = 1 << iota

	// Use SI bytes prefix names (kB, MB, etc) instead of IEC prefix names (KiB, MiB, etc)
	SIBytesPrefix

	// Terminal means we're will print to terminal and can use ascii sequences
	// Also we're will try to use terminal width
	Terminal

	// Static means progress bar will not update automaticly
	Static

	// ReturnSymbol - by default in terminal mode it's '\r'
	ReturnSymbol

	// Color by default is true when output is tty, but you can set to false for disabling colors
	Color

	// Hide the progress bar when finished, rather than leaving it up. By default it's false.
	CleanOnFinish

	// Round elapsed time to this precision. Defaults to time.Second.
	TimeRound
)

const (
	defaultBarWidth    = 100
	defaultRefreshRate = time.Millisecond * 200
)

// New creates new ProgressBar object
func New(total int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// New64 creates new ProgressBar object using int64 as total
func New64(total int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// StartNew starts new ProgressBar with Default template
func StartNew(total int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Start64 starts new ProgressBar with Default template. Using int64 as total.
func Start64(total int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

var (
	terminalWidth    = termutil.TerminalWidth
	isTerminal       = isatty.IsTerminal
	isCygwinTerminal = isatty.IsCygwinTerminal
)

// ProgressBar is the main object of bar
type ProgressBar struct {
	current, total int64
	width          int
	maxWidth       int
	mu             sync.RWMutex
	rm             sync.Mutex
	vars           map[interface{}]interface{}
	elements       map[string]Element
	output         io.Writer
	coutput        io.Writer
	nocoutput      io.Writer
	startTime      time.Time
	refreshRate    time.Duration
	tmpl           *template.Template
	state          *State
	buf            *bytes.Buffer
	ticker         *time.Ticker
	finish         chan struct{}
	finished       bool
	configured     bool
	err            error
}

func (pb *ProgressBar) configure() { _ = "STUB: not implemented"; return }

// Start starts the bar
func (pb *ProgressBar) Start() *ProgressBar { _ = "STUB: not implemented"; return nil }

func (pb *ProgressBar) writer(finish chan struct{}) { _ = "STUB: not implemented"; return }

// Write performs write to the output
func (pb *ProgressBar) Write() *ProgressBar { _ = "STUB: not implemented"; return nil }

func (pb *ProgressBar) write(finish bool) { _ = "STUB: not implemented"; return }

// "Wipe out" progress bar by overwriting one line with blanks

// Total return current total bar value
func (pb *ProgressBar) Total() int64 { _ = "STUB: not implemented"; return 0 }

// SetTotal sets the total bar value
func (pb *ProgressBar) SetTotal(value int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// AddTotal adds to the total bar value
func (pb *ProgressBar) AddTotal(value int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// SetCurrent sets the current bar value
func (pb *ProgressBar) SetCurrent(value int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Current return current bar value
func (pb *ProgressBar) Current() int64 { _ = "STUB: not implemented"; return 0 }

// Add adding given int64 value to bar value
func (pb *ProgressBar) Add64(value int64) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Add adding given int value to bar value
func (pb *ProgressBar) Add(value int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Increment atomically increments the progress
func (pb *ProgressBar) Increment() *ProgressBar {
	_ = "STUB: not implemented"

	// Set sets any value by any key
	return nil
}

func (pb *ProgressBar) Set(key, value interface{}) *ProgressBar {
	_ = "STUB: not implemented"
	return nil
}

// Get return value by key
func (pb *ProgressBar) Get(key interface{}) interface{} { _ = "STUB: not implemented"; return nil }

// GetBool return value by key and try to convert there to boolean
// If value doesn't set or not boolean - return false
func (pb *ProgressBar) GetBool(key interface{}) bool { _ = "STUB: not implemented"; return false }

// SetWidth sets the bar width
// When given value <= 0 would be using the terminal width (if possible) or default value.
func (pb *ProgressBar) SetWidth(width int) *ProgressBar { _ = "STUB: not implemented"; return nil }

// SetMaxWidth sets the bar maximum width
// When given value <= 0 would be using the terminal width (if possible) or default value.
func (pb *ProgressBar) SetMaxWidth(maxWidth int) *ProgressBar {
	_ = "STUB: not implemented"
	return nil
}

// Width return the bar width
// It's current terminal width or settled over 'SetWidth' value.
func (pb *ProgressBar) Width() (width int) { _ = "STUB: not implemented"; return 0 }

func (pb *ProgressBar) SetRefreshRate(dur time.Duration) *ProgressBar {
	_ = "STUB: not implemented"
	return nil
}

// SetWriter sets the io.Writer. Bar will write in this writer
// By default this is os.Stderr
func (pb *ProgressBar) SetWriter(w io.Writer) *ProgressBar { _ = "STUB: not implemented"; return nil }

// StartTime return the time when bar started
func (pb *ProgressBar) StartTime() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// Format convert int64 to string according to the current settings
func (pb *ProgressBar) Format(v int64) string { _ = "STUB: not implemented"; return "" }

// Finish stops the bar
func (pb *ProgressBar) Finish() *ProgressBar { _ = "STUB: not implemented"; return nil }

// IsStarted indicates progress bar state
func (pb *ProgressBar) IsStarted() bool { _ = "STUB: not implemented"; return false }

// IsFinished indicates progress bar is finished
func (pb *ProgressBar) IsFinished() bool { _ = "STUB: not implemented"; return false }

// SetTemplateString sets ProgressBar tempate string and parse it
func (pb *ProgressBar) SetTemplateString(tmpl string) *ProgressBar {
	_ = "STUB: not implemented"
	return nil
}

// SetTemplateString sets ProgressBarTempate and parse it
func (pb *ProgressBar) SetTemplate(tmpl ProgressBarTemplate) *ProgressBar {
	_ = "STUB: not implemented"
	return nil
}

// NewProxyReader creates a wrapper for given reader, but with progress handle
// Takes io.Reader or io.ReadCloser
// Also, it automatically switches progress bar to handle units as bytes
func (pb *ProgressBar) NewProxyReader(r io.Reader) *Reader { _ = "STUB: not implemented"; return nil }

// NewProxyWriter creates a wrapper for given writer, but with progress handle
// Takes io.Writer or io.WriteCloser
// Also, it automatically switches progress bar to handle units as bytes
func (pb *ProgressBar) NewProxyWriter(r io.Writer) *Writer { _ = "STUB: not implemented"; return nil }

func (pb *ProgressBar) render() (result string, width int) { _ = "STUB: not implemented"; return "", 0 }

// no adaptive elements

// SetErr sets error to the ProgressBar
// Error will be available over Err()
func (pb *ProgressBar) SetErr(err error) *ProgressBar { _ = "STUB: not implemented"; return nil }

// Err return possible error
// When all ok - will be nil
// May contain template.Execute errors
func (pb *ProgressBar) Err() error { _ = "STUB: not implemented"; return nil }

// String return currrent string representation of ProgressBar
func (pb *ProgressBar) String() string { _ = "STUB: not implemented"; return "" }

// ProgressElement implements Element interface
func (pb *ProgressBar) ProgressElement(s *State, args ...string) string {
	_ = "STUB: not implemented"
	return ""
}

// State represents the current state of bar
// Need for bar elements
type State struct {
	*ProgressBar

	id                     uint64
	total, current         int64
	width, adaptiveElWidth int
	finished, adaptive     bool
	time                   time.Time

	recalc []Element
}

// Id it's the current state identifier
// - incremental
// - starts with 1
// - resets after finish/start
func (s *State) Id() uint64 {
	_ = "STUB: not implemented"

	// Total it's bar int64 total
	return 0
}

func (s *State) Total() int64 {
	_ = "STUB: not implemented"

	// Value it's current value
	return 0
}

func (s *State) Value() int64 {
	_ = "STUB: not implemented"

	// Width of bar
	return 0
}

func (s *State) Width() int {
	_ = "STUB: not implemented"

	// AdaptiveElWidth - adaptive elements must return string with given cell count (when AdaptiveElWidth > 0)
	return 0
}

func (s *State) AdaptiveElWidth() int { _ = "STUB: not implemented"; return 0 }

// IsAdaptiveWidth returns true when element must be shown as adaptive
func (s *State) IsAdaptiveWidth() bool {
	_ = "STUB: not implemented"

	// IsFinished return true when bar is finished
	return false
}

func (s *State) IsFinished() bool {
	_ = "STUB: not implemented"

	// IsFirst return true only in first render
	return false
}

func (s *State) IsFirst() bool {
	_ = "STUB: not implemented"

	// Time when state was created
	return false
}

func (s *State) Time() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }
