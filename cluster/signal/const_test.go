// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package signal_test

import (
	"testing"
	"time"

	"github.com/slayer-engine/manufactory/cluster/signal"
)

// constantValue is the value the constant tests use. Picked by the
// cluster work, 2026-12-14: it is neither nought nor one, so a constant
// that answered either would show, and it is not its own negation.
const constantValue = 2.5

// constantTimes are the times the constant tests ask at. Picked by the
// cluster work, 2026-12-14: a long time before the scene, one tick
// before and after its start, its start, a second in, and a very long
// time in, so a constant that drifted or clamped time would show.
var constantTimes = []time.Duration{
	-1000 * time.Hour, -time.Nanosecond, 0, time.Nanosecond,
	time.Second, 1000 * time.Hour,
}

// TestAConstantIsTheSameAtEveryTime
//
//	tests: Const.At
//	behaviour: a constant answers its own value at times before, at and after the start
//	added: 2026-12-14
//
//	ft:id=cluster.signal.const.a_constant_is_the_same_at_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAConstantIsTheSameAtEveryTime(test *testing.T) {
	// Worked: a constant has no time in it, so every answer is 2.5.
	sig := signal.Const(constantValue)
	for _, at := range constantTimes {
		expectAt(test, "Const(2.5)", sig, at, constantValue)
	}
}

// TestConstantsOfDifferentValuesDifferAtEveryTime
//
//	tests: Const.At
//	behaviour: a constant follows its own value: its negation and nought answer differently
//	anti-test of: TestAConstantIsTheSameAtEveryTime
//	added: 2026-12-14
//
//	ft:id=cluster.signal.const.constants_of_different_values_differ_at_every_time
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestConstantsOfDifferentValuesDifferAtEveryTime(test *testing.T) {
	// Worked: Const(-2.5) answers -2.5 and Const(0) answers 0, so neither
	// can be told apart from Const(2.5) only by the time asked.
	negated := signal.Const(-constantValue)
	none := signal.Const(0)
	for _, at := range constantTimes {
		expectAt(test, "Const(-2.5)", negated, at, -constantValue)
		expectAt(test, "Const(0)", none, at, 0)
		if negated.At(at) == signal.Const(constantValue).At(at) {
			test.Errorf("Const(-2.5) and Const(2.5) agree at %v", at)
		}
	}
}
