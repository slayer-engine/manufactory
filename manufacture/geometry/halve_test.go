// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// closedFour is a tetrahedron, wound outward.
func closedFour() ([]maths.Vec, [][3]int) {
	return []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0), maths.V(0, 0, 1)},
		[][3]int{{0, 2, 1}, {0, 1, 3}, {0, 3, 2}, {1, 2, 3}}
}

// unpaired is how many edges are not walked once each way.
func unpaired(faces [][3]int) int {
	walked := map[[2]int]int{}
	for _, face := range faces {
		for k := range face {
			walked[[2]int{face[k], face[(k+1)%3]}]++
		}
	}
	loose := 0
	for edge, count := range walked {
		if count != 1 || walked[[2]int{edge[1], edge[0]}] != 1 {
			loose++
		}
	}
	return loose
}

// halved is the tetrahedron with every edge that long picks cut in two.
func halved(long func(a, b int) bool) [][3]int {
	points, faces := closedFour()
	return Halve(faces, long, func(a, b int) int {
		points = append(points, points[a].Add(points[b]).Scale(.5))
		return len(points) - 1
	})
}

// TestHalvingSomeEdgesOpensNoCrack
//
//	tests: Halve
//	behaviour: a closed skin stays closed whichever of its edges are cut
//	ft:id=manufacture.geometry.halve.halving_some_edges_opens_no_crack
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestHalvingSomeEdgesOpensNoCrack(t *testing.T) {
	edges := [][2]int{{0, 1}, {0, 2}, {0, 3}, {1, 2}, {1, 3}, {2, 3}}
	for pick := range 1 << len(edges) {
		faces := halved(func(a, b int) bool {
			for i, edge := range edges {
				if edge == [2]int{a, b} {
					return pick>>i&1 == 1
				}
			}
			return false
		})
		if loose := unpaired(faces); loose != 0 {
			t.Fatalf("cutting set %06b leaves %d edges loose", pick, loose)
		}
	}
}

// TestShortEdgesAreLeftAlone
//
//	tests: Halve
//	behaviour: where no edge is too long the faces come back as they were
//	anti-test of: TestHalvingSomeEdgesOpensNoCrack
//	ft:id=manufacture.geometry.halve.short_edges_are_left_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestShortEdgesAreLeftAlone(t *testing.T) {
	_, faces := closedFour()
	made := halved(func(int, int) bool { return false })
	if len(made) != len(faces) {
		t.Fatalf("%d faces of %d", len(made), len(faces))
	}
	for i, face := range made {
		if face != faces[i] {
			t.Fatalf("face %d is %v, was %v", i, face, faces[i])
		}
	}
}

// TestBetweenLiesOnTheRoundOfABall
//
//	tests: Between
//	behaviour: halfway between two places on a ball is on the ball, not the chord
//	ft:id=manufacture.geometry.halve.between_lies_on_the_round_of_a_ball
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestBetweenLiesOnTheRoundOfABall(t *testing.T) {
	a, b := maths.V(1, .15, 0).Unit(), maths.V(1, -.15, 0).Unit()
	if chord := a.Add(b).Scale(.5).Len(); chord > .99 {
		t.Fatalf("the chord's middle is at %g, too near the ball to tell", chord)
	}
	if away := Between(a, b, a, b).Len() - 1; away > 1e-3 || away < -1e-3 {
		t.Fatalf("the middle is %g off the ball", away)
	}
}
