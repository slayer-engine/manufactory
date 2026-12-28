// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package whales

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// twoOfAKind is a book of two animals of one species and an orca that swims.
const twoOfAKind = `profiles:
  - kind: big
    of: common-dolphin
    length: 2.3
    self: {dark: 1.2, fin: {height: 1.2, nicks: [[.5, 1, .8]]}}
    swims: {seed: 1, path: [[0, 0, -1, 0], [4, 12, -1, 0]]}
  - kind: small
    of: common-dolphin
    length: 1.7
  - kind: black-one
    of: orca
    swims: {seed: 2, path: [[0, 0, -3, 0], [4, 12, -3, 0]]}
`

// TestOneAnimalOfASpeciesSaysOnlyWhatDiffers
//
//	tests: Read, Book.readDolphins
//	behaviour: a row that is of a species takes its shape and keeps its own
//	length, self and swim
//	ft:id=manufacture.dolphin_book.one_animal_of_a_species_says_only_what_differs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestOneAnimalOfASpeciesSaysOnlyWhatDiffers(t *testing.T) {
	book, err := Read("two.yaml", []byte(twoOfAKind))
	if err != nil {
		t.Fatal(err)
	}
	big, _ := book.Get("big")
	small, _ := book.Get("small")
	if big.Dolphin == nil || big.Dolphin != small.Dolphin {
		t.Error("two of a species do not share its shape")
	}
	if big.long() != 2.3 || small.long() != 1.7 {
		t.Errorf("they are %g and %g m long", big.long(), small.long())
	}
	black, _ := book.Get("black-one")
	if black.Dolphin != nil || !black.Performs() {
		t.Error("an orca whose row swims is not swum by the rig")
	}
	if plain, _ := Default().Get("orca"); plain.Performs() {
		t.Error("the orca kept with the code is no longer made as she was")
	}
}

// TestADolphinsRowThatCannotBeIsRefused
//
//	tests: Read, Book.addAnimal
//	behaviour: each slip in a row is refused with the row's own name
//	ft:id=manufacture.dolphin_book.a_dolphins_row_that_cannot_be_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADolphinsRowThatCannotBeIsRefused(t *testing.T) {
	for _, slip := range []struct{ from, to, says string }{
		{"of: common-dolphin\n    length: 1.7", "of: unicorn\n    length: 1.7",
			"no species"},
		{"length: 1.7", "length: 17", "length is metres"},
		{"height: 1.2,", "height: 9,", "big"},
		{"kind: small", "kind: big", "duplicate"},
		{"[4, 12, -1, 0]", "[0, 12, -1, 0]", "must come after"},
		{"seed: 2,", "seed: 2, sings: true,", "sings"},
		{"of: orca\n", "of: orca\n    length: 3\n", "takes no length"},
	} {
		raw := strings.Replace(twoOfAKind, slip.from, slip.to, 1)
		if raw == twoOfAKind {
			t.Fatalf("%q is not in the book", slip.from)
		}
		if _, err := Read("two.yaml", []byte(raw)); err == nil ||
			!strings.Contains(err.Error(), slip.says) {
			t.Errorf("%q in place of %q: %v", slip.to, slip.from, err)
		}
	}
}

// TestADolphinWearsItsMarksWhereItShould
//
//	tests: dolphinPaint.At
//	behaviour: a common dolphin is dark above, white below, tan in front and
//	grey behind, the same on both sides
//	ft:id=manufacture.dolphin_book.a_dolphin_wears_its_marks_where_it_should
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADolphinWearsItsMarksWhereItShould(t *testing.T) {
	kind, _ := Default().Get("common-dolphin")
	shape := newDolphinShape(kind.Dolphin, kind.long()/100)
	paint := newDolphinPaint(shape, DolphinSelf{}, 1)
	on := func(along, up, side float64) maths.Light {
		way := maths.V(0, up, side).Unit()
		from := maths.V(shape.along(along), shape.body.at(shape.along(along)).middle, 0)
		return paint.At(shape.outward(from, way))
	}
	bright := func(colour maths.Light) float64 {
		return (colour.R + colour.G + colour.B) / 3
	}
	above, below := on(35, 1, .1), on(50, -1, .1)
	if bright(above)*4 > bright(below) {
		t.Errorf("above is %v and below %v", above, below)
	}
	front, rear := on(33, .02, 1), on(74, .1, 1)
	if front.R < 1.2*front.B || rear.R > 1.1*rear.B {
		t.Errorf("the front patch is %v and the rear %v", front, rear)
	}
	other := on(33, .02, -1)
	if share := bright(other) / bright(front); share < .7 || share > 1.4 {
		t.Errorf("its sides are two animals: %v and %v", front, other)
	}
	if other == front {
		t.Error("its sides are one side in a mirror")
	}
}

// TestBothLidsMeetWhenAnEyeShuts
//
//	tests: lidTurn, lidLines
//	behaviour: all along the opening both edges turn to one line, the corners
//	stay, and skin far from the eye does not move
//	ft:id=manufacture.dolphin_book.both_lids_meet_when_an_eye_shuts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestBothLidsMeetWhenAnEyeShuts(t *testing.T) {
	on := func(u, v float64) maths.Vec {
		return maths.V(u, v, math.Sqrt(lidOver*lidOver-u*u-v*v))
	}
	stands := func(at maths.Vec) float64 {
		return math.Atan2(at.Y, at.Z) + lidTurn(at)
	}
	for u := -.6; u <= .6; u += .2 {
		upper, lower, _ := lidLines(u)
		if upper-lower < .3 {
			t.Errorf("at %.1f the eye is open by %.2f", u, upper-lower)
		}
		over, under := stands(on(u, upper)), stands(on(u, lower))
		if math.Abs(over-under) > 1e-9 {
			t.Errorf("at %.1f the lids stop %.3f radians apart", u, over-under)
		}
	}
	for _, still := range []maths.Vec{maths.V(lidLong, 0, .7),
		maths.V(0, 0, 3), maths.V(2.4, 1, 1)} {
		if turns := lidTurn(still); math.Abs(turns) > 1e-9 {
			t.Errorf("%v turns %.3f", still, turns)
		}
	}
}

// TestALipShutsBehindTheOther
//
//	tests: dolphinShape.jaw, dolphinShape.between
//	behaviour: with the mouth shut the lower lip stands a little over the line,
//	and the skin at the corner folds away to it
//	ft:id=manufacture.dolphin_book.a_lip_shuts_behind_the_other
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALipShutsBehindTheOther(t *testing.T) {
	kind, _ := Default().Get("common-dolphin")
	shape := newDolphinShape(kind.Dolphin, kind.long()/100)
	unit := shape.unit
	at := func(reach, angle float64) maths.Vec {
		angle += shape.mouthRise
		x := shape.corner.X + reach*math.Cos(angle)
		return maths.V(x, shape.corner.Y+reach*math.Sin(angle)+shape.smile(x), 0)
	}
	line := func(p maths.Vec) float64 {
		from := shape.fromCorner(p)
		return from.Y - from.X*math.Tan(shape.mouthRise)
	}
	lip := dolphinOpen - math.Asin(lipRaised*unit/(8*unit))
	shut, goes, inside := shape.jaw(at(8*unit, -lip))
	if goes != 1 || math.Abs(inside) > 1e-9 {
		t.Fatalf("the lower lip goes %.2f, %.5f m into the mouth", goes, inside)
	}
	if up := line(shut) / unit; math.Abs(up-lipRaised) > .01 {
		t.Errorf("shut, the lower lip stands %.3f over the line", up)
	}
	for _, angle := range []float64{-.05, -.15} {
		shut, _, _ := shape.jaw(at(.5*unit, angle))
		if off := line(shut) / unit; math.Abs(off) > .005 {
			t.Errorf("the corner's skin is %.4f off the line", off)
		}
	}
}

// TestADolphinIsWholeAsAShape
//
//	tests: dolphinShape.away
//	behaviour: its fins and flukes are part of it, there is a notch between the
//	flukes, and its jaw opens on nothing
//	ft:id=manufacture.dolphin_book.a_dolphin_is_whole_as_a_shape
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestADolphinIsWholeAsAShape(t *testing.T) {
	for _, name := range []string{"common-dolphin", "bottlenose-dolphin"} {
		kind, _ := Default().Get(name)
		form := kind.Dolphin
		shape := newDolphinShape(form, kind.long()/100)
		unit := shape.unit
		finUp := (form.Fin.Foot + form.Fin.High) / 2 * unit
		front, back, _, _ := shape.fin.edges(finUp - form.Fin.Foot*unit)
		level := form.Flukes.Level * unit
		half := form.Flukes.Span / 2 * unit
		fore, aft, _, _ := shape.flukes.edges(half)
		_, notch, _, _ := shape.flukes.edges(0)
		for what, at := range map[string]struct {
			place  maths.Vec
			inside bool
		}{
			"middle":       {maths.V(0, shape.body.at(0).middle, 0), true},
			"fin":          {maths.V((front+back)/2, finUp, 0), true},
			"right fluke":  {maths.V((fore+aft)/2, level, half), true},
			"left fluke":   {maths.V((fore+aft)/2, level, -half), true},
			"notch":        {maths.V(notch-unit, level, 0), false},
			"past the tip": {maths.V(shape.along(-2), shape.corner.Y, 0), false},
		} {
			if gap := shape.away(at.place); (gap < 0) != at.inside {
				t.Errorf("%s, %s: %.4f m outside", name, what, gap)
			}
		}
	}
}
