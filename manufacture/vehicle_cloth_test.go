// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// aTowel is a towel over a rail.
func aTowel() vehiclePartSpec {
	return vehiclePartSpec{Name: "towel", Shape: "hung-cloth", Seed: 3,
		Cloth: &vehicleCloth{Wide: .4, Front: .6, Back: .5, Bar: .012,
			Thick: .007, Folds: 3, Deep: .03, Weave: "terry"}}
}

// aSleeve is a sleeve hanging straight down, with slack in it or none.
func aSleeve(slack *vehicleSlack) vehiclePartSpec {
	return vehiclePartSpec{Name: "sleeve", Shape: "limb", Seed: 5,
		Slack: slack, Limb: [][5]float64{{0, .6, 0, .06, .06},
			{0, .4, 0, .06, .06}, {0, .2, 0, .06, .06}, {0, 0, 0, .06, .06}}}
}

// TestClothHangsOffItsRail
//
//	tests: vehiclePartSpec.hungCloth, vehiclePartSpec.checkCloth
//	behaviour: a towel is inside the room it says, none of it is in the rail,
//	and its two falls do not touch under it
//	ft:id=manufacture.vehicle_cloth.cloth_hangs_off_its_rail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestClothHangsOffItsRail(t *testing.T) {
	spec, b := aTowel(), &showcaseBuild{}
	box, err := spec.checkCloth()
	if err != nil {
		t.Fatal(err)
	}
	if err := spec.hungCloth(b); err != nil {
		t.Fatal(err)
	}
	skin := b.object.native[0].Shape.(*mesh.Mesh).Bounds()
	low, high := skin.Min.Sub(box.Min), box.Max.Sub(skin.Max)
	if min(low.X, low.Y, low.Z, high.X, high.Y, high.Z) < -1e-9 {
		t.Errorf("a towel runs %v, out of %v", skin, box)
	}
	for i := range 40 {
		for k := range 40 {
			across, along := float64(i)/39, spec.Cloth.Front-
				float64(k)/39*(spec.Cloth.Front+spec.Cloth.Back)
			at := spec.Cloth.face(across, along, -1, spec.Seed)
			if off := math.Hypot(at.Y, at.Z); off < spec.Cloth.Bar-1e-6 {
				t.Fatalf("cloth is %.4f from the middle of a rail %.4f",
					off, spec.Cloth.Bar)
			}
			if at.Y < 0 && at.Z*along <= 0 {
				t.Fatalf("the falls cross at %v", at)
			}
		}
	}
}

// TestClothThatCannotHangIsRefused
//
//	tests: vehiclePartSpec.checkCloth, vehicleSlack.check
//	behaviour: no cloth, a weave nobody knows, a cloth as thick as a plank and
//	a sleeve gone in past its middle are refused, and the error says what is
//	taken
//	anti-test of: TestClothHangsOffItsRail
//	ft:id=manufacture.vehicle_cloth.cloth_that_cannot_hang_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestClothThatCannotHangIsRefused(t *testing.T) {
	none, felt, plank := aTowel(), aTowel(), aTowel()
	none.Cloth, felt.Cloth.Weave, plank.Cloth.Thick = nil, "felt", .05
	for name, spec := range map[string]vehiclePartSpec{"none": none,
		"felt": felt, "plank": plank} {
		if _, err := spec.checkCloth(); err == nil ||
			!strings.Contains(err.Error(), "canvas") {
			t.Errorf("%s: %v", name, err)
		}
	}
	gone := aSleeve(&vehicleSlack{Folds: 5, Deep: 1.2})
	if _, err := gone.checkLimb(); err == nil ||
		!strings.Contains(err.Error(), "slack") {
		t.Errorf("a sleeve turned inside out: %v", err)
	}
}

// skinned are the corners of every face of a limb.
func skinned(spec vehiclePartSpec) (places []maths.Vec) {
	for _, one := range spec.carved().surface {
		places = append(places, one[:]...)
	}
	return places
}

// halfway are how far a limb's skin is from its middle, half way down it.
func halfway(spec vehiclePartSpec) (least, most float64) {
	const near = .004
	least = math.Inf(1)
	for _, at := range skinned(spec) {
		if math.Abs(at.Y-.3) < near {
			out := math.Hypot(at.X, at.Z)
			least, most = min(least, out), max(most, out)
		}
	}
	return least, most
}

// TestAnEmptySleeveFallsIn
//
//	tests: vehicleSlack.left, vehiclePartSpec.carved
//	behaviour: a slack sleeve goes in by a quarter or more somewhere, never
//	out of the room it says, and never through its own middle
//	ft:id=manufacture.vehicle_cloth.an_empty_sleeve_falls_in
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAnEmptySleeveFallsIn(t *testing.T) {
	spec := aSleeve(&vehicleSlack{Folds: 6, Deep: .55, Crumple: .15})
	box, err := spec.checkLimb()
	if err != nil {
		t.Fatal(err)
	}
	least, most := halfway(spec)
	if least > .75*most || least < .1*.06 {
		t.Errorf("a slack sleeve is %.4f to %.4f from its middle", least, most)
	}
	for _, at := range skinned(spec) {
		low, high := at.Sub(box.Min), box.Max.Sub(at)
		if min(low.X, low.Y, low.Z, high.X, high.Y, high.Z) < 0 {
			t.Fatalf("%v is out of %v", at, box)
		}
	}
}

// TestALimbWithNoSlackIsAsItWas
//
//	tests: vehicleSlack.left, vehiclePartSpec.carved
//	behaviour: with no slack a limb is full all round: as far out as its
//	section says and no further in than a round one would be
//	anti-test of: TestAnEmptySleeveFallsIn
//	ft:id=manufacture.vehicle_cloth.a_limb_with_no_slack_is_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestALimbWithNoSlackIsAsItWas(t *testing.T) {
	least, most := halfway(aSleeve(nil))
	if least < .06-1e-6 || most > 1.15*.06 {
		t.Errorf("a full limb is %.4f to %.4f from its middle", least, most)
	}
	var slack *vehicleSlack
	if slack.left(1, 1, 1) != 1 || slack.proud() != 0 || slack.check() != nil {
		t.Error("no slack is some")
	}
}

// diveRoom is every part of the dive room, placed.
func diveRoom(t *testing.T) map[string][]maths.Box {
	t.Helper()
	spec, err := builtinSpec("architeuthis-dive-room")
	if err != nil {
		t.Fatal(err)
	}
	row, err := spec.compile()
	if err != nil {
		t.Fatal(err)
	}
	boxes := map[string][]maths.Box{}
	for _, part := range row.parts {
		own, err := part.localBounds()
		if err != nil {
			t.Fatal(err)
		}
		boxes[part.spec.Name] = append(boxes[part.spec.Name],
			transformed(own, part.frame))
	}
	return boxes
}

// TestNoPawGoesThroughTheSole
//
//	tests: builtinSpec, vehicleSpec.compile
//	behaviour: no two slats of the sole are over 1 cm apart, and a skirting
//	covers what is left between the last of them and the wall
//	ft:id=manufacture.vehicle_cloth.no_paw_goes_through_the_sole
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=each is a number held against another, here
//	added: 2026-12-24
func TestNoPawGoesThroughTheSole(t *testing.T) {
	const most = .010 // metres: a small dog's paw is 2.9 cm wide
	boxes := diveRoom(t)
	slats := boxes["sole/slat"]
	for i := 1; i < len(slats); i++ {
		if gap := slats[i].Min.X - slats[i-1].Max.X; gap > most {
			t.Errorf("slats %d and %d are %.3f apart", i, i+1, gap)
		}
	}
	last, wall := slats[len(slats)-1].Max.X, boxes["stbd/low"][0].Min.X
	for _, name := range []string{"sole/skirt", "sole/skirt-fore"} {
		skirt := boxes[name][0]
		if skirt.Min.X > last || skirt.Max.X < wall || skirt.Min.Y > 0 {
			t.Errorf("%s is %v, slats end %.3f, wall %.3f", name, skirt,
				last, wall)
		}
	}
}

// TestNoDogGetsInTheWell
//
//	tests: builtinSpec, vehicleSpec.compile
//	behaviour: the well's glass and cap stand 0.75 or higher all round, the
//	glass begins at the sole, and the ledge for whoever got in is 4 to 9 cm
//	under the water and at least 0.28 wide
//	ft:id=manufacture.vehicle_cloth.no_dog_gets_in_the_well
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=each is a number held against another, here
//	added: 2026-12-24
func TestNoDogGetsInTheWell(t *testing.T) {
	boxes := diveRoom(t)
	for _, name := range []string{"well/cap-fore", "well/cap-aft",
		"well/cap-port", "well/cap-stbd"} {
		if len(boxes[name]) != 1 || boxes[name][0].Max.Y < .75 {
			t.Errorf("%s: %v", name, boxes[name])
		}
	}
	for _, name := range []string{"well/glass-long", "well/glass-short"} {
		for _, box := range boxes[name] {
			if box.Min.Y > 0 || box.Max.Y < .71 {
				t.Errorf("%s runs from %.3f to %.3f", name, box.Min.Y,
					box.Max.Y)
			}
		}
	}
	water := boxes["well/water"][0].Max.Y
	slats := boxes["ledge/slat"]
	under := water - slats[0].Max.Y
	wide := slats[len(slats)-1].Max.Z - slats[0].Min.Z
	if under < .04 || under > .09 || wide < .28 {
		t.Errorf("the ledge is %.3f under, and %.3f wide", under, wide)
	}
}
