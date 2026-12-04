package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

func TestMosasaurReefLookKeepsIrisAtTheSocket(t *testing.T) {
	for _, side := range []float64{-1, 1} {
		surface := maths.V(skinEyeX, skinEyeY, side*skinSurfaceLateral(skinSkullKeys, skinEyeX, skinEyeY))
		out := skinEyeOut(side)
		centre := skinEyeCentre(side)
		iris := centre.Add(out.Scale(skinEyeRadius))
		pupil := centre.Add(out.Scale(skinPupilReach + skinPupilRadius))
		if offset := iris.Sub(surface).Dot(out); math.Abs(offset) > 1e-6 {
			t.Errorf("side %g iris apex is %g m from the nominal skin", side, offset)
		}
		if offset := pupil.Sub(surface).Dot(out); offset <= 0 || offset > .007 {
			t.Errorf("side %g pupil apex is %g m from the nominal skin", side, offset)
		}
	}
}

func TestMosasaurReefLookMatchesTheCoatInTheOverlap(t *testing.T) {
	point := maths.V(3.93, .045, .13)
	head, neck := (skinHeadCoat{}).At(point), (skinBodyCoat{}).At(point)
	if head != neck {
		t.Errorf("skull and neck meet with different colours: %v and %v", head, neck)
	}
	mouth := (skinHeadCoat{}).At(maths.V(4.35, -.03, 0))
	if mouth != skinLiningColour {
		t.Errorf("upper jaw lining colour = %v, want %v", mouth, skinLiningColour)
	}
}
