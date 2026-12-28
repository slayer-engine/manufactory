// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package forest

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestTheGroundHasTwoTrianglesToACell
//
//	tests: Ground
//	behaviour: a 5 cell ground is flat, with 50 faces, 36 vertices and its far corner at 10, 0, 10
//	ft:id=manufacture.forest.the_ground_has_two_triangles_to_a_cell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestTheGroundHasTwoTrianglesToACell(t *testing.T) {
	ground, err := Ground(5, 10)
	if err != nil {
		t.Fatal(err)
	}
	points := ground.Points()
	if ground.FaceCount() != 50 || len(points) != 36 {
		t.Errorf("%d faces and %d vertices, want 50 and 36",
			ground.FaceCount(), len(points))
	}
	if ground.Smooth() {
		t.Errorf("the ground is smooth, and it is flat")
	}
	far := points[len(points)-1]
	if far.X != 10 || far.Y != 0 || far.Z != 10 {
		t.Errorf("the far corner is %v, want 10, 0, 10", far)
	}
}

// TestTheGroundRefusesWhatItCannotBe
//
//	tests: Ground
//	behaviour: a ground with no cells, a bad size or more than mostSide cells is refused
//	ft:id=manufacture.forest.the_ground_refuses_what_it_cannot_be
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestTheGroundRefusesWhatItCannotBe(t *testing.T) {
	cases := map[string][2]float64{"no cells": {0, 1}, "no size": {4, 0},
		"a size below nought":  {4, -1},
		"a size of nan":        {4, math.NaN()},
		"an endless size":      {4, math.Inf(1)},
		"a size endless below": {4, math.Inf(-1)},
		"too many cells":       {mostSide + 1, 1}}
	for name, one := range cases {
		if _, err := Ground(int(one[0]), one[1]); err != errGround {
			t.Errorf("a ground of %s: refused with %v", name, err)
		}
	}
}

// TestTheSameSeedMakesTheSameForest
//
//	tests: Placements
//	behaviour: one seed repeats all 400 forest places, and another seed changes some
//	ft:id=manufacture.forest.the_same_seed_makes_the_same_forest
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestTheSameSeedMakesTheSameForest(t *testing.T) {
	one, _ := Placements(7, 20, 2, 0.8)
	again, _ := Placements(7, 20, 2, 0.8)
	other, _ := Placements(8, 20, 2, 0.8)
	same := 0
	for index := range one {
		if one[index] != again[index] {
			t.Fatalf("place %d differs for one seed", index)
		}
		if one[index] == other[index] {
			same++
		}
	}
	if len(one) != 400 || same == len(one) {
		t.Errorf("%d places, %d the same under another seed", len(one),
			same)
	}
}

// TestEveryPlaceStaysNearItsGridPoint
//
//	tests: Placements, placement.At, placement.Size, placement.Turn
//	behaviour: each tree is within half the jitter of its grid point, with size 0.8 to 1.2
//	ft:id=manufacture.forest.every_place_stays_near_its_grid_point
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestEveryPlaceStaysNearItsGridPoint(t *testing.T) {
	spacing, jitter := 2.0, 0.8
	placed, _ := Placements(3, 12, spacing, jitter)
	for index, one := range placed {
		column, row := float64(index%12), float64(index/12)
		dx := math.Abs(one.At().X - column*spacing)
		dz := math.Abs(one.At().Z - row*spacing)
		off := math.Max(dx, dz)
		if off > jitter*spacing/2+1e-9 || one.At().Y != 0 {
			t.Errorf("place %d is %v off, at %v", index, off,
				one.At())
		}
		if one.Size() < 0.8 || one.Size() > 1.2 || one.Turn() < 0 ||
			one.Turn() >= 2*math.Pi {
			t.Errorf("place %d has size %v and turn %v", index,
				one.Size(), one.Turn())
		}
	}
}

// TestPlacementsRefuseWhatTheyCannotBe
//
//	tests: Placements
//	behaviour: placements with a bad side, spacing or jitter are refused
//	ft:id=manufacture.forest.placements_refuse_what_they_cannot_be
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestPlacementsRefuseWhatTheyCannotBe(t *testing.T) {
	for _, bad := range [][4]float64{{0, 1, 0.5, 0}, {4, 0, 0.5, 0},
		{4, 1, -1, 0}, {4, 1, 2, 0}, {4, math.NaN(), 0.5, 0},
		{4, math.Inf(1), 0.5, 0}, {4, 1, math.NaN(), 0},
		{mostSide + 1, 1, 0.5, 0}} {
		_, err := Placements(1, int(bad[0]), bad[1], bad[2])
		if err != errPlaces {
			t.Errorf("placements of %v were not refused", bad)
		}
	}
}

// TestEveryVertexOfTheGroundIsOnItsGrid
//
//	tests: Ground
//	behaviour: every ground vertex lies on its grid point at height 0
//	ft:id=manufacture.forest.every_vertex_of_the_ground_is_on_its_grid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestEveryVertexOfTheGroundIsOnItsGrid(t *testing.T) {
	side, size := 4, 8.0
	ground, _ := Ground(side, size)
	cell := size / float64(side)
	for index, at := range ground.Points() {
		column, row := float64(index%(side+1)), float64(index/(side+1))
		if !(math.Abs(at.X-column*cell) <= 1e-12) || at.Y != 0 ||
			!(math.Abs(at.Z-row*cell) <= 1e-12) {
			t.Errorf("vertex %d is %v, want %v, 0, %v", index, at,
				column*cell, row*cell)
		}
	}
}

// each cell is two triangles, together the cell, every one facing up
//
//	tests: Ground
//	behaviour: every ground triangle has half a cell's area and faces straight up
//	ft:id=manufacture.forest.every_triangle_of_the_ground_is_half_a_cell_and_faces_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestEveryTriangleOfTheGroundIsHalfACellAndFacesUp(t *testing.T) {
	side, size := 4, 8.0
	ground, _ := Ground(side, size)
	cell := size / float64(side)
	for index := range ground.FaceCount() {
		corner, b, c := ground.Corners(index)
		first, second := b.Sub(corner), c.Sub(corner)
		turn := first.Cross(second)
		if !(math.Abs(turn.Len()/2-cell*cell/2) <= 1e-9) {
			t.Errorf("face %d has area %v, want %v", index,
				turn.Len()/2, cell*cell/2)
		}
		if turn.Y <= 0 || turn.X != 0 || turn.Z != 0 {
			t.Errorf("face %d faces %v, want up", index, turn)
		}
	}
}

// TestTheLargestGroundAndForestAreAccepted
//
//	tests: Ground, Placements
//	behaviour: a ground and a forest with mostSide cells a side are accepted
//	ft:id=manufacture.forest.the_largest_ground_and_forest_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestTheLargestGroundAndForestAreAccepted(t *testing.T) {
	if _, err := Ground(mostSide, 1); err != nil {
		t.Errorf("the largest ground was refused: %v", err)
	}
	if _, err := Placements(1, mostSide, 1, 0.5); err != nil {
		t.Errorf("the largest forest was refused: %v", err)
	}
}

// TestTheSmallestGroundAndForestAreAccepted
//
//	tests: Ground, Placements
//	behaviour: one cell makes a ground of 2 faces, and one place is made at jitter 0 or 1
//	ft:id=manufacture.forest.the_smallest_ground_and_forest_are_accepted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestTheSmallestGroundAndForestAreAccepted(t *testing.T) {
	ground, err := Ground(1, 0.001)
	if err != nil || ground.FaceCount() != 2 {
		t.Errorf("a ground of one cell: %v, %v", ground, err)
	}
	for _, jitter := range []float64{0, 1} {
		placed, err := Placements(1, 1, 0.001, jitter)
		if err != nil || len(placed) != 1 {
			t.Errorf("one place, jitter %v: %v, %v", jitter, placed,
				err)
		}
	}
}

// TestWithNoJitterEveryPlaceIsOnItsGridPoint
//
//	tests: Placements, placement.At
//	behaviour: with no jitter every tree stands exactly on its grid point
//	ft:id=manufacture.forest.with_no_jitter_every_place_is_on_its_grid_point
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestWithNoJitterEveryPlaceIsOnItsGridPoint(t *testing.T) {
	side, spacing := 5, 3.0
	placed, _ := Placements(9, side, spacing, 0)
	for index, one := range placed {
		want := maths.V(float64(index%side)*spacing, 0,
			float64(index/side)*spacing)
		if one.At() != want {
			t.Errorf("place %d is %v, not %v", index, one.At(),
				want)
		}
	}
}

// the forest of one seed is pinned, so that the same seed is the same
// forest from one version to the next
//
//	tests: Placements, placement.At, placement.Turn, placement.Size
//	behaviour: seed 7 puts two pinned places where, turned and sized, they were before
//	ft:id=manufacture.forest.one_seed_makes_the_forest_it_always_did
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-09
func TestOneSeedMakesTheForestItAlwaysDid(t *testing.T) {
	placed, _ := Placements(7, 4, 2, 0.8)
	pinned := map[int]placement{
		0: {maths.V(-0.7794463948964258, 0, 0.3246799058952702),
			1.1138703531632872, 0.9405313864944742},
		5: {maths.V(2.114853131213434, 0, 1.6731366547982502),
			2.7826257854749428, 1.1876137780007743},
	}
	for index, want := range pinned {
		got := placed[index]
		if !(math.Abs(got.At().X-want.At().X) <= 1e-12) ||
			!(math.Abs(got.At().Z-want.At().Z) <= 1e-12) ||
			!(math.Abs(got.Turn()-want.Turn()) <= 1e-12) ||
			!(math.Abs(got.Size()-want.Size()) <= 1e-12) {
			t.Errorf("place %d is %v, was %v", index, got, want)
		}
	}
}
