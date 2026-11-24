package manufacture

import (
	"testing"

	"github.com/janearc/slayer/bioforms/skeleton"
)

func TestMammalAxialHoldPreservesOrderAndEmptyResults(t *testing.T) {
	spans := []mammalSpan{{bone: 4, middle: 3, run: 2}, {bone: 7, middle: 1, run: 2}}
	for _, tc := range []struct {
		x       float64
		bones   []int
		weights []float64
	}{
		{4, []int{4}, []float64{1}},
		{2, []int{4, 7}, []float64{0.6666666666666667, 0.6666666666666667}},
		{0, []int{7}, []float64{1}},
	} {
		got := mammalAxialHold(spans, tc.x, 1.5, nil)
		if len(got) != len(tc.bones) {
			t.Fatalf("x %g: %v", tc.x, got)
		}
		for i, influence := range got {
			if influence.Bone() != tc.bones[i] || influence.Weight() != tc.weights[i] {
				t.Fatalf("x %g influence %d: %v", tc.x, i, influence)
			}
		}
	}
	gap := []mammalSpan{{bone: 1, middle: 10, run: 1}, {bone: 2, middle: 0, run: 1}}
	if got := mammalAxialHold(gap, 5, 1.5, nil); got != nil {
		t.Fatal("seal-style gap lost nil")
	}
	if got := mammalAxialHold(gap, 5, 1.5, []skeleton.Influence{}); got == nil || len(got) != 0 {
		t.Fatal("orca-style gap lost non-nil empty result")
	}
}
