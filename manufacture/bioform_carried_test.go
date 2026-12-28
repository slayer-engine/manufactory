// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// oneBone is a pose with a head in it, or whatever its name says, and nothing else.
type oneBone struct {
	name  string
	frame skeleton.Frame
}

// Frame is the one bone's.
func (one oneBone) Frame(name string) (skeleton.Frame, bool) { return one.frame, name == one.name }

// wedge is four faces about three corners and a fourth, all moved so.
func wedge(t *testing.T, move func(maths.Vec) maths.Vec) thing.Thing {
	t.Helper()
	points := []maths.Vec{{}, {X: .1}, {Y: .1}, {Z: .1}}
	for i, point := range points {
		points[i] = move(point)
	}
	shape, err := mesh.New(points, [][3]int{{0, 2, 1}, {0, 1, 3}, {0, 3, 2}, {1, 2, 3}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return thing.Thing{Shape: shape}
}

// headTurned is a head turned about X by some degrees, and moved a little.
func headTurned(degrees float64) skeleton.Frame {
	return skeleton.NewFrame(maths.Rotation(maths.XAxis, degrees*maths.Degree), maths.V(0, .01*degrees, 0))
}

// TestAPartCarriedByABoneIsTheSameMesh
//
//	tests: keptParts.again
//	behaviour: a part that went with the head is the mesh it was, placed where
//	  the new one is; one that stayed is too; and one that bent is new, and is
//	  the one carried from then on
//	ft:id=manufacture.carried.a_part_carried_by_a_bone_is_the_same_mesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAPartCarriedByABoneIsTheSameMesh(t *testing.T) {
	kept := &keptParts{}
	stays := func(p maths.Vec) maths.Vec { return p }
	bends := func(p maths.Vec) maths.Vec { return p.Scale(1.1) }
	at := func(degrees float64, shaped func(maths.Vec) maths.Vec) []thing.Thing {
		head := headTurned(degrees)
		return kept.again([]thing.Thing{
			wedge(t, func(p maths.Vec) maths.Vec { return head.Apply(shaped(p)) }),
			wedge(t, stays)}, oneBone{"head", head})
	}
	first, second, bent, last := at(5, stays), at(12, stays), at(20, bends), at(-9, bends)
	if second[0].Shape != first[0].Shape || last[0].Shape != bent[0].Shape {
		t.Error("a part the head carried is a new mesh")
	}
	if bent[0].Shape == first[0].Shape {
		t.Error("a part that bent is the old mesh")
	}
	for _, one := range [][]thing.Thing{second, bent, last} {
		if one[1].Shape != first[1].Shape {
			t.Error("a part that stayed is a new mesh")
		}
	}
	for _, one := range []struct {
		part    thing.Thing
		degrees float64
		shaped  func(maths.Vec) maths.Vec
	}{{second[0], 12, stays}, {last[0], -9, bends}} {
		for i, corner := range one.part.Shape.(*mesh.Mesh).Points() {
			want := headTurned(one.degrees).Apply(one.shaped([]maths.Vec{{}, {X: .1}, {Y: .1}, {Z: .1}}[i]))
			if far := one.part.At(0).Out(corner).Sub(want).Len(); far > 1e-9 {
				t.Errorf("corner %d is %v m from its place", i, far)
			}
		}
	}
}
