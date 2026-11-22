package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

// everyKindAhead is how far ahead of the eye, in metres, each kind is
// stood to be asked whether it is seen.
const everyKindAhead = 60.0

// TestEveryKindSaysHowBigItIsAndWhetherAnEyeSeesIt walks every kind the
// manufactory lists, and checks each answers the two questions an object
// answers without a refusal: a box that is a box, and a sight that is a
// number of pixels. A kind added without either does not build.
func TestEveryKindSaysHowBigItIsAndWhetherAnEyeSeesIt(t *testing.T) {
	ahead := maths.Subspace{Origin: maths.V(0, 0, -everyKindAhead),
		Orientation: maths.Identity, Scale: 1}
	for _, name := range kindNames() {
		row, err := kindNamed(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		box, err := extentOf(row, sow(1))
		if err != nil {
			t.Errorf("%s has no extent: %v", name, err)
			continue
		}
		if !(box.Min.X <= box.Max.X && box.Min.Y <= box.Max.Y &&
			box.Min.Z <= box.Max.Z) {
			t.Errorf("%s: the extent %+v is not a box", name, box)
		}
		got, err := seenOf(row, sow(1), ahead, lookingDown())
		if err != nil {
			t.Errorf("%s is not seen or unseen: %v", name, err)
			continue
		}
		if math.IsNaN(got.Pixels) || got.Pixels < 0 {
			t.Errorf("%s spans %v pixels", name, got.Pixels)
		}
	}
}
