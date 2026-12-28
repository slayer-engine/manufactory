// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package birds

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// Parrots: the old kea and the young one.

const (
	birdKea      = "kea"
	birdYoungKea = "kea-young"
)

// birdParrotAt is a parrot grown from seed.
func birdParrotAt(t *testing.T, key string, seed uint64) *birdBody {
	t.Helper()
	species, err := birdSpeciesNamed(key)
	if err != nil {
		t.Fatal(err)
	}
	from := sow(seed)
	measures, err := measured(species, from.draw(picking, 0, 0))
	if err != nil {
		t.Fatal(err)
	}
	body, err := newBirdBody(species, measures, from)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// birdSharpest is the sharpest turn, in radians, between one step and the next
// up a column of rings, from one ring to another.
func birdSharpest(rings [][]maths.Vec, side, from, to int) float64 {
	sharpest := 0.
	for i := from; i < to; i++ {
		a := rings[i][side].Sub(rings[i-1][side]).Unit()
		b := rings[i+1][side].Sub(rings[i][side]).Unit()
		sharpest = math.Max(sharpest, math.Acos(math.Min(1, a.Dot(b))))
	}
	return sharpest
}

// birdTestTube is a hide of rings about the way x, of half thickness radius
// at each, wound the usual way or the other.
func birdTestTube(turned bool, places []maths.Vec, radius func(i int) float64) birdHide {
	rings := make([][]maths.Vec, len(places))
	for i, at := range places {
		rings[i] = make([]maths.Vec, birdOutlineSides)
		for k := range rings[i] {
			angle := 2 * math.Pi * float64(k) / birdOutlineSides
			if turned {
				angle = -angle
			}
			rings[i][k] = at.Add(maths.V(0, math.Sin(angle), math.Cos(angle)).Scale(radius(i)))
		}
	}
	return newBirdHide(rings)
}

// TestAParrotsNapeRunsOnIntoItsHead is that there is no step where the
// skull's hide begins: no two steps up the nape turn by as much as a sixth of
// a right angle.
//
//	tests: birdBody.parrotSkin, birdBody.pose
//	behaviour: in three stances, a kea's nape never turns more than 15 degrees from one ring to the next
//	ft:id=manufacture.bird_parrot_skin.a_parrots_nape_runs_on_into_its_head
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAParrotsNapeRunsOnIntoItsHead(t *testing.T) {
	for _, key := range []string{birdKea, birdYoungKea} {
		body := birdTestBody(t, key)
		for _, stance := range []string{Standing, Curious, WingOpened} {
			hide, _ := body.parrotSkin(body.bones.Frames(body.pose(stance)))
			got := birdSharpest(hide.rings, birdOutlineSides/4,
				birdParrotMantle-4, birdParrotNape+6)
			if got > math.Pi/12 {
				t.Errorf("%s %s: the nape turns by %.2f in one step", key, stance, got)
			}
		}
	}
}

// TestAStepAtTheNapeIsSeen is the anti-test of birdSharpest: a thin neck let
// into a wide head, as two hides that only meet, turns sharply.
//
//	tests: newBirdHide
//	behaviour: a tube that steps from radius 3 to 5 measures as turning at least 15 degrees in one step
//	ft:id=manufacture.bird_parrot_skin.a_step_at_the_nape_is_seen
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAStepAtTheNapeIsSeen(t *testing.T) {
	places := []maths.Vec{}
	for i := range 20 {
		places = append(places, maths.V(float64(i), 0, 0))
	}
	stepped := birdTestTube(false, places, func(i int) float64 {
		if i < 10 {
			return 3
		}
		return 5
	})
	if got := birdSharpest(stepped.rings, birdOutlineSides/4, 1, 18); got < math.Pi/12 {
		t.Errorf("a step of two turns by only %.2f", got)
	}
}

// TestAWoundHideFacesOut is that both a hide and its mirror image face out all
// over, and that each knows which it is.
//
//	tests: newBirdHide, birdHide.wound, birdSheet.laid
//	behaviour: a tube built either way round has its normals and a laid feather's faces pointing outward
//	ft:id=manufacture.bird_parrot_skin.a_wound_hide_faces_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAWoundHideFacesOut(t *testing.T) {
	places := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(2, 0, 0), maths.V(3, 0, 0)}
	for _, turned := range []bool{false, true} {
		hide := birdTestTube(turned, places, func(int) float64 { return 1 }).wound()
		if hide.mirrored != turned {
			t.Errorf("turned %v: mirrored is %v", turned, hide.mirrored)
		}
		for r, ring := range hide.rings {
			for k, p := range ring {
				if hide.normals[r][k].Dot(p.Sub(places[r])) <= 0 {
					t.Fatalf("turned %v: ring %d side %d faces in", turned, r, k)
				}
			}
		}
		sheet := birdSheet{}
		sheet.laid(hide, func() {
			sheet.lay(hide, birdQuill{ring: 3, side: 5, long: 1.5, half: .1, rise: .01})
		})
		for _, f := range sheet.faces {
			a, b, c := sheet.points[f[0]], sheet.points[f[1]], sheet.points[f[2]]
			middle := a.Add(b).Add(c).Scale(1. / 3)
			if b.Sub(a).Cross(c.Sub(a)).Dot(maths.V(0, middle.Y, middle.Z)) <= 0 {
				t.Fatalf("turned %v: a feather's face looks in", turned)
			}
		}
	}
}

// TestAWayFromTheMiddleFacesInOverAFold is the anti-test of the wound hide: on
// a tube whose under side doubles back on itself, as a breast that stands out
// past a chin does, the way that goes by each ring's middle is turned about
// from the wound one, and a feather laid by it would lie inside the bird.
//
//	tests: newBirdHide, birdHide.wound
//	behaviour: normals with and without winding agree on top of a bent tube and oppose over its folded underside
//	ft:id=manufacture.bird_parrot_skin.a_way_from_the_middle_faces_in_over_a_fold
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAWayFromTheMiddleFacesInOverAFold(t *testing.T) {
	rings := make([][]maths.Vec, 6)
	for r := range rings {
		for k := range birdOutlineSides {
			across, up := math.Cos(2*math.Pi*float64(k)/birdOutlineSides),
				math.Sin(2*math.Pi*float64(k)/birdOutlineSides)
			rings[r] = append(rings[r], maths.V(.2*float64(r)*(.5+up), up, across))
		}
	}
	plain, wound := newBirdHide(rings), newBirdHide(rings).wound()
	const top, under = birdOutlineSides / 4, 3 * birdOutlineSides / 4
	if plain.normals[3][top].Dot(wound.normals[3][top]) <= 0 {
		t.Error("the two disagree where there is no fold")
	}
	if plain.normals[3][under].Dot(wound.normals[3][under]) >= 0 {
		t.Error("the two agree over the fold")
	}
}

// TestASickleIsAsLongAsItsRowSays is that the bill's straight length is its
// chord, and its length along the curve is the measured 55.3 parts of 48.2.
//
//	tests: birdSickleBill, birdSpecies.pick
//	behaviour: a kea's bill of chord 0.6 is within 3% of that straight and of 55.3/48.2 times it along the curve
//	ft:id=manufacture.bird_parrot_head.a_sickle_is_as_long_as_its_row_says
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASickleIsAsLongAsItsRowSays(t *testing.T) {
	const chord, near = .6, .03
	turn := birdTestBody(t, birdKea).species.pick("bill-turn", 0)
	straight, curved := birdSickleLengths(chord, turn)
	if math.Abs(straight-chord) > near*chord {
		t.Errorf("the bill is %.3f straight, want %.3f", straight, chord)
	}
	if want := 55.3 / 48.2; math.Abs(curved/straight-want) > near*want {
		t.Errorf("along the curve it is %.3f of its straight length, want %.3f",
			curved/straight, want)
	}
}

// birdSickleLengths are a sickle's lengths from cere to tip, straight and
// along the ridge.
func birdSickleLengths(chord, turn float64) (straight, curved float64) {
	upper, _, _ := birdSickleBill(chord, turn, .24, .27)
	ridge := []maths.Vec{}
	for _, p := range upper[3:] { // those before are inside the head
		ridge = append(ridge, maths.V(p.topX, p.topY, 0))
	}
	for i := 1; i < len(ridge); i++ {
		curved += ridge[i].Sub(ridge[i-1]).Len()
	}
	return ridge[len(ridge)-1].Sub(ridge[0]).Len(), curved
}

// TestABillWithNoTurnIsNoSickle is the anti-test: with no turn the curve is no
// longer than the straight.
//
//	tests: birdSickleBill
//	behaviour: a bill given no turn is at most 0.1% longer along its curve than straight across
//	ft:id=manufacture.bird_parrot_head.a_bill_with_no_turn_is_no_sickle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABillWithNoTurnIsNoSickle(t *testing.T) {
	if straight, curved := birdSickleLengths(.6, 0); curved > 1.001*straight {
		t.Errorf("a bill with no turn is %.3f along and %.3f straight", curved, straight)
	}
}

// birdToesBehind is how many of the bird's toes point back.
func birdToesBehind(body *birdBody) int {
	count := 0
	for _, toe := range body.toeTable() {
		if toe.forward < 0 {
			count++
		}
	}
	return count
}

// TestAParrotHasTwoToesBehind is the parrot's foot, and its anti-test: every
// other bird in the book has one.
//
//	tests: birdBody.toeTable
//	behaviour: adult and young keas have two toes pointing back, and every other bird has one
//	ft:id=manufacture.bird_parrot.a_parrot_has_two_toes_behind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAParrotHasTwoToesBehind(t *testing.T) {
	birdEachBody(t, func(key string, body *birdBody) {
		want := 1
		if key == birdKea || key == birdYoungKea {
			want = 2
		}
		if got := birdToesBehind(body); got != want {
			t.Errorf("%s has %d toes behind, want %d", key, got, want)
		}
	})
}

// TestOnlyAParrotTakesAParrotsStances is that the curious stance and the open
// wing are a parrot's, and are refused to every other bird.
//
//	tests: Read, Book.New
//	behaviour: of all the birds, only the two keas can be made curious or with a wing opened
//	ft:id=manufacture.bird_parrot.only_a_parrot_takes_a_parrots_stances
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestOnlyAParrotTakesAParrotsStances(t *testing.T) {
	book, err := Read("birds.yaml", Embedded())
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range book.Species() {
		for _, stance := range birdParrotStances {
			_, err := book.New(key, stance)
			if parrot := key == birdKea || key == birdYoungKea; (err == nil) != parrot {
				t.Errorf("%s in the stance %s: %v", key, stance, err)
			}
		}
	}
}

// TestAParrotIsMadeFromAnySeed is that every stance is made whole from seeds
// that send a feather's root behind the first ring of its hide.
//
//	tests: birdBody.dressed, birdBody.pose
//	behaviour: a young kea from six seeds dresses in four stances into parts between 0.3 and 2 m across
//	ft:id=manufacture.bird_parrot.a_parrot_is_made_from_any_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAParrotIsMadeFromAnySeed(t *testing.T) {
	for seed := uint64(1); seed <= 6; seed++ {
		for _, stance := range []string{Standing, Gliding, Curious, WingOpened} {
			body := birdParrotAt(t, birdYoungKea, seed)
			frames := body.bones.Frames(body.pose(stance))
			parts, box, err := body.dressed(frames, stance, maths.Local())
			if err != nil {
				t.Fatalf("seed %d %s: %v", seed, stance, err)
			}
			if size := box.Max.Sub(box.Min).Len(); len(parts) == 0 || !(size > .3 && size < 2) {
				t.Errorf("seed %d %s: %d parts, %.2f m across", seed, stance, len(parts), size)
			}
		}
	}
}

// birdShownVanes is how many feathers of the dressed bird are of the colour
// that lies under a parrot's wing.
func birdShownVanes(body *birdBody, stance string) int {
	frames := body.bones.Frames(body.pose(stance))
	dress := &birdDresser{body: body, paint: birdVanePaint{seed: 7}, opened: stance == WingOpened}
	dress.wingCoat(frames, true)
	dress.shutCoat(frames)
	if dress.opened {
		dress.armCoat(frames)
	}
	count, want := 0, body.colour("underwing")
	for _, vane := range dress.paint.vanes {
		if vane.vane == want {
			count++
		}
	}
	return count
}

// TestAKeaHidesItsOrangeUntilItOpensItsWing is that no feather of a shut wing
// is orange, and many under the open one are.
//
//	tests: birdDresser.wingCoat, birdDresser.shutCoat, birdDresser.armCoat
//	behaviour: an adult kea has no underwing-coloured feather while standing, and 100 or more with a wing open
//	ft:id=manufacture.bird_parrot.a_kea_hides_its_orange_until_it_opens_its_wing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAKeaHidesItsOrangeUntilItOpensItsWing(t *testing.T) {
	body := birdTestBody(t, birdKea)
	if got := birdShownVanes(body, Standing); got != 0 {
		t.Errorf("%d orange feathers on a shut wing", got)
	}
	if got := birdShownVanes(body, WingOpened); got < 100 {
		t.Errorf("only %d orange feathers under an open wing", got)
	}
}

// TestAShutWingEndsShortOfTheTail is that the shut wing's hide stops before
// the tail does, and lies further back than the feet.
//
//	tests: birdBody.shutHide, birdBody.pose
//	behaviour: a standing kea's shut wings end behind its feet but not as far back as its tail feathers' tips
//	ft:id=manufacture.bird_parrot_wing.a_shut_wing_ends_short_of_the_tail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAShutWingEndsShortOfTheTail(t *testing.T) {
	for _, key := range []string{birdKea, birdYoungKea} {
		body := birdTestBody(t, key)
		frames := body.bones.Frames(body.pose(Standing))
		trunk, _ := body.bones.Find("synsacrum")
		tail, foot := math.Inf(1), body.foot(frames)
		for _, feather := range body.feathers {
			if feather.group == birdRectrix {
				at, _ := body.bones.Find(feather.name)
				tail = math.Min(tail, frames[at].Apply(body.forms[feather.name].(birdVane).tip).X)
			}
		}
		for _, side := range birdSides {
			hide, _ := body.shutHide(frames[trunk], side.sign)
			tip := birdMiddle(hide.rings[0]).X
			if tip <= tail || tip >= foot {
				t.Errorf("%s %s: the wing ends at %.3f, the tail at %.3f, the foot is at %.3f",
					key, side.name, tip, tail, foot)
			}
		}
	}
}

// foot is how far forward the right foot is.
func (body *birdBody) foot(frames []skeleton.Frame) float64 {
	at, _ := body.bones.Find("tarsometatarsus-right")
	return frames[at].Apply(body.bones.Bone(at).Tail()).X
}

// TestAParrotStandsOnTheGround is that a standing parrot's toes and claws rest
// on the ground, none more than a millimetre under it.
//
//	tests: birdBody.parrotFeet, birdBody.parrotClaws
//	behaviour: a standing kea's lowest skin and lowest claw are each within 1 mm below to 4 mm above ground
//	ft:id=manufacture.bird_parrot_foot.a_parrot_stands_on_the_ground
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAParrotStandsOnTheGround(t *testing.T) {
	const deep, high = .001, .004
	for _, key := range []string{birdKea, birdYoungKea} {
		body := birdTestBody(t, key)
		frames := body.bones.Frames(body.pose(Standing))
		points, _ := body.parrotFeet(frames)
		low := math.Inf(1)
		for _, p := range points {
			low = math.Min(low, p.Y)
		}
		claw, _ := birdLowestOf(body, body.parrotClaws(), frames)
		for name, at := range map[string]float64{"skin": low, "claw": claw} {
			if at < -deep || at > high {
				t.Errorf("%s: the lowest %s is at %.4f", key, name, at)
			}
		}
	}
}

// TestNoFeatherIsRootedOnAKeasEye is that the bare ring is left bare.
//
//	tests: birdDresser.parrotCoat, birdBody.parrotSkin, birdBody.parrotPlace
//	behaviour: no feather roots within 0.8 eye-ring radii of a kea's eye, and at least 20 root within 3
//	ft:id=manufacture.bird_parrot_skin.no_feather_is_rooted_on_a_keas_eye
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestNoFeatherIsRootedOnAKeasEye(t *testing.T) {
	body := birdTestBody(t, birdKea)
	frames := body.bones.Frames(body.pose(Standing))
	skull, _ := body.bones.Find("cranium")
	place := body.parrotPlace(frames[skull])
	hide, rest := body.parrotSkin(frames)
	dress := &birdDresser{body: body, paint: birdVanePaint{seed: 7}}
	dress.parrotCoat(hide, rest)
	reach := place(maths.V(1, 0, 0)).Sub(place(maths.Vec{})).Len()
	eye := place(maths.V(birdParrotEye.X, birdParrotEye.Y, .42))
	on, near := 0, 0
	for i, at := range dress.sheet.places {
		if at.X != 0 || at.Y != 0 {
			continue
		}
		switch away := dress.sheet.points[i].Sub(eye).Len() / reach; {
		case away < .8*birdParrotRing:
			on++
		case away < 3*birdParrotRing:
			near++
		}
	}
	if on > 0 || near < 20 {
		t.Errorf("%d feathers rooted on the eye, %d round it", on, near)
	}
}

// TestAMarkIsWhereItIsSaidToBe is a feather's paint: dark at its rim and down
// its shaft, plain between, barred only underneath and only as far as the
// bars go, and wholly plain with nothing asked for.
//
//	tests: birdVaneMark.over
//	behaviour: a feather mark darkens tip and shaft, bars only the inner underside and leaves the rest plain
//	ft:id=manufacture.bird_vane_mark.a_mark_is_where_it_is_said_to_be
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAMarkIsWhereItIsSaidToBe(t *testing.T) {
	plain, dark, pale := maths.RGB(.4, .4, .4), maths.RGB(0, 0, 0), maths.RGB(1, 1, 1)
	mark := birdVaneMark{rim: dark, rimWide: .002, shaft: .0005,
		bar: pale, bars: 3, barTo: .6, toward: 1}
	vane := birdVaneColour{long: .04, half: .012}
	at := func(mark birdVaneMark, t, s float64, under bool) float64 {
		return mark.over(plain, vane, 7, 1, t, s, under).G
	}
	if got := at(mark, .7, .5, false); got != plain.G {
		t.Errorf("between rim and shaft it is %.2f", got)
	}
	if got := at(mark, .995, .3, false); got > .3*plain.G {
		t.Errorf("the tip is %.2f, not dark", got)
	}
	if got := at(mark, .7, 0, false); got > .5*plain.G {
		t.Errorf("the shaft is %.2f, not a line", got)
	}
	// a crescent, not an outline: the side is plain where the tip is dark
	if got := at(mark, .4, .97, false); got < .9*plain.G {
		t.Errorf("the side halfway up is %.2f, as dark as a rim", got)
	}
	if got := at(mark, .1, -.9, true); got < .9 {
		t.Errorf("a bar under the inner web is %.2f, not pale", got)
	}
	if got := at(mark, .8, -.9, true); got != plain.G {
		t.Errorf("past the bars it is %.2f", got)
	}
	if got := at(mark, .1, .9, true); got != plain.G {
		t.Errorf("under the outer web it is %.2f", got)
	}
	for _, s := range []float64{-.99, 0, .5, .99} {
		if got := at(birdVaneMark{}, .97, s, s > 0); got != plain.G {
			t.Errorf("with no mark asked for it is %.2f at %.2f", got, s)
		}
	}
}
