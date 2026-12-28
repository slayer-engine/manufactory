// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package geometry

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// ballSides is which side of the ball's skin a block is on: a distance changes
// by no more than the way moved.
func ballSides(middle, half maths.Vec) (float64, bool) {
	value := ballField(middle)
	return value, math.Abs(value) > half.Len()
}

// TestASparseFieldMeshIsTheSameMesh: the blocks passed by do not show, on a
// grid whose sides are no whole number of blocks.
//
//	tests: FieldMeshSparse, blocksOf, blocks.corner, blocks.cell
//	behaviour: passing empty blocks by gives the same mesh while asking the field a third as often or less
//	ft:id=manufacture.geometry.sparse_field_same_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;race-safe
//	ft:objective=none
//	added: 2026-12-23
func TestASparseFieldMeshIsTheSameMesh(t *testing.T) {
	plain, err := FieldMeshGrid(ballField, stay, 101, 43, 57)
	if err != nil {
		t.Fatal(err)
	}
	sparse, err := FieldMeshSparse(ballField, stay, ballSides, 101, 43, 57)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(plain.Vertices, sparse.Vertices) ||
		!slices.Equal(plain.Faces, sparse.Faces) {
		t.Error("the sparse mesh is another mesh")
	}
	asked := 0
	count := func(p maths.Vec) float64 { asked++; return ballField(p) }
	if _, err := fieldMesh(count, stay, ballSides, 101, 43, 57, 1); err != nil {
		t.Fatal(err)
	}
	if whole := 102 * 44 * 58; asked > whole/3 {
		t.Errorf("the field was asked %d times of %d", asked, whole)
	}
}

// TestABlockWronglyPassedByIsAHole is the anti-test: the same mesh is owed to
// the sides being right, and one that is wrong is refused as open.
//
//	tests: FieldMeshSparse
//	behaviour: a block passed by with the surface in it leaves a hole, which is refused
//	anti-test of: TestASparseFieldMeshIsTheSameMesh
//	ft:id=manufacture.geometry.sparse_field_hole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABlockWronglyPassedByIsAHole(t *testing.T) {
	wrong := func(middle, half maths.Vec) (float64, bool) {
		value, one := ballSides(middle, half)
		near := math.Abs(middle.X-.5) < half.X && math.Abs(middle.Y) < half.Y
		return value, one || near
	}
	if _, err := FieldMeshSparse(ballField, stay, wrong, 101, 43, 57); err == nil {
		t.Error("a ball with a hole in it passed")
	}
}
