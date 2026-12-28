// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package birds

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The feathered head: the shoebill, which is to look crabby.

const birdShoebill = "shoebill"

// birdScowlRim is the edge of the upper lid, in head lengths from the eye's
// middle, x toward the bill and z out of the head: the points of the lid's
// last ring that lie on the side seen.
func birdScowlRim() []maths.Vec {
	points, _ := birdLid(birdLidOver*birdShoeEyeball, birdUpperLid,
		maths.V(math.Sin(birdScowl), math.Cos(birdScowl), 0))
	rim := []maths.Vec{}
	for _, p := range points[23*64 : 24*64] {
		if p.Z > 0 {
			rim = append(rim, p)
		}
	}
	return rim
}

// birdShoeRoots are the roots of the head's feathers, in head lengths.
func birdShoeRoots(t *testing.T) []maths.Vec {
	t.Helper()
	body := birdTestBody(t, birdShoebill)
	frames := body.bones.Frames(body.standing())
	skull, _ := body.bones.Find("cranium")
	dress := &birdDresser{body: body, paint: birdVanePaint{seed: 7}}
	dress.headCoat(frames[skull])
	place := body.headPlace(frames[skull], 1)
	origin := place(maths.Vec{})
	x, y := place(maths.V(1, 0, 0)).Sub(origin), place(birdUp).Sub(origin)
	z := place(birdAcross).Sub(origin)
	roots := []maths.Vec{}
	for i, at := range dress.sheet.places {
		if at.X == 0 && at.Y == 0 {
			p := dress.sheet.points[i].Sub(origin)
			roots = append(roots, maths.V(p.Dot(x)/x.Dot(x),
				p.Dot(y)/y.Dot(y), p.Dot(z)/z.Dot(z)))
		}
	}
	return roots
}

// TestAShoebillsLidFallsTowardItsBill is the test of the scowl: the upper lid's edge is
// lower at the end nearer the bill than at the end nearer the nape.
//
//	tests: birdLid
//	behaviour: a shoebill's upper lid is lower at the bill end than at the nape end
//	ft:id=manufacture.bird_shoe_head.a_shoebills_lid_falls_toward_its_bill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAShoebillsLidFallsTowardItsBill(t *testing.T) {
	rim := birdScowlRim()
	front, back := maths.Vec{X: math.Inf(-1)}, maths.Vec{X: math.Inf(1)}
	for _, p := range rim {
		if p.X > front.X {
			front = p
		}
		if p.X < back.X {
			back = p
		}
	}
	if front.Y >= back.Y {
		t.Errorf("the lid ends at %.3f by the bill and %.3f by the nape",
			front.Y, back.Y)
	}
}

// TestAShoebillsLidDoesNotShutItsEye is an anti-test: a scowl that covered
// the pupil's middle would be a sleeping bird.
//
//	tests: birdLid
//	behaviour: a shoebill's upper lid stays above the pupil's middle, and its lower lid below it
//	ft:id=manufacture.bird_shoe_head.a_shoebills_lid_does_not_shut_its_eye
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAShoebillsLidDoesNotShutItsEye(t *testing.T) {
	for _, p := range birdScowlRim() {
		if math.Abs(p.X) < .1*birdShoeEyeball && p.Y < 0 {
			t.Errorf("the lid comes down to %.3f at the pupil's middle", p.Y)
		}
	}
	if birdUnderLid <= 0 {
		t.Errorf("the lower lid comes up past the eye's middle")
	}
}

// TestAShoebillsMouthTurnsDownAtBothEnds is the test of the frown: the line of the
// mouth is higher in its middle than at the cheek or at the nail.
//
//	tests: birdBillPoint
//	behaviour: both ends of a shoebill's mouth line are at least 0.1 below its highest point
//	ft:id=manufacture.bird_shoe_head.a_shoebills_mouth_turns_down_at_both_ends
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAShoebillsMouthTurnsDownAtBothEnds(t *testing.T) {
	last := len(birdShoeUpper) - 1
	middle := math.Inf(-1)
	for _, p := range birdShoeUpper {
		middle = math.Max(middle, p.lowY)
	}
	for _, end := range []float64{birdShoeUpper[0].lowY,
		birdShoeUpper[last].lowY} {
		if end >= middle-.1 {
			t.Errorf("the mouth ends at %.3f and its middle is at %.3f", end,
				middle)
		}
	}
}

// TestAShoebillsJawDoesNotReachPastTheNail is an anti-test: the jaw ends
// behind the nail and above its tip.
//
//	tests: birdShoeHorn
//	behaviour: a shoebill's lower jaw ends behind the upper bill's tip and above the nail's height
//	ft:id=manufacture.bird_shoe_head.a_shoebills_jaw_does_not_reach_past_the_nail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAShoebillsJawDoesNotReachPastTheNail(t *testing.T) {
	upper, _ := birdShoeHorn(birdShoeUpper, birdShoeKeel)
	lower, _ := birdShoeHorn(birdShoeLower, 0)
	furthest := func(points []maths.Vec) maths.Vec {
		far := points[0]
		for _, p := range points {
			if p.X > far.X {
				far = p
			}
		}
		return far
	}
	nail := birdShoeUpper[len(birdShoeUpper)-1].topY
	if jaw := furthest(lower); jaw.X >= furthest(upper).X || jaw.Y <= nail {
		t.Errorf("the jaw ends at %v, and the nail at %v", jaw,
			furthest(upper))
	}
}

// TestAShoebillsHeadIsFeathered is the test of the coat: small feathers
// cover the head from the nape to the bill.
//
//	tests: birdDresser.headCoat, birdBody.headPlace
//	behaviour: every eighth of a shoebill's head, front to back, has at least 20 feathers
//	ft:id=manufacture.bird_shoe_head.a_shoebills_head_is_feathered
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAShoebillsHeadIsFeathered(t *testing.T) {
	roots := birdShoeRoots(t)
	const share = 8
	tally := [share]int{}
	first, last := birdShoeSkull[0].x, birdShoeSkull[len(birdShoeSkull)-1].x
	for _, p := range roots {
		at := int(share * (p.X - first) / (last - first))
		tally[min(max(at, 0), share-1)]++
	}
	for i, count := range tally {
		if count < 20 {
			t.Errorf("eighth %d of the head has %d feathers", i, count)
		}
	}
}

// TestNoFeatherIsRootedOnAShoebillsEye is an anti-test: a feather on the eye
// would hide the stare.
//
//	tests: birdDresser.headCoat
//	behaviour: no feather on a shoebill's head is rooted on either eye
//	ft:id=manufacture.bird_shoe_head.no_feather_is_rooted_on_a_shoebills_eye
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestNoFeatherIsRootedOnAShoebillsEye(t *testing.T) {
	for _, p := range birdShoeRoots(t) {
		away := math.Hypot(p.X-birdShoeEye.X, p.Y-birdShoeEye.Y)
		if away < .08 && math.Abs(p.Z) > .1 {
			t.Fatalf("a feather is rooted %.3f from the eye's middle", away)
		}
	}
}

// TestAShoebillsNeckIsFeatheredToTheSkull is the test of the neck: under
// the feathers it is down as far as the skull.
//
//	tests: birdBody.feathered, birdNeckPaint.At, birdBody.ruffAt
//	behaviour: a shoebill's neck is down-coloured at the skull, with feathers to its end
//	ft:id=manufacture.bird_shoe_head.a_shoebills_neck_is_feathered_to_the_skull
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAShoebillsNeckIsFeatheredToTheSkull(t *testing.T) {
	body := birdTestBody(t, birdShoebill)
	down := maths.RGB(.1, .2, .3)
	paint := birdNeckPaint{seed: 7, down: down, feathered: body.feathered()}
	top := maths.V(birdTrunkRings+birdJoinRings+birdNeckRings, 0, 0)
	if got := paint.At(top); got != down || body.ruffAt() != 1 {
		t.Errorf("the neck is %v at the skull, its feathers ending at %v",
			got, body.ruffAt())
	}
}

// TestAVulturesNeckStaysNakedPastItsRuff is an anti-test: the vulture keeps its
// ruff and the naked neck past it.
//
//	tests: birdBody.feathered, birdBody.ruffAt
//	behaviour: a vulture is not feathered up the neck, which is bare past the ruff
//	ft:id=manufacture.bird_shoe_head.a_vultures_neck_stays_naked_past_its_ruff
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAVulturesNeckStaysNakedPastItsRuff(t *testing.T) {
	body := birdTestBody(t, birdVulture)
	if body.feathered() || body.ruffAt() != birdRuffAt {
		t.Errorf("a vulture is feathered as far as %v", body.ruffAt())
	}
}

// TestAShoebillsFaceIsPaintedByItsParts is the test of the paints: the pupil is
// darker than the iris, and the nail and the nostril than the bill.
//
//	tests: birdBody.colour, birdShoePaint.At, birdStarePaint.At
//	behaviour: a shoebill's pupil, eye rim, nail and nostril are darker than the iris or bill around them
//	ft:id=manufacture.bird_shoe_head.a_shoebills_face_is_painted_by_its_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestAShoebillsFaceIsPaintedByItsParts(t *testing.T) {
	body := birdTestBody(t, birdShoebill)
	eye := birdStarePaint{seed: 7, iris: body.colour("eye")}
	horn := birdShoePaint{seed: 7, horn: body.colour("bill")}
	mean := func(x float64) float64 {
		sum := 0.0
		for i := 0; i < 400; i++ {
			sum += birdLight(horn.At(maths.V(x+.0005*float64(i),
				-.3+.0015*float64(i), .2)))
		}
		return sum / 400
	}
	iris := birdLight(eye.At(maths.V(.6, 0, .8)))
	if pupil := birdLight(eye.At(maths.V(0, 0, 1))); pupil >= iris {
		t.Errorf("the pupil is %.3f and the iris %.3f", pupil, iris)
	}
	if rim := birdLight(eye.At(maths.V(1, 0, .1))); rim >= iris {
		t.Errorf("the eye's rim is %.3f and the iris %.3f", rim, iris)
	}
	if nail, bill := mean(2.7), mean(1.7); nail >= bill {
		t.Errorf("the nail is %.3f and the bill %.3f", nail, bill)
	}
	nostril := birdShoeNostril
	nostril.Z = .3
	if hole := birdLight(horn.At(nostril)); hole >= mean(1.7)/2 {
		t.Errorf("the nostril is %.3f", hole)
	}
}

// TestANostrilDoesNotRunAcrossTheKeel is an anti-test: the nostril's
// dark is on the bill's two sides and not across its keel.
//
//	tests: birdShoePaint.At
//	behaviour: the bill is lighter on its keel than at the same nostril place out to the side
//	ft:id=manufacture.bird_shoe_head.a_nostril_does_not_run_across_the_keel
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-21
func TestANostrilDoesNotRunAcrossTheKeel(t *testing.T) {
	horn := birdShoePaint{seed: 7, horn: maths.RGB(.5, .4, .3)}
	keel := birdShoeNostril
	side := keel
	side.Z = .3
	if birdLight(horn.At(keel)) <= birdLight(horn.At(side)) {
		t.Errorf("the keel is as dark as the nostril")
	}
}
