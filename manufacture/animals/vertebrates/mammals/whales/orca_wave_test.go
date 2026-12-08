package whales

import (
	"math"
	"testing"
)

// The crest runs to the tail: a joint a metre behind reaches a height a
// lag later than the joint in front of it.
func TestTheOrcaWaveRunsToTheTail(t *testing.T) {
	const front, behind = -1.0, -2.0 // two joints a metre apart, in metres
	for _, phase := range []float64{0, .5, 1, 2, 4} {
		ahead := orcaWaveAt(phase, front)
		later := orcaWaveAt(phase+orcaSwimLag*(front-behind), behind)
		if math.Abs(ahead-later) > 1e-12 {
			t.Errorf("phase %v: front %v, behind a lag later %v", phase, ahead, later)
		}
	}
}

// The anti-test: the crest does not run to the head, as it did until
// 2026-12-08, when the lag was added and not taken away.
func TestTheOrcaWaveDoesNotRunToTheHead(t *testing.T) {
	const front, behind = -1.0, -2.0 // two joints a metre apart, in metres
	phase := .5                      // any phase where the sine is not flat
	ahead := orcaWaveAt(phase, behind)
	later := orcaWaveAt(phase+orcaSwimLag*(front-behind), front)
	if math.Abs(ahead-later) < 1e-6 {
		t.Errorf("the front joint follows the one behind: %v and %v", ahead, later)
	}
}
