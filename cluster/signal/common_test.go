// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// Compile-time checks that each kind of signal is one, and that Posed is
// an attitude signal.
var (
	_ signal.Signal         = signal.Const(0)
	_ signal.Signal         = signal.Ramp{}
	_ signal.Signal         = signal.Table{}
	_ signal.Signal         = signal.Map{}
	_ signal.Signal         = signal.Sum{}
	_ signal.Signal         = signal.Wobble{}
	_ signal.Signal         = signal.Lag{}
	_ signal.AttitudeSignal = signal.Posed{}
)

// floatTolerance is how far a result may stray from a value worked by
// hand. Picked by the cluster work, 2026-12-14: a float64 holds about
// sixteen figures, so a few dozen additions and one exponential leave an
// error near 1e-14, and 1e-12 is a hundred times that, yet far below any
// difference the tests look for.
const floatTolerance = 1e-12

// near is whether a value is within floatTolerance of what is wanted.
func near(got, want float64) bool {
	return math.Abs(got-want) <= floatTolerance
}

// within is whether a value is within a tolerance of what is wanted.
func within(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

// expectAt stops being quiet when a signal's value at a time is not what
// was worked out by hand.
func expectAt(test *testing.T, name string, sig signal.Signal,
	at time.Duration, want float64) {
	test.Helper()
	if got := sig.At(at); !near(got, want) {
		test.Errorf("%s at %v is %v, not %v", name, at, got, want)
	}
}

// expectRefused reports an error that is nil, or is not the package's
// sentinel, or, when a field is named, does not say that field.
func expectRefused(test *testing.T, name string, err error, field string) {
	test.Helper()
	if err == nil {
		test.Errorf("%s was not refused", name)
		return
	}
	if !errors.Is(err, signal.ErrSignal) {
		test.Errorf("%s: %q does not wrap ErrSignal", name, err)
	}
	if field != "" && !strings.Contains(strings.ToLower(err.Error()),
		strings.ToLower(field)) {
		test.Errorf("%s: %q does not say which field, %s", name, err, field)
	}
}

// expectAccepted reports an error where there should be none.
func expectAccepted(test *testing.T, name string, err error) {
	test.Helper()
	if err != nil {
		test.Errorf("%s was refused: %v", name, err)
	}
}

// sameAttitude is whether two attitudes agree in every part to within
// floatTolerance.
func sameAttitude(got, want signal.Attitude) bool {
	return near(got.Pitch, want.Pitch) && near(got.Roll, want.Roll) &&
		near(got.Heading, want.Heading) && near(got.AoA, want.AoA) &&
		near(got.Slip, want.Slip)
}
