// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package muscle

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// hideCell is the size of the cells the small animal's hide is cut on.
const hideCell = .012

// hidden is the small animal's hide, cut as it stands.
func hidden(t *testing.T) *Hide {
	t.Helper()
	made, err := laid(t).Hide(hideCell)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestAHideStaysOnTheFleshItMovesWith: moved to a pose it lies where a skin cut
// from that pose would, and faces out of it.
//
//	tests: Body.Hide, Hide.On
//	behaviour: a hide moved to a new pose lies on the posed skin facing out, with its cut faces and rest places
//	ft:id=bioforms.muscle.hide_stays_on_flesh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;race-safe
//	ft:objective=none
//	added: 2026-12-23
func TestAHideStaysOnTheFleshItMovesWith(t *testing.T) {
	made := hidden(t)
	posed := laid(t, Turn{Joint: "leg-right", Swing: 35},
		Turn{Joint: "leg-left", Swing: -20, Roll: 8})
	moved, err := made.On(posed)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(moved.Rest, made.Rest) || !slices.Equal(moved.Faces, made.Faces) {
		t.Error("the hide has other faces or rest places than it was cut with")
	}
	off := 0
	for i, p := range moved.Points {
		if math.Abs(posed.Field(p)) > .002 {
			off++
		}
		// in the crease of a joint two skins meet, and out is hard to say
		if p.Y > .01 && math.Abs(posed.Field(p)) < 1e-4 &&
			posed.Field(p.Add(moved.Normals[i].Scale(.004))) <= posed.Field(p) {
			t.Fatalf("the way out at %v leads in", p)
		}
	}
	if off > len(moved.Points)/50 {
		t.Errorf("%d of %d corners are off the skin", off, len(moved.Points))
	}
}

// TestAHideMovedNowhereIsAsItWasCut
//
//	tests: Hide.On, Body.near
//	behaviour: on the body it was cut from every corner is just where the hide has it, and that is on the flesh
//	ft:id=bioforms.muscle.hide_moved_nowhere
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHideMovedNowhereIsAsItWasCut(t *testing.T) {
	made := hidden(t)
	standing := laid(t)
	same, err := made.On(standing)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(same.Points, made.Points) ||
		!slices.Equal(same.Normals, made.Normals) {
		t.Error("the hide moved, and its body did not")
	}
	for i, p := range same.Points {
		if off := standing.Field(p); math.Abs(off) > .001 {
			t.Fatalf("corner %d is %.4f off the flesh, at %v", i, off, p)
		}
	}
}

// TestAHideOfAnotherBodyIsRefused is the anti-test: a body of other flesh, and
// one with a fold in it, are not the hide's.
//
//	tests: Hide.On, Body.Hide
//	behaviour: a hide is refused on a body with more muscle than it was cut from, and is not cut over a fold
//	anti-test of: TestAHideStaysOnTheFleshItMovesWith
//	ft:id=bioforms.muscle.hide_of_another_body
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAHideOfAnotherBodyIsRefused(t *testing.T) {
	made := hidden(t)
	extra := Row{On: "trunk", From: Place{-.1, .3, 0}, To: Place{.1, .3, 0},
		Start: [2]float64{.08, .07}, End: [2]float64{.08, .07}, Over: .02}
	other, err := Lay(drawn(t), append(limb.flesh[:2:2], extra), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := made.On(other); !errors.Is(err, ErrHide) {
		t.Errorf("another body's hide: %v", err)
	}
	extra.Fold = true
	folded, err := Lay(drawn(t), append(limb.flesh[:2:2], extra), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := folded.Hide(hideCell); err == nil {
		t.Error("a hide was cut over a fold")
	}
}

// drawn is the small animal's bones as they were drawn.
func drawn(t *testing.T) *Stance {
	t.Helper()
	stood, err := Stand(limb.bones, nil)
	if err != nil {
		t.Fatal(err)
	}
	return stood
}

// TestACornerGoesWithItsBone: what is carried by one bone alone goes just where
// that bone goes.
//
//	tests: Hide.On, Body.hold
//	behaviour: a corner at the foot of a turned leg goes with the leg, and one at the trunk's far end stays put
//	ft:id=bioforms.muscle.corner_goes_with_bone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACornerGoesWithItsBone(t *testing.T) {
	made := hidden(t)
	posed := laid(t, Turn{Joint: "leg-right", Swing: 40})
	moved, err := made.On(posed)
	if err != nil {
		t.Fatal(err)
	}
	leg, err := posed.Stood.On("leg", true)
	if err != nil {
		t.Fatal(err)
	}
	feet, rears := 0, 0
	for i, rest := range made.Rest {
		want := maths.Vec{}
		switch {
		case rest.Y < .10 && rest.Z > .04:
			feet++
			want = leg.Frame.Apply(rest)
		case rest.X < -.15:
			rears++
			want = rest
		default:
			continue
		}
		if away := moved.Points[i].Sub(want).Len(); away > .004 {
			t.Fatalf("the corner at %v is %.4f from where its bone took it", rest, away)
		}
	}
	if feet == 0 || rears == 0 {
		t.Errorf("%d corners of the foot and %d of the rear", feet, rears)
	}
}
