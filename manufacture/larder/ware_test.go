// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package larder

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// printsHere names a folder to put the labels' proofs in, to be looked at.
const printsHere = "LARDER_PROOFS"

// filledIn is a label of an art with everything it leaves open said.
func filledIn(name string) Label {
	return Label{Art: name, Words: []string{"haring", "january"},
		Picture: "sardine"}
}

// TestEveryLabelSaysSomething
//
//	tests: Label.setting
//	behaviour: every art prints, and at least a fiftieth of it is not the
//	colour of its paper
//	ft:id=larder.ware.every_label_says_something
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryLabelSaysSomething(t *testing.T) {
	for _, name := range Arts() {
		made, err := filledIn(name).setting()
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		inked := 0
		for _, dot := range made.dots {
			if dot != made.dots[0] {
				inked++
			}
		}
		if inked*50 < len(made.dots) {
			t.Errorf("%s: %d of %d dots are inked", name, inked,
				len(made.dots))
		}
		if folder := os.Getenv(printsHere); folder != "" {
			proofed(t, made, filepath.Join(folder, name+".png"))
		}
	}
}

// proofed writes a print to a file.
func proofed(t *testing.T, made *Print, file string) {
	t.Helper()
	sheet := image.NewRGBA(image.Rect(0, 0, made.wide, made.high))
	for i, dot := range made.dots {
		sheet.Set(i%made.wide, made.high-1-i/made.wide,
			color.RGBA{dot[0], dot[1], dot[2], 255})
	}
	into, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer into.Close()
	if err := png.Encode(into, sheet); err != nil {
		t.Fatal(err)
	}
}

// TestABlankLabelIsRefused
//
//	tests: Label.Check
//	behaviour: no art, no words where they are wanted, a picture nobody has
//	drawn and words that will not go on are each refused by name
//	anti-test of: TestEveryLabelSaysSomething
//	ft:id=larder.ware.a_blank_label_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestABlankLabelIsRefused(t *testing.T) {
	long := strings.Repeat("very ", 12) + "long"
	for says, label := range map[string]Label{
		"hers":        {},
		"wants words": {Art: "hers", Picture: "orange"},
		"picture":     {Art: "hers", Words: []string{"fig"}, Picture: "boot"},
		"too long":    {Art: "card", Words: []string{long}},
		"no \"Q\"":    {Art: "card", Words: []string{"Q"}},
		"ink": {Art: "card", Words: []string{"fig"},
			Inks: map[string]string{"soot": "mud"}},
	} {
		err := label.Check()
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%+v: %v, which does not say %q", label, err, says)
		}
	}
}

// TestALidReadsFromTheFront
//
//	tests: Skin.FromAbove, Skin.Loft
//	behaviour: over a lid the paper's right is plus x and its foot is the
//	front; round a side the front is the paper's middle and its right is x
//	ft:id=larder.ware.a_lid_reads_from_the_front
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=both ways are checked against the other hand
//	added: 2026-12-23
func TestALidReadsFromTheFront(t *testing.T) {
	plan := Plan{Wide: .05, Deep: .03, Corner: .014}
	lid := &Skin{}
	lid.Loft(plan, [][2]float64{{0, .02}, {.01, .021}}, true, nil)
	for i, face := range lid.Faces {
		if lid.across(face).Y <= 0 {
			t.Fatalf("face %d of a lid looks down", i)
		}
	}
	lid.FromAbove(plan, 0)
	for i, at := range lid.Corners {
		if at.X > .04 && lid.Paint[i].X < .5 || at.Z > .02 &&
			lid.Paint[i].Y > .5 {
			t.Fatalf("%v on a lid is at %v on the paper", at, lid.Paint[i])
		}
	}
	side := &Skin{}
	side.Loft(plan, [][2]float64{{0, 0}, {0, .02}}, false, nil)
	for i, at := range side.Corners {
		front := math.Abs(side.Paint[i].X - .5)
		if at.Z > .0299 && math.Abs(at.X) < 1e-9 && front > 1e-9 {
			t.Errorf("the front is %.3f off the paper's middle", front)
		}
		if at.X > .0499 && side.Paint[i].X < .5 {
			t.Errorf("the right side is on the paper's left")
		}
	}
	for i, face := range side.Faces {
		middle := side.Corners[face[0]]
		if side.across(face).Dot(maths.V(middle.X, 0, middle.Z)) <= 0 {
			t.Fatalf("face %d of a side looks in", i)
		}
	}
}

// wareOf is a ware of a form with what labels it takes on it, shut.
func wareOf(name string) Ware {
	side, top := &Label{Art: "sardine-side"}, &Label{Art: "keg"}
	made := Ware{Form: name, Top: top, Side: side}
	book, _ := wares()
	form := book[name]
	if makings[form.Made].bare {
		made.Top = nil
	}
	if form.Band[1] == 0 && !makings[form.Made].marked {
		made.Side = nil
	}
	if makings[form.Made].shows {
		made.Holds = "something"
	}
	return made
}

// TestEveryWareStaysInItsBox
//
//	tests: Ware.Make, Ware.Box
//	behaviour: every form is made shut, and every tin and box open with
//	fish in it, inside the room it says and at most as high as it is
//	ft:id=larder.ware.every_ware_stays_in_its_box
//	ft:role=correctness
//	ft:inputs=file
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestEveryWareStaysInItsBox(t *testing.T) {
	inside := Contents{Index: 1.466, Bits: []Bit{{Kind: "fish", Lay: "laid",
		Count: 3, Size: [3]float64{.02, .07, .014}}}}
	for _, name := range Wares() {
		shut := wareOf(name)
		all := []Ware{shut}
		book, _ := wares()
		if makings[book[name].Made].opens {
			open := shut
			open.Open, open.Holds = true, "sardines"
			all = append(all, open)
		}
		for _, ware := range all {
			box, err := ware.Box()
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			made, err := ware.Make(inside, 1)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			within(t, name, made, box)
		}
	}
}

// within says which things are outside a box.
func within(t *testing.T, name string, made []thing.Thing, box maths.Box) {
	t.Helper()
	const hair = 1e-6
	for _, one := range made {
		skin := one.Shape.(*mesh.Mesh).Bounds()
		low, high := skin.Min.Sub(box.Min), box.Max.Sub(skin.Max)
		if min(low.X, low.Y, low.Z, high.X, high.Y, high.Z) < -hair {
			t.Errorf("%s: %s runs %v, out of %v", name, one.Material.Name,
				skin, box)
		}
	}
}

// TestAWareThatMakesNoSenseIsRefused
//
//	tests: Ware.read
//	behaviour: a form nobody knows, a tin with no print, and a shut tin that
//	says what it holds are each refused
//	anti-test of: TestEveryWareStaysInItsBox
//	ft:id=larder.ware.a_ware_that_makes_no_sense_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAWareThatMakesNoSenseIsRefused(t *testing.T) {
	held := wareOf("sardine-tin")
	held.Holds = "sardines"
	for says, ware := range map[string]Ware{"paling-tin": wareOf("bucket"),
		"printed": {Form: "sardine-tin"}, "open: true": held} {
		_, err := ware.Box()
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("%+v: %v, which does not say %q", ware, err, says)
		}
	}
}

// ropeRadii are the least and most a skin is from the z axis over a slice of
// it, taking the farthest place in each of many directions.
func ropeRadii(skin *Skin) (least, most float64) {
	const ways = 60
	out := make([]float64, ways)
	for _, at := range skin.Corners {
		if math.Abs(at.Z-.5) > .002 {
			continue
		}
		way := int((math.Atan2(at.Y, at.X) + math.Pi) / fullTurn * ways)
		out[way%ways] = max(out[way%ways], math.Hypot(at.X, at.Y))
	}
	least = math.Inf(1)
	for _, one := range out {
		if one > 0 {
			least, most = min(least, one), max(most, one)
		}
	}
	return least, most
}

// straight is a metre along z in short steps.
func straight() []maths.Vec {
	var line []maths.Vec
	for i := range 401 {
		line = append(line, maths.V(0, 0, .0025*float64(i)))
	}
	return line
}

// TestRopeIsLaidInThreeStrands
//
//	tests: Skin.strand
//	behaviour: a rope's outline goes in between its strands by an eighth of
//	its radius or more and never past a tenth over it, and a strand is back
//	where it began after one lay
//	ft:id=larder.ware.rope_is_laid_in_three_strands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestRopeIsLaidInThreeStrands(t *testing.T) {
	rope := Rope{Radius: .0125}
	skin := &Skin{}
	for strand := range ropeStrands {
		skin.strand(straight(), rope, strand, 1)
	}
	least, most := ropeRadii(skin)
	if least > .875*rope.Radius || most > 1.1*rope.Radius ||
		most < .95*rope.Radius {
		t.Errorf("the rope is %.4f to %.4f out, of %.4f", least, most,
			rope.Radius)
	}
	one := &Skin{}
	one.strand(straight(), rope, 0, 1)
	where := func(z float64) (way float64) {
		var sum maths.Vec
		for _, at := range one.Corners {
			if math.Abs(at.Z-z) < .0012 {
				sum = sum.Add(at)
			}
		}
		return math.Atan2(sum.Y, sum.X)
	}
	lay := ropeLay * 2 * rope.Radius
	turned := math.Remainder(where(.3+lay/2)-where(.3), fullTurn)
	round := math.Remainder(where(.3+lay)-where(.3), fullTurn)
	if math.Abs(math.Abs(turned)-math.Pi) > .15 || math.Abs(round) > .15 {
		t.Errorf("half a lay turns a strand %.2f and a whole one %.2f",
			turned, round)
	}
}

// TestAPoolFloatIsNotRope
//
//	tests: Skin.Cord
//	behaviour: a plain round line has no strands to go in between
//	anti-test of: TestRopeIsLaidInThreeStrands
//	ft:id=larder.ware.a_pool_float_is_not_rope
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestAPoolFloatIsNotRope(t *testing.T) {
	float := &Skin{}
	float.Cord(straight(), .0125, 60, 0, nil)
	if least, most := ropeRadii(float); most-least > .01*most {
		t.Errorf("a plain line is %.5f to %.5f out", least, most)
	}
}

// TestACoilLiesOnTheDeck
//
//	tests: Rope.way, Rope.Make
//	behaviour: a coil of seven turns stands on nought, as high as four turns
//	on one another at most, and is as long as its turns; nothing of it, the
//	twine round its end too, is a twentieth of a millimetre in the deck
//	ft:id=larder.ware.a_coil_lies_on_the_deck
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=a coil too tight for its rope is refused, here
//	added: 2026-12-23
func TestACoilLiesOnTheDeck(t *testing.T) {
	rope := Rope{Radius: .0125, Coil: &Coil{Radius: .2, Turns: 7, Loose: .35}}
	long := measured(rope.way())
	if want := 7 * fullTurn * .188; math.Abs(long-want) > .06*want {
		t.Errorf("seven turns are %.2f m, not about %.2f", long, want)
	}
	box, err := rope.Box()
	if err != nil {
		t.Fatal(err)
	}
	if box.Min.Y < -.005 || box.Max.Y > .11 {
		t.Errorf("the coil is from %.3f to %.3f high", box.Min.Y, box.Max.Y)
	}
	made, err := rope.Make(2)
	if err != nil {
		t.Fatal(err)
	}
	within(t, "coil", made, box)
	for _, one := range made {
		low := one.Shape.(*mesh.Mesh).Bounds().Min.Y
		if low < -.00005 {
			t.Errorf("%s is %.5f m in the deck", one.Material.Name, -low)
		}
	}
	rope.Coil.Radius = .02
	if rope.Check() == nil {
		t.Error("a coil no wider than its rope is allowed")
	}
}

// nearest is the least room between places on a line that are further apart
// along it than some length.
func nearest(line []maths.Vec, along, step float64) float64 {
	least, skip := math.Inf(1), int(along/step)
	for i := range line {
		for k := i + skip; k < len(line); k++ {
			least = min(least, line[i].Sub(line[k]).Len())
		}
	}
	return least
}

// TestACoilDoesNotRunThroughItself
//
//	tests: Rope.coiled, Rope.berth
//	behaviour: the middles of a tight coil's turns are never nearer than
//	eight tenths of a rope; with all of its turns stepping in one place, as
//	the anti-test has them, they are
//	ft:id=larder.ware.a_coil_does_not_run_through_itself
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACoilDoesNotRunThroughItself(t *testing.T) {
	const thick, turns, each = .025, 9, 100
	rope := Rope{Radius: thick / 2, Coil: &Coil{Radius: .2, Turns: turns}}
	line := rope.way()
	if room := nearest(line, .6, ropeStep*rope.Radius); room < .8*thick {
		t.Errorf("turns are %.4f apart, of a rope %.4f thick", room, thick)
	}
	var wrong []maths.Vec
	for i := range turns * each {
		turned := float64(i) / each
		whole := math.Floor(turned)
		step := maths.Smooth(.75, 1, turned-whole)
		out, up := rope.berth(int(whole))
		nextOut, nextUp := rope.berth(int(whole) + 1)
		sine, cosine := math.Sincos(fullTurn * turned)
		out += (nextOut - out) * step
		wrong = append(wrong, maths.V(out*cosine, up+(nextUp-up)*step,
			out*sine))
	}
	if room := nearest(wrong, .6, fullTurn*.2/each); room >= .8*thick {
		t.Errorf("turns that all step at once are %.4f apart", room)
	}
}

// TestACradleFitsItsBottle
//
//	tests: Cradle.Make
//	behaviour: the leather meets the bottle everywhere it goes, sunk by under
//	half a millimetre, the wood does not touch it, and the chocks stand on
//	their foot
//	ft:id=larder.ware.a_cradle_fits_its_bottle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACradleFitsItsBottle(t *testing.T) {
	const radius, foot = .0375, .058
	made, err := Cradle{Foot: foot}.Make([]Chock{{.1, radius}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range made {
		skin := one.Shape.(*mesh.Mesh)
		if !skin.Closed() {
			t.Errorf("%s is not closed", one.Material.Name)
		}
		nearest := math.Inf(1)
		for _, at := range skin.Points() {
			nearest = min(nearest, math.Hypot(at.X, at.Y))
		}
		wood := strings.HasPrefix(one.Material.Name, "cradle,")
		if wood && nearest < radius+.001 {
			t.Errorf("the wood is %.4f from the middle", nearest)
		}
		if !wood && math.Abs(nearest-radius) > .0005 {
			t.Errorf("the leather is %.4f from the middle", nearest)
		}
		if wood && math.Abs(skin.Bounds().Min.Y+foot) > 1e-9 {
			t.Errorf("the chock's foot is at %.4f", skin.Bounds().Min.Y)
		}
	}
}

// TestACradleTooLowIsRefused
//
//	tests: Cradle.Make, StayBar.Check
//	behaviour: a foot that is inside the bottle, and a sleeve past the bar's
//	end, are refused
//	anti-test of: TestACradleFitsItsBottle
//	ft:id=larder.ware.a_cradle_too_low_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestACradleTooLowIsRefused(t *testing.T) {
	if _, err := (Cradle{Foot: .03}).Make([]Chock{{.1, .0375}}, 1); err == nil {
		t.Error("a bottle stands in its shelf")
	}
	bar := StayBar{Length: 1, Radius: .006, Arm: .014}
	if err := bar.Check(); err != nil {
		t.Error(err)
	}
	bar.Sleeves = []float64{.6}
	if bar.Check() == nil {
		t.Error("a sleeve hangs in the air")
	}
}

// TestABarLiesInItsCatches
//
//	tests: StayBar.Make, StayBar.Box, Cap.Over
//	behaviour: a bar, and a cloth cap on a jar, are made inside their room
//	ft:id=larder.ware.a_bar_lies_in_its_catches
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=TestACradleTooLowIsRefused has the bar that is refused
//	added: 2026-12-23
func TestABarLiesInItsCatches(t *testing.T) {
	bar := StayBar{Length: 1, Radius: .006, Arm: -.014, Sleeve: .03,
		Sleeves: []float64{0}, Catches: []float64{-.4, .4}}
	made, err := bar.Make(&thing.Material{Name: "brass"})
	if err != nil {
		t.Fatal(err)
	}
	within(t, "bar", made, bar.Box())
	cloth, err := Cap{Colour: [3]float64{.6, .1, .01}}.Over(.033, .1, .032,
		.085, 1)
	if err != nil {
		t.Fatal(err)
	}
	within(t, "cap", cloth, maths.NewBox(maths.V(-.05, .07, -.05),
		maths.V(.05, .103, .05)))
}
