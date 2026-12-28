package lightrig

import (
	"fmt"
	"slices"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// Driver says how lit each lamp is. Fill writes one level for each lamp
// of the slice for a time, every one of them, and the same time always
// gives the same levels.
type Driver interface {
	Fill(levels []float64, at time.Duration)
}

// Signals lights named lamps by signals. A lamp with no signal is dark.
type Signals struct {
	numbers []int
	signals []signal.Signal
}

// NewSignals puts each signal on the lamp of the rig that has its name.
// A name the rig does not have, or a nil signal, is refused.
func NewSignals(rig Rig, named map[string]signal.Signal) (Signals, error) {
	var driver Signals
	keys := make([]string, 0, len(named))
	for name := range named {
		keys = append(keys, name)
	}
	slices.Sort(keys)
	for _, name := range keys {
		number, found := rig.Number(name)
		if !found || named[name] == nil {
			return Signals{}, fmt.Errorf("%w: no lamp or signal for %q",
				ErrRig, name)
		}
		driver.numbers = append(driver.numbers, number)
		driver.signals = append(driver.signals, named[name])
	}
	return driver, nil
}

// Fill gives each named lamp its signal's value and the rest nought.
func (driver Signals) Fill(levels []float64, at time.Duration) {
	clear(levels)
	for index, number := range driver.numbers {
		if number < len(levels) {
			levels[number] = driver.signals[index].At(at)
		}
	}
}

// Part is a driver over a run of a rig's lamps: Count of them from
// First. Its driver numbers them from nought.
type Part struct {
	First, Count int
	Driver       Driver
}

// Joined is several drivers over parts of one rig. A lamp in no part is
// dark.
type Joined struct{ parts []Part }

// NewJoined joins parts of a rig of so many lamps. A part that runs off
// the rig, has no driver or shares a lamp with another is refused.
func NewJoined(lamps int, parts ...Part) (Joined, error) {
	sorted := slices.Clone(parts)
	slices.SortFunc(sorted, func(a, b Part) int { return a.First - b.First })
	next := 0
	for _, part := range sorted {
		if part.Driver == nil || part.Count <= 0 || part.First < next ||
			part.First > lamps-part.Count {
			return Joined{}, fmt.Errorf("%w: a part of %d from %d does "+
				"not fit", ErrRig, part.Count, part.First)
		}
		next = part.First + part.Count
	}
	return Joined{parts: sorted}, nil
}

// Fill lets each part's driver fill its own run.
func (joined Joined) Fill(levels []float64, at time.Duration) {
	clear(levels)
	for _, part := range joined.parts {
		end := min(part.First+part.Count, len(levels))
		if part.First < end {
			part.Driver.Fill(levels[part.First:end], at)
		}
	}
}
