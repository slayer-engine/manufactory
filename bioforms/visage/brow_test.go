// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package visage

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// furrow is how far the skin over and between the brows dips under a straight
// line laid across it, twelve millimetres long, at the deepest, in
// millimetres. Less than nought is a forehead that is round everywhere. Brow
// is how high the brow stands; under it by more than a little is the socket.
func furrow(skin Skin, brow float64) float64 {
	const (
		aside, step, reach = 28, 2, 3  // of the uprights; reach is in steps
		over, count        = 10, 15    // millimetres over the brow, and down
		uprights           = aside + 1 // from one side to the other
	)
	var lines [uprights][]float64
	for i := range lines {
		lines[i] = standing(skin, float64(step*i-aside), brow+over, count)
	}
	deep := math.Inf(-1)
	for i := reach; i < uprights-reach; i++ {
		for down, ahead := range lines[i] {
			line := (lines[i-reach][down] + lines[i+reach][down]) / 2
			deep = max(deep, line-ahead)
		}
	}
	return deep
}

// fineSkin is somebody's skin, finely.
func fineSkin(t *testing.T, who Person) Skin {
	t.Helper()
	head, err := New(who)
	if err != nil {
		t.Fatal(err)
	}
	skin, err := head.Skin(Fine)
	if err != nil {
		t.Fatal(err)
	}
	return skin
}

// browOf is how high somebody's brow stands.
func browOf(t *testing.T, who Person) float64 {
	t.Helper()
	head, err := New(who)
	if err != nil {
		t.Fatal(err)
	}
	return head.Landmarks()["left-brow-peak"].Y
}

// mostFurrow is how much of a furrow a face at rest may have, in millimetres.
// The mould had twice this on a usual woman once, and she looked cross.
const mostFurrow = .15

// TestAFaceAtRestDoesNotFrown
//
//	tests: New, Head.Skin
//	behaviour: between the brows, and over them, the forehead of a face at
//	  rest is one curve from side to side, on usual people and on heavy brows,
//	  high ones and deep eyes
//	ft:id=bioforms.visage.a_face_at_rest_does_not_frown
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFaceAtRestDoesNotFrown(t *testing.T) {
	for name, who := range map[string]Person{
		"a usual woman": {}, "a usual man": {Man: 1},
		"heavy": {Man: 1, Numbers: map[string]float64{"brow-ridge": 1.2}},
		"high": {Numbers: map[string]float64{"brow-height": 30,
			"brow-arch": 3}},
		"deep": {Numbers: map[string]float64{"eye-depth": -3}},
	} {
		if deep := furrow(fineSkin(t, who), browOf(t, who)); deep > mostFurrow {
			t.Errorf("%s: a furrow %.2f mm deep between the brows", name, deep)
		}
	}
}

// TestAFrownIsFound
//
//	tests: furrow
//	behaviour: a groove a millimetre deep on either side of the middle, which
//	  is what brows drawn together leave, is found
//	anti-test of: TestAFaceAtRestDoesNotFrown
//	ft:id=bioforms.visage.a_frown_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAFrownIsFound(t *testing.T) {
	const aside, wide = 14, 4 // of the groove, in millimetres
	skin := fineSkin(t, Person{})
	for i, at := range skin.Points {
		if at.Z > 0 && at.Y > 10 && at.Y < 40 {
			off := (math.Abs(at.X) - aside) / wide
			skin.Points[i] = at.Sub(maths.V(0, 0, math.Exp(-off*off)))
		}
	}
	if deep := furrow(skin, browOf(t, Person{})); deep < 2*mostFurrow {
		t.Errorf("a groove a millimetre deep reads as %.2f", deep)
	}
}
