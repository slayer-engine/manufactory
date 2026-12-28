// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package squid

import (
	"math"
	"testing"
)

// TestCheckPhaseBounds takes the phases a scene may give and refuses the
// ones that are not numbers or lie past the bound.
//
//	tests: CheckPhase
//	behaviour: squid phases up to the maximum either way pass, and NaN, infinity or twice that are refused
//	ft:id=manufacture.phase.check_phase_bounds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestCheckPhaseBounds(t *testing.T) {
	for _, phase := range []float64{0, -1.5, 3.14, maxPhase, -maxPhase} {
		if err := CheckPhase(phase); err != nil {
			t.Errorf("phase %v refused: %v", phase, err)
		}
	}
	for _, phase := range []float64{math.NaN(), math.Inf(1), math.Inf(-1),
		maxPhase * 2, -maxPhase * 2} {
		if err := CheckPhase(phase); err == nil {
			t.Errorf("phase %v accepted", phase)
		}
	}
}

// TestBookBuildRefusesWhatItDoesNotHold is the anti-test of the lookup: a
// nil book and a book without the species both refuse, and neither makes a
// thing.
//
//	tests: Book.Build
//	behaviour: a nil squid book and an unknown species are refused with no parts
//	ft:id=manufacture.phase.book_build_refuses_what_it_does_not_hold
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-30
func TestBookBuildRefusesWhatItDoesNotHold(t *testing.T) {
	var none *Book
	if parts, err := none.Build("humboldt-squid", 0); err == nil || parts != nil {
		t.Fatal("a nil book made a squid")
	}
	empty := &Book{}
	if parts, err := empty.Build("no-such-squid", 0); err == nil || parts != nil {
		t.Fatal("an unknown species made a squid")
	}
}
