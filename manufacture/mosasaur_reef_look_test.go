// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestMosasaurReefLookKeepsIrisAtTheSocket
//
//	tests: skinSurfaceLateral, skinEyeOut, skinEyeCentre
//	behaviour: on both sides the apex of the iris lies on the nominal skin of the skull
//	ft:id=manufacture.mosasaur_reef_look.mosasaur_reef_look_keeps_iris_at_the_socket
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurReefLookKeepsIrisAtTheSocket(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		surface := maths.V(skinEyeX, skinEyeY, side*skinSurfaceLateral(skinSkullKeys, skinEyeX, skinEyeY))
		out := skinEyeOut(side)
		centre := skinEyeCentre(side)
		iris := centre.Add(out.Scale(skinEyeRadius))
		if offset := iris.Sub(surface).Dot(out); math.Abs(offset) > 1e-6 {
			t.Errorf("side %g iris apex is %g m from the nominal skin", side, offset)
		}
	}
}

// TestMosasaurReefLookMatchesTheCoatInTheOverlap
//
//	tests: skinHeadCoat.At, skinBodyCoat.At, skinOralTint
//	behaviour: skull and neck coats agree where they overlap, and the upper jaw lining has the mouth tint
//	ft:id=manufacture.mosasaur_reef_look.mosasaur_reef_look_matches_the_coat_in_the_overlap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurReefLookMatchesTheCoatInTheOverlap(t *testing.T) {
	point := maths.V(3.93, .045, .13)
	head, neck := (skinHeadCoat{}).At(point), (skinBodyCoat{}).At(point)
	if head != neck {
		t.Errorf("skull and neck meet with different colours: %v and %v", head, neck)
	}
	point = maths.V(4.35, -.03, 0)
	mouth := (skinHeadCoat{}).At(point)
	if want := skinOralTint(point, 0); mouth != want {
		t.Errorf("upper jaw lining colour = %v, want %v", mouth, want)
	}
}
