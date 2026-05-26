package pb

import (
	"fmt"
	"time"

	"github.com/VividCortex/ewma"
)

var speedAddLimit = time.Second / 2

type speed struct {
	ewma                  ewma.MovingAverage
	lastStateId           uint64
	prevValue, startValue int64
	prevTime, startTime   time.Time
}

func (s *speed) value(state *State) float64 { _ = "STUB: not implemented"; return 0 }

func (s *speed) reset(state *State) { _ = "STUB: not implemented"; return }

func (s *speed) absValue(state *State) float64 { _ = "STUB: not implemented"; return 0 }

func getSpeedObj(state *State) (s *speed) { _ = "STUB: not implemented"; return nil }

// ElementSpeed calculates current speed by EWMA
// Optionally can take one or two string arguments.
// First string will be used as value for format speed, default is "%s p/s".
// Second string will be used when speed not available, default is "? p/s"
// In template use as follows: {{speed .}} or {{speed . "%s per second"}} or {{speed . "%s ps" "..."}
var ElementSpeed ElementFunc = func(state *State, args ...string) string {
	sp := getSpeedObj(state).value(state)
	if sp == 0 {
		return argsHelper(args).getNotEmptyOr(1, "? p/s")
	}
	return fmt.Sprintf(argsHelper(args).getNotEmptyOr(0, "%s p/s"), state.Format(int64(round(sp))))
}
