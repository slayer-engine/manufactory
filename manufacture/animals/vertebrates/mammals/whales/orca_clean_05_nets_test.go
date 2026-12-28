// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// orcaTestOpenEdges is how many edges of the faces have no edge running
// the other way along them: none for a closed surface.
func orcaTestOpenEdges(faces [][3]int) int {
	runs := map[[2]int]int{}
	for _, face := range faces {
		for corner := range face {
			runs[[2]int{face[corner], face[(corner+1)%3]}]++
		}
	}
	open := 0
	for edge, count := range runs {
		if runs[[2]int{edge[1], edge[0]}] != count {
			open++
		}
	}
	return open
}

// orcaTestLattice is a lattice of orcaTestSide samples a metre apart on
// each axis, with its lowest corner at the origin.
const orcaTestSide = 7

func orcaTestLattice() orcaLattice {
	return orcaLattice{step: 1, nx: orcaTestSide, ny: orcaTestSide,
		nz: orcaTestSide}
}

// orcaTestInside is a field that is inside at the lattice points given
// and outside at all others.
func orcaTestInside(inside ...maths.Vec) func(maths.Vec) float64 {
	return func(at maths.Vec) float64 {
		for _, point := range inside {
			if point.Sub(at).Len() < .5 {
				return -1
			}
		}
		return 1
	}
}

// TestTwoInsideSamplesTouchingAtAnEdgeContourClosed
//
//	tests: orcaLattice.sample, orcaLattice.joined, orcaContour
//	behaviour: two inside samples meeting at an edge join on one face and contour to a closed surface
//	ft:id=manufacture.orca_clean_05_nets.two_inside_samples_touching_at_an_edge_contour_closed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestTwoInsideSamplesTouchingAtAnEdgeContourClosed(t *testing.T) {
	lattice := orcaTestLattice()
	touching := orcaTestInside(maths.V(3, 3, 3), maths.V(4, 4, 3))
	values := lattice.sample(touching)
	if joined := lattice.joined(values); joined != 1 {
		t.Fatalf("%d faces joined, want the one the pair meets at", joined)
	}
	_, faces := orcaContour(touching, lattice)
	if open := orcaTestOpenEdges(faces); open != 0 {
		t.Fatalf("the contour has %d edges with none running back", open)
	}
}

// TestInsideSamplesApartAreLeftAlone
//
//	tests: orcaLattice.sample, orcaLattice.joined, orcaContour
//	behaviour: inside samples that do not meet are not joined or changed and contour closed
//	ft:id=manufacture.orca_clean_05_nets.inside_samples_apart_are_left_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestInsideSamplesApartAreLeftAlone(t *testing.T) {
	lattice := orcaTestLattice()
	apart := orcaTestInside(maths.V(2, 2, 3), maths.V(4, 4, 3))
	values := lattice.sample(apart)
	before := append([]float32(nil), values...)
	if joined := lattice.joined(values); joined != 0 {
		t.Fatalf("%d faces joined for samples that do not meet", joined)
	}
	for index := range values {
		if values[index] != before[index] {
			t.Fatalf("sample %d changed", index)
		}
	}
	_, faces := orcaContour(apart, lattice)
	if open := orcaTestOpenEdges(faces); open != 0 || len(faces) == 0 {
		t.Fatalf("%d open edges in %d faces", open, len(faces))
	}
}

// TestJoiningAFaceTurnsInsideTheOutsideCornerWithTheLowerField
//
//	tests: orcaJoinFace
//	behaviour: an alternating face is joined by putting its lower outside corner just inside
//	ft:id=manufacture.orca_clean_05_nets.joining_a_face_turns_inside_the_outside_corner_with_the_lower_field
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestJoiningAFaceTurnsInsideTheOutsideCornerWithTheLowerField(t *testing.T) {
	const high, low = .5, .2
	values := []float32{-1, high, low, -1}
	if orcaJoinFace(values, 0, 1, 2) != 1 {
		t.Fatal("an alternating face was not joined")
	}
	if values[2] >= 0 || values[1] != high {
		t.Fatalf("samples %v: the lower outside corner is the one to join",
			values)
	}
	if math.Abs(float64(values[2])+orcaJoinDepth) > 1e-12 {
		t.Fatalf("the joined sample is %v, not just inside", values[2])
	}
}

// TestAFaceThatDoesNotAlternateIsNotJoined
//
//	tests: orcaJoinFace
//	behaviour: a face whose corners do not alternate is not joined and keeps its samples
//	ft:id=manufacture.orca_clean_05_nets.a_face_that_does_not_alternate_is_not_joined
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-22
func TestAFaceThatDoesNotAlternateIsNotJoined(t *testing.T) {
	for name, values := range map[string][]float32{
		"all inside":   {-1, -1, -1, -1},
		"all outside":  {1, 1, 1, 1},
		"an edge":      {-1, -1, 1, 1},
		"one corner":   {-1, 1, 1, 1},
		"three inside": {-1, -1, -1, 1},
	} {
		before := append([]float32(nil), values...)
		if orcaJoinFace(values, 0, 1, 2) != 0 {
			t.Errorf("%s: joined", name)
		}
		for index := range values {
			if values[index] != before[index] {
				t.Errorf("%s: sample %d changed", name, index)
			}
		}
	}
}
