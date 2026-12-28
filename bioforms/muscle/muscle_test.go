// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package muscle

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// limb is a small animal of one trunk and a pair of legs.
var limb = struct {
	bones []Bone
	flesh []Row
}{[]Bone{
	{Name: "trunk", From: Place{-.2, .3, 0}, To: Place{.2, .3, 0}, Thick: [2]float64{.01, .01}},
	{Name: "leg", Parent: "trunk", Paired: true, From: Place{.1, .3, .06},
		To: Place{.1, .02, .06}, Thick: [2]float64{.01, .01}},
}, []Row{
	{On: "trunk", From: Place{-.2, .3, 0}, To: Place{.2, .3, 0},
		Start: [2]float64{.07, .06}, End: [2]float64{.07, .06}, Over: .02},
	{On: "leg", Paired: true, From: Place{.1, .28, .06}, To: Place{.1, .02, .06},
		Start: [2]float64{.03, .03}, End: [2]float64{.02, .02}, Over: .02},
}}

// laid is the small animal with its joints turned.
func laid(t *testing.T, turns ...Turn) *Body {
	t.Helper()
	stood, err := Stand(limb.bones, turns)
	if err != nil {
		t.Fatal(err)
	}
	body, err := Lay(stood, limb.flesh, nil)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// TestTheMiddleOfAMuscleIsItsLesserHalfDeep: on the very line a muscle is
// drawn along no way out is nearest, and the distance is still a number.
//
//	tests: muscle.distance
//	behaviour: the middle of a muscle is its lesser half size inside
//	ft:id=bioforms.muscle.middle_is_lesser_half_deep
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=single-value
//	added: 2026-12-22
func TestTheMiddleOfAMuscleIsItsLesserHalfDeep(t *testing.T) {
	centre := muscle{along: maths.V(1, 0, 0), up: maths.V(0, 1, 0), side: maths.V(0, 0, 1),
		long: 1, start: [2]float64{.2, .1}, end: [2]float64{.2, .1}}
	if got := centre.distance(maths.V(.5, 0, 0)); got != -.1 {
		t.Errorf("the middle of a muscle is %v in, want its lesser half", got)
	}
}

// TestALegGoesWhereItsJointTurns: a turned leg takes its flesh with it, and
// a point on it still knows where it was at rest.
//
//	tests: Stand, Lay, Body.Field, Body.Rest
//	behaviour: flesh follows its bone and remembers its place at rest
//	ft:id=bioforms.muscle.flesh_follows_bone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALegGoesWhereItsJointTurns(t *testing.T) {
	still, turned := laid(t), laid(t, Turn{Joint: "leg-right", Swing: 40})
	foot := maths.V(.1, .05, .06)
	moved, err := turned.Stood.On("leg", true)
	if err != nil {
		t.Fatal(err)
	}
	there := moved.Frame.Apply(foot)
	if still.Field(foot) >= 0 || turned.Field(there) >= 0 || turned.Field(foot) <= 0 {
		t.Errorf("the leg is at %v still, and turned %v there and %v where it was",
			still.Field(foot), turned.Field(there), turned.Field(foot))
	}
	if rest := turned.Rest(there); !rest.Near(foot, .01) {
		t.Errorf("the foot rested at %v, not %v", rest, foot)
	}
}

// TestTheOtherLegStaysWhereItWas is the anti-test: turning the right leg does
// not move the left.
//
//	tests: Stand, Lay
//	behaviour: one leg of a pair moves alone
//	anti-test of: TestALegGoesWhereItsJointTurns
//	ft:id=bioforms.muscle.other_leg_stays
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheOtherLegStaysWhereItWas(t *testing.T) {
	turned := laid(t, Turn{Joint: "leg-right", Swing: 40})
	if out := turned.Field(maths.V(.1, .05, -.06)); out >= 0 {
		t.Errorf("the left foot is gone: %v", out)
	}
}

// TestASkinFacesOutAndKeepsItsRest: every corner of the skin lies on it, its
// way out leads out, and its faces are wound to agree.
//
//	tests: Body.Skin, Skin.Mesh
//	behaviour: the skin lies on the field and faces out of it
//	ft:id=bioforms.muscle.skin_faces_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASkinFacesOutAndKeepsItsRest(t *testing.T) {
	body := laid(t)
	skin, err := body.Skin(.012)
	if err != nil {
		t.Fatal(err)
	}
	if len(skin.Rest) != len(skin.Points) || len(skin.Normals) != len(skin.Points) {
		t.Fatalf("%d points, %d rests, %d normals", len(skin.Points), len(skin.Rest),
			len(skin.Normals))
	}
	for i, p := range skin.Points {
		if math.Abs(body.Field(p)) > .004 {
			t.Fatalf("corner %v is %v off the skin", p, body.Field(p))
		}
		if p.Y > .01 && body.Field(p.Add(skin.Normals[i].Scale(.005))) <= body.Field(p) {
			t.Fatalf("the way out at %v leads in", p)
		}
	}
	against := 0
	for _, f := range skin.Faces {
		a, b, c := skin.Points[f[0]], skin.Points[f[1]], skin.Points[f[2]]
		if b.Sub(a).Cross(c.Sub(a)).Dot(skin.Normals[f[0]]) < 0 {
			against++
		}
	}
	if against > len(skin.Faces)/100 {
		t.Errorf("%d of %d faces are wound inward", against, len(skin.Faces))
	}
	if _, err := skin.Mesh(); err != nil {
		t.Error(err)
	}
}

// TestARowOnNoBoneIsRefused: flesh, a hollow or a turn that names no bone,
// and a muscle with no size or no length, are errors.
//
//	tests: Lay, Stand, Row.Checked
//	behaviour: a row that cannot be placed is refused
//	ft:id=bioforms.muscle.row_on_no_bone_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-22
func TestARowOnNoBoneIsRefused(t *testing.T) {
	stood, err := Stand(limb.bones, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Lay(stood, []Row{{On: "wing"}}, nil); err == nil {
		t.Error("flesh was laid on no bone")
	}
	if _, err := Lay(stood, limb.flesh, []Hollow{{On: "wing"}}); err == nil {
		t.Error("a hollow was pressed into no bone")
	}
	if _, err := Stand(limb.bones, []Turn{{Joint: "wing", Swing: 3}}); err == nil {
		t.Error("a joint that is not there was turned")
	}
	row := limb.flesh[0]
	row.Over = 0
	if row.Checked() == nil {
		t.Error("a muscle that melts into nothing passed")
	}
	row = limb.flesh[0]
	row.To = row.From
	if row.Checked() == nil {
		t.Error("a muscle of no length passed")
	}
}

// TestABodyIsLetDownOnToTheGround
//
//	tests: Body.Lowest, Stance.Raised
//	behaviour: the lowest flesh is on the ground, a raised stance lifts it as far, and rest places are kept
//	ft:id=bioforms.muscle.let_down_to_the_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABodyIsLetDownOnToTheGround(t *testing.T) {
	hung := laid(t, Turn{Joint: "leg-left", Swing: 60})
	low := hung.Lowest()
	if math.Abs(low) > 1e-9 { // a leg to .02 whose foot is .02 round
		t.Errorf("the lowest flesh is at %.4f", low)
	}
	body, err := Lay(hung.Stood.Raised(.3-low), limb.flesh, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := body.Lowest(); math.Abs(got-.3) > 1e-9 {
		t.Errorf("raised by .3 it is at %.4f", got)
	}
	foot := maths.V(.1, .32, .06)
	if got := body.Rest(foot); got.Sub(maths.V(.1, .02, .06)).Len() > 1e-6 {
		t.Errorf("the raised foot was at rest at %v", got)
	}
}

// TestAFoldIsShapeAndNoMore
//
//	tests: Body.Rest, Body.Lowest
//	behaviour: a fold fills the skin out, but a leg under it gets none of its hide and the body rests as before
//	ft:id=bioforms.muscle.fold_is_shape
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFoldIsShapeAndNoMore(t *testing.T) {
	bare := laid(t, Turn{Joint: "leg-right", Swing: 90})
	fold := Row{On: "trunk", From: Place{-.1, .30, .06}, To: Place{.1, .30, .06},
		Start: [2]float64{.35, .10}, End: [2]float64{.35, .10}, Over: .02, Fold: true}
	body, err := Lay(bare.Stood, append(limb.flesh[:2:2], fold), nil)
	if err != nil {
		t.Fatal(err)
	}
	p := maths.V(0, .30, .15)
	if out, in := bare.Field(p), body.Field(p); out <= 0 || in >= 0 {
		t.Errorf("%v is %.3f off the bare skin and %.3f off the folded", p, out, in)
	}
	if low, was := body.Lowest(), bare.Lowest(); low != was {
		t.Errorf("the body rests on its fold: %.3f, and %.3f without", low, was)
	}
	over := maths.V(.25, .30, .10) // on the leg's side, clear of it
	if moved := body.Rest(over).Sub(over).Len(); moved > .03 {
		t.Errorf("the hide of a fold at %v is a leg's: it rested %.3f away", over, moved)
	}
}

// TestALegInTheOpenKeepsItsHide is the anti-test: with no fold over it the hide
// at the same place is the leg's.
//
//	tests: Body.Rest
//	behaviour: a leg that no fold covers has its own hide
//	anti-test of: TestAFoldIsShapeAndNoMore
//	ft:id=bioforms.muscle.open_leg_keeps_hide
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestALegInTheOpenKeepsItsHide(t *testing.T) {
	over := maths.V(.25, .30, .10)
	if moved := laid(t, Turn{Joint: "leg-right", Swing: 90}).Rest(over).Sub(over).Len(); moved < .1 {
		t.Errorf("the hide at %v is the trunk's: it rested %.3f away", over, moved)
	}
}
