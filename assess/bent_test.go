// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// foundBy is what a criterion finds in a subject.
func foundBy(test *testing.T, build func() (sassess.Criterion, error),
	subject sassess.Subject) []sassess.Finding {
	test.Helper()
	criterion, err := build()
	if err != nil {
		test.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), subject)
	if err != nil {
		test.Fatal(err)
	}
	return found
}

// elbow is a bar of a radius bent a quarter turn in so many rods.
func elbow(test *testing.T, radius float64, rods int) sassess.Subject {
	test.Helper()
	const bend = .1 // metres
	var points []maths.Vec
	for i := range rods + 1 {
		sine, cosine := math.Sincos(math.Pi / 2 * float64(i) / float64(rods))
		points = append(points, maths.V(bend*sine, bend*cosine, 0))
	}
	return barred(test, points, radius)
}

// barred is a subject of one bar.
func barred(test *testing.T, points []maths.Vec,
	radius float64) sassess.Subject {
	test.Helper()
	subject, err := assess.SubjectFromParts("a bar", []sassess.PartRef{{
		Path: "exhaust/branch", Bounds: maths.NewBox(maths.V(-1, -1, -1),
			maths.V(1, 1, 1)),
		Value: assess.RodPart{Points: points, Radius: radius}}})
	if err != nil {
		test.Fatal(err)
	}
	return subject
}

// TestAPipeInFewRodsGapes
//
//	tests: RodCriterion
//	behaviour: a pipe 54 mm thick, bent a quarter turn in eight rods, is
//	reported once, by name, with the notch measured and what to write
//	ft:id=assess.bent.few_rods
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPipeInFewRodsGapes(t *testing.T) {
	const radius, rods = .027, 8
	found := foundBy(t, assess.RodCriterion, elbow(t, radius, rods))
	if len(found) != 1 || found[0].Code != assess.CodeRodGaping {
		t.Fatalf("found %v, want one %s", found, assess.CodeRodGaping)
	}
	want := 2 * radius * math.Sin(math.Pi/4/rods)
	if got := found[0].Measurement.Measured; math.Abs(got-want) > 1e-9 {
		t.Errorf("notch %.5f, want %.5f", got, want)
	}
	if !strings.Contains(found[0].Hint, "warp-sweep") {
		t.Errorf("the hint names no shape to use: %s", found[0].Hint)
	}
}

// TestASmoothPipeAndAFrameAreQuiet
//
//	tests: RodCriterion
//	behaviour: nothing is said of the same bend in many rods, of a thin
//	wire in few, of a frame's square corners, or of a stay with one kink
//	anti-test of: TestAPipeInFewRodsGapes
//	ft:id=assess.bent.quiet
//	ft:role=correctness
//	ft:inputs=synthetic
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestASmoothPipeAndAFrameAreQuiet(t *testing.T) {
	const thick = .027
	frame := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0),
		maths.V(1, 1, 0), maths.V(0, 1, 0), maths.V(0, 0, 0)}
	stay := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0),
		maths.V(2, .4, 0)}
	for name, subject := range map[string]sassess.Subject{
		"many rods": elbow(t, thick, 24), "thin wire": elbow(t, .002, 8),
		"frame": barred(t, frame, thick), "stay": barred(t, stay, thick),
	} {
		if found := foundBy(t, assess.RodCriterion, subject); len(found) > 0 {
			t.Errorf("%s: %s", name, found[0].Message)
		}
	}
}
