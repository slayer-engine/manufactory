// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// theSecondFive is the time the attitude tests ask at. Picked by the
// cluster work, 2026-12-14: five seconds is half way along the ten-second
// ramp and table below, so the values at it are easy to work by hand.
const theSecondFive = 5 * time.Second

// aPosed is a posed attitude with a different kind of signal for each
// part, so that a part read from the wrong signal shows. Picked by the
// cluster work, 2026-12-14: every part has a different value at five
// seconds (5, -10, 270.5, 2 and 3.5), and none is nought.
func aPosed() signal.Posed {
	return signal.Posed{
		Pitch:   signal.Ramp{From: 0, To: 10, Over: 10 * time.Second},
		Roll:    signal.Ramp{From: 0, To: -20, Over: 10 * time.Second},
		Heading: signal.Const(270.5),
		AoA: signal.Table{
			Times:  []time.Duration{0, 10 * time.Second},
			Values: []float64{0, 4},
		},
		Slip: signal.Map{Of: signal.Const(1.5), Scale: 2, Offset: 0.5},
	}
}

// TestEachPartOfAPosedAttitudeComesFromItsOwnSignal
//
//	tests: Posed.At
//	behaviour: each of the five parts is the value of its own signal at the time
//	added: 2026-12-14
//
//	ft:id=cluster.signal.attitude.each_part_of_a_posed_attitude_comes_from_its_own_signal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEachPartOfAPosedAttitudeComesFromItsOwnSignal(test *testing.T) {
	// Worked, at 5s:
	//   Pitch:   ramp 0 to 10 over 10s, half way, 5
	//   Roll:    ramp 0 to -20 over 10s, half way, -10
	//   Heading: constant 270.5
	//   AoA:     table (0, 0) to (10s, 4), half way, 2
	//   Slip:    1.5*2 + 0.5 = 3.5
	want := signal.Attitude{Pitch: 5, Roll: -10, Heading: 270.5, AoA: 2,
		Slip: 3.5}
	got := aPosed().At(theSecondFive)
	if !sameAttitude(got, want) {
		test.Errorf("attitude at 5s is %+v, not %+v", got, want)
	}
}

// TestChangingOneSignalOfAPosedAttitudeChangesOnlyItsPart
//
//	tests: Posed.At
//	behaviour: replacing one part's signal changes that part alone, none of the others
//	anti-test of: TestEachPartOfAPosedAttitudeComesFromItsOwnSignal
//	added: 2026-12-14
//
//	ft:id=cluster.signal.attitude.changing_one_signal_of_a_posed_attitude_changes_only_its_part
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestChangingOneSignalOfAPosedAttitudeChangesOnlyItsPart(
	test *testing.T) {
	// Worked: take the attitude above, {5, -10, 270.5, 2, 3.5} at 5s, and
	// put a constant 100 in one part. That part becomes 100 and the
	// other four stay as they were. A posed attitude that read a part
	// from another part's signal, or from the same one for two parts,
	// would change two parts, or none.
	const replaced = 100.0 // picked, 2026-12-14: no part's value is near it
	base := signal.Attitude{Pitch: 5, Roll: -10, Heading: 270.5, AoA: 2,
		Slip: 3.5}
	cases := []struct {
		name   string
		change func(*signal.Posed)
		want   signal.Attitude
	}{
		{"Pitch", func(p *signal.Posed) { p.Pitch = signal.Const(replaced) },
			signal.Attitude{Pitch: replaced, Roll: base.Roll,
				Heading: base.Heading, AoA: base.AoA, Slip: base.Slip}},
		{"Roll", func(p *signal.Posed) { p.Roll = signal.Const(replaced) },
			signal.Attitude{Pitch: base.Pitch, Roll: replaced,
				Heading: base.Heading, AoA: base.AoA, Slip: base.Slip}},
		{"Heading", func(p *signal.Posed) {
			p.Heading = signal.Const(replaced)
		},
			signal.Attitude{Pitch: base.Pitch, Roll: base.Roll,
				Heading: replaced, AoA: base.AoA, Slip: base.Slip}},
		{"AoA", func(p *signal.Posed) { p.AoA = signal.Const(replaced) },
			signal.Attitude{Pitch: base.Pitch, Roll: base.Roll,
				Heading: base.Heading, AoA: replaced, Slip: base.Slip}},
		{"Slip", func(p *signal.Posed) { p.Slip = signal.Const(replaced) },
			signal.Attitude{Pitch: base.Pitch, Roll: base.Roll,
				Heading: base.Heading, AoA: base.AoA, Slip: replaced}},
	}
	for _, each := range cases {
		posed := aPosed()
		each.change(&posed)
		if got := posed.At(theSecondFive); !sameAttitude(got, each.want) {
			test.Errorf("replacing %s gives %+v, not %+v", each.name, got,
				each.want)
		}
	}
}

// TestAPartWithNoSignalIsNought
//
//	tests: Posed.At
//	behaviour: a part with no signal is nought, and the parts with signals are unchanged
//	added: 2026-12-14
//
//	ft:id=cluster.signal.attitude.a_part_with_no_signal_is_nought
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartWithNoSignalIsNought(test *testing.T) {
	// Worked: a posed attitude with nothing is the attitude of nought in
	// every part. With only Roll set, to 7, it is 7 in Roll and nought in
	// the rest. With every part but Heading set (to the values at 5s) the
	// Heading is nought and the rest are as before.
	nothing := signal.Posed{}
	if got := nothing.At(theSecondFive); !sameAttitude(got, signal.Attitude{}) {
		test.Errorf("empty posed gives %+v", got)
	}
	only := signal.Posed{Roll: signal.Const(7)}
	got := only.At(theSecondFive)
	if !sameAttitude(got, signal.Attitude{Roll: 7}) {
		test.Errorf("only Roll gives %+v", got)
	}
	noHeading := aPosed()
	noHeading.Heading = nil
	want := signal.Attitude{Pitch: 5, Roll: -10, AoA: 2, Slip: 3.5}
	if got := noHeading.At(theSecondFive); !sameAttitude(got, want) {
		test.Errorf("without Heading gives %+v, not %+v", got, want)
	}
}

// TestAPartWithASignalIsNotNoughtWhenTheOthersAreMissing
//
//	tests: Posed.At
//	behaviour: a signal that is set is read for its part, however many other parts have none
//	anti-test of: TestAPartWithNoSignalIsNought
//	added: 2026-12-14
//
//	ft:id=cluster.signal.attitude.a_part_with_a_signal_is_not_nought_when_the_others_are_missing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartWithASignalIsNotNoughtWhenTheOthersAreMissing(
	test *testing.T) {
	// Worked: five posed attitudes, each with one part set to a nonzero
	// constant (3, 4, 5, 6 and 7 for Pitch, Roll, Heading, AoA and Slip)
	// and the rest missing, answer that constant in that part, and
	// nought in the other four.
	cases := []struct {
		name  string
		posed signal.Posed
		want  signal.Attitude
	}{
		{"Pitch", signal.Posed{Pitch: signal.Const(3)},
			signal.Attitude{Pitch: 3}},
		{"Roll", signal.Posed{Roll: signal.Const(4)},
			signal.Attitude{Roll: 4}},
		{"Heading", signal.Posed{Heading: signal.Const(5)},
			signal.Attitude{Heading: 5}},
		{"AoA", signal.Posed{AoA: signal.Const(6)},
			signal.Attitude{AoA: 6}},
		{"Slip", signal.Posed{Slip: signal.Const(7)},
			signal.Attitude{Slip: 7}},
	}
	for _, each := range cases {
		if got := each.posed.At(theSecondFive); !sameAttitude(got, each.want) {
			test.Errorf("only %s set gives %+v, not %+v", each.name, got,
				each.want)
		}
	}
}
