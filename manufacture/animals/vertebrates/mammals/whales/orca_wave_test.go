// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"math"
	"testing"
)

// The crest runs to the tail: a joint a metre behind reaches a height a
// lag later than the joint in front of it.
//
//	tests: orcaWaveAt
//	behaviour: a joint a metre farther back repeats the swim wave one lag later
//	ft:id=manufacture.orca_wave.the_orca_wave_runs_to_the_tail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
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
//
//	tests: orcaWaveAt
//	behaviour: a joint does not repeat, a lag later, the wave of the joint behind it
//	ft:id=manufacture.orca_wave.the_orca_wave_does_not_run_to_the_head
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-08
func TestTheOrcaWaveDoesNotRunToTheHead(t *testing.T) {
	const front, behind = -1.0, -2.0 // two joints a metre apart, in metres
	phase := .5                      // any phase where the sine is not flat
	ahead := orcaWaveAt(phase, behind)
	later := orcaWaveAt(phase+orcaSwimLag*(front-behind), front)
	if math.Abs(ahead-later) < 1e-6 {
		t.Errorf("the front joint follows the one behind: %v and %v", ahead, later)
	}
}
