package pterosaurs

import (
	"math"
	"testing"
)

// TestLoftedBuildsTheSameThingsTwice holds the lofted pterosaur to the
// manufactory's rule that the same asking makes the same thing: the same
// number of things, each with the same bounds.
func TestLoftedBuildsTheSameThingsTwice(t *testing.T) {
	for _, kind := range []Lofted{{}, {Standing: true}, {Plain: true}, {Silver: true}} {
		first, err := kind.Build(0)
		if err != nil {
			t.Fatal(err)
		}
		second, err := kind.Build(0)
		if err != nil {
			t.Fatal(err)
		}
		if len(first) == 0 || len(first) != len(second) {
			t.Fatalf("%+v: %d things, then %d", kind, len(first), len(second))
		}
		for index := range first {
			if first[index].Shape.Bounds() != second[index].Shape.Bounds() {
				t.Fatalf("%+v: thing %d has different bounds on the second build", kind, index)
			}
		}
	}
}

// TestLoftedRefusesAPhaseThatIsNotANumber is the anti-test: a wingbeat
// phase that is not finite is refused, not drawn.
func TestLoftedRefusesAPhaseThatIsNotANumber(t *testing.T) {
	for _, phase := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		things, err := (Lofted{}).Build(phase)
		if err == nil || things != nil {
			t.Fatalf("phase %v gave %d things and error %v", phase, len(things), err)
		}
	}
}
