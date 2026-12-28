// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// waves is how many times a line of places turns from bending one way to
// bending the other. A bend too slight to be seen is none.
func waves(line [][2]float64) int {
	const least = .004 // millimetres, off the straight way between its neighbours
	count, before := 0, 0.0
	for i := 1; i < len(line)-1; i++ {
		a, b, c := line[i-1], line[i], line[i+1]
		share := (b[0] - a[0]) / (c[0] - a[0])
		off := b[1] - mix(a[1], c[1], share)
		if off < least && off > -least {
			continue
		}
		if off*before < 0 {
			count++
		}
		before = off
	}
	return count
}

// usualEye is the usual adult's eye.
func usualEye(t *testing.T) eyeSculpt {
	t.Helper()
	head, err := New(Person{})
	if err != nil {
		t.Fatal(err)
	}
	return head.eyes[left]
}

// TestALidsEdgeNeverRipples
//
//	tests: eyeSculpt.held, eyeSculpt.goes
//	behaviour: however far a lower lid is pushed up, or an upper one drawn up,
//	  its edge has no more waves in it than at rest, and the corners stay
//	ft:id=bioforms.visage.a_lids_edge_never_ripples
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALidsEdgeNeverRipples(t *testing.T) {
	eye := usualEye(t)
	half := len(eye.Margin) / 2
	for far := .5; far <= 5; far += .5 {
		made := eye.held(lids{Lift: far, Raise: far / 2}, maths.Vec{}, left)
		if made.Margin[0] != eye.Margin[0] || made.Margin[half] != eye.Margin[half] {
			t.Errorf("a corner went as the lids went %.1f mm", far)
		}
		for name, lid := range map[string][2][][2]float64{
			"upper": {eye.Margin[:half+1], made.Margin[:half+1]},
			"lower": {eye.Margin[half:], made.Margin[half:]},
		} {
			if rest, now := waves(lid[0]), waves(lid[1]); now > rest {
				t.Errorf("the %s lid has %d waves at %.1f mm, and %d at rest", name, now, far, rest)
			}
		}
	}
}

// TestARippledLidIsFound
//
//	tests: waves
//	behaviour: a lower lid whose middle goes up all alike, and only its ends
//	  less, as lids did before, has more waves than at rest
//	anti-test of: TestALidsEdgeNeverRipples
//	ft:id=bioforms.visage.a_rippled_lid_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestARippledLidIsFound(t *testing.T) {
	const lift, ends = 3, .34
	lid := usualEye(t).Margin
	lid = slices.Clone(lid[len(lid)/2:])
	rest, first, last := waves(lid), lid[0][0], lid[len(lid)-1][0]
	for i := range lid {
		along := (lid[i][0] - first) / (last - first)
		lid[i][1] += lift * maths.Smooth(0, ends, along) * maths.Smooth(0, ends, 1-along)
	}
	if now := waves(lid); now <= rest {
		t.Errorf("the rippled lid has %d waves, and %d at rest", now, rest)
	}
}

// TestALowerLidRisesInASmile
//
//	tests: Head.Express, Head.Landmarks
//	behaviour: a grin pushes the lower lid up by a millimetre and more, and the
//	  eye stays open; lips that only smile leave it nearly where it was
//	ft:id=bioforms.visage.a_lower_lid_rises_in_a_smile
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALowerLidRisesInASmile(t *testing.T) {
	const least, open, slight = 1.2, 4, .6 // millimetres
	for _, head := range []*Head{somebody(t, 7, 0), somebody(t, 8, 1)} {
		up := func(actions map[string]float64) (by, gap float64) {
			now, rest := doing(t, head, actions).Landmarks(), head.Landmarks()
			low := now["left-lower-lid"].Y
			return low - rest["left-lower-lid"].Y, now["left-upper-lid"].Y - low
		}
		if by, gap := up(grin); by < least || gap < open {
			t.Errorf("the lid rises %.1f mm in a grin, and the eye is open %.1f", by, gap)
		}
		if by, _ := up(map[string]float64{"smile": grin["smile"]}); by > slight {
			t.Errorf("the lid rises %.1f mm with the lips alone", by)
		}
	}
}
