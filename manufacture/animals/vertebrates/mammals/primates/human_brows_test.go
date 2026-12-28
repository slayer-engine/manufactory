// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/barber"
	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// leftFace is what grows on the left of a head's face, in metres: the points
// of its brow, its upper lashes and its lower ones, and the head's landmarks.
type leftFace struct {
	brow, upper, lower []maths.Vec
	marks              map[string]maths.Vec
}

// grownFace grows the brows and lashes of a person who has a haircut.
func grownFace(t *testing.T, who visage.Person) leftFace {
	t.Helper()
	human := headed(t, who)
	study := Study{FacialHair: true, SurfaceSkin: true, Auricles: true,
		Eyes: &LivingEyes{}, Visage: &who,
		Hair: &Grooming{Cut: &barber.Wear{Cut: "bob"}}}
	style, err := study.hairStyle(3)
	if err != nil {
		t.Fatal(err)
	}
	groom, err := human.Groom(HumanHair{Eyebrows: style.Eyebrows,
		Eyelashes: style.Eyelashes})
	if err != nil {
		t.Fatal(err)
	}
	made, err := groom.At(human.points)
	if err != nil {
		t.Fatal(err)
	}
	if len(made) != 3 {
		t.Fatalf("brows and two rows of lashes are %d things", len(made))
	}
	lefts := func(number int) []maths.Vec {
		var points []maths.Vec
		for _, point := range made[number].Shape.(*mesh.Mesh).Points() {
			if point.X > 0 {
				points = append(points, point)
			}
		}
		return points
	}
	face := leftFace{brow: lefts(0), upper: lefts(1), lower: lefts(2),
		marks: map[string]maths.Vec{}}
	for name, at := range human.worn.head.Landmarks() {
		face.marks[name] = fromVisage(at)
	}
	return face
}

// spread is the least and the most of some numbers.
func spread(points []maths.Vec, of func(maths.Vec) float64) (least, most float64) {
	least, most = math.Inf(1), math.Inf(-1)
	for _, point := range points {
		least, most = min(least, of(point)), max(most, of(point))
	}
	return least, most
}

// TestBrowsLieAlongTheBrow
//
//	tests: Eyebrows.strand, Human.Groom
//	behaviour: on a head of one's own, whoever's it is, a brow begins over the
//	  inner corner of the eye, goes over the brow's peak, and ends past the
//	  outer corner
//	ft:id=manufacture.primates.brows.brows_lie_along_the_brow
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestBrowsLieAlongTheBrow(t *testing.T) {
	const near, past = .005, .010 // metres
	for name, who := range map[string]visage.Person{"woman": {}, "man": {Man: 1}} {
		face := grownFace(t, who)
		inner, outer := spread(face.brow, func(at maths.Vec) float64 { return at.X })
		peak, sum, count := face.marks["left-brow-peak"], 0.0, 0.0
		for _, point := range face.brow {
			if math.Abs(point.X-peak.X) < near/2 {
				sum, count = sum+point.Y, count+1
			}
		}
		for what, off := range map[string]float64{
			"inner end": inner - face.marks["left-inner-corner"].X,
			"outer end": outer - face.marks["left-outer-corner"].X - past,
			"peak":      sum/count - peak.Y,
		} {
			if !(math.Abs(off) < near) {
				t.Errorf("%s: the brow's %s is %.1f mm off", name, what, off/millimetre)
			}
		}
	}
}

// TestLashesStandOnTheLids
//
//	tests: LashLine.strand, Human.Groom
//	behaviour: lashes grow between the corners of the eye, stand out ahead of
//	  their lid and away from the other one, and none runs through the eye
//	ft:id=manufacture.primates.brows.lashes_stand_on_the_lids
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestLashesStandOnTheLids(t *testing.T) {
	const beside, ahead, ball = .004, .002, .0119 // metres
	for name, who := range map[string]visage.Person{"woman": {}, "man": {Man: 1}} {
		face := grownFace(t, who)
		up := func(at maths.Vec) float64 { return at.Y }
		low, high := face.marks["left-lower-lid"], face.marks["left-upper-lid"]
		if _, top := spread(face.upper, up); top < high.Y+ahead {
			t.Errorf("%s: upper lashes rise only %.1f mm", name, (top-high.Y)/millimetre)
		}
		if bottom, _ := spread(face.lower, up); bottom > low.Y-.7*ahead {
			t.Errorf("%s: lower lashes fall only %.1f mm", name, (low.Y-bottom)/millimetre)
		}
		both := append(face.upper, face.lower...)
		inner, outer := spread(both, func(at maths.Vec) float64 { return at.X })
		if inner < face.marks["left-inner-corner"].X-beside ||
			outer > face.marks["left-outer-corner"].X+2*beside {
			t.Errorf("%s: lashes reach from %.4f to %.4f", name, inner, outer)
		}
		if _, out := spread(both, func(at maths.Vec) float64 { return at.Z }); out < high.Z+ahead {
			t.Errorf("%s: lashes stand out only %.1f mm", name, (out-high.Z)/millimetre)
		}
		middle := face.marks["left-eye-centre"]
		least, _ := spread(both, func(at maths.Vec) float64 { return at.Sub(middle).Len() })
		if least < ball {
			t.Errorf("%s: a lash is %.1f mm from the eye's middle", name, least/millimetre)
		}
	}
}
