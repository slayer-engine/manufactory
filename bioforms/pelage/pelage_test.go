// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package pelage

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// plain is a sparse, checked coat brushed one way.
func plain() Coat {
	return Coat{Length: .01, Radius: .00005, Density: 2e4, Lift: 10, Settle: 2,
		Stray: 0, Drift: 0, Tuft: .01, Ragged: 0, Bends: 2, Gloss: .5, Satin: .4,
		Strokes: []Stroke{{Name: "back", At: Place{0, 0, 0}, Toward: Place{-1, 0, 0}, Reach: .1}}}
}

// square is a flat square of skin, .1 on a side, facing up.
func square() Skin {
	points := []maths.Vec{maths.V(-.05, 0, -.05), maths.V(-.05, 0, .05),
		maths.V(.05, 0, .05), maths.V(.05, 0, -.05)}
	return Skin{Points: points, Rest: points, Faces: [][3]int{{0, 1, 2}, {0, 2, 3}}}
}

// strands is how many strands of two bends a grown coat has, and its corners.
func strands(t *testing.T, coat Coat, skin Skin) (int, []maths.Vec) {
	t.Helper()
	made, err := coat.Grow(skin, TwoTone{}, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(made) == 0 {
		return 0, nil
	}
	points := made[0].Shape.(*mesh.Mesh).Points()
	return len(points) / 5, points
}

// TestHairLiesAlongTheSkin
//
//	tests: Coat.Lie
//	behaviour: the lie is of length one and along the skin, wherever the skin faces, near a stroke and far from it
//	added: 2026-12-22
func TestHairLiesAlongTheSkin(t *testing.T) {
	for _, out := range []maths.Vec{maths.V(0, 1, 0), maths.V(.4, .5, .6).Unit(), maths.V(0, 0, -1)} {
		for _, at := range []maths.Vec{{}, maths.V(.05, .02, -.03), maths.V(4, 4, 4)} {
			lie := plain().Lie(at, out)
			if math.Abs(lie.Len()-1) > 1e-9 || math.Abs(lie.Dot(out)) > 1e-9 {
				t.Errorf("at %v facing %v the hair lies %v", at, out, lie)
			}
		}
	}
}

// TestSkinFacingTheBrushHasNoLie
//
//	tests: Coat.Lie
//	behaviour: skin that faces straight along the only stroke gives the hair no way to lie
//	anti-test of: TestHairLiesAlongTheSkin
//	added: 2026-12-22
func TestSkinFacingTheBrushHasNoLie(t *testing.T) {
	if lie := plain().Lie(maths.Vec{}, maths.V(-1, 0, 0)); lie.Len() != 0 {
		t.Errorf("the hair lies %v", lie)
	}
}

// TestHairTurnsOutFromAWhorl
//
//	tests: Coat.Lie, Whorl
//	behaviour: all round an untwisted whorl the hair lies away from its middle, and on a paired one's far side too
//	added: 2026-12-22
func TestHairTurnsOutFromAWhorl(t *testing.T) {
	coat := plain()
	coat.Whorls = []Whorl{{At: Place{.2, 0, .1}, Reach: .03, Strong: 1.5, Paired: true}}
	for _, middle := range []maths.Vec{maths.V(.2, 0, .1), maths.V(.2, 0, -.1)} {
		for turn := 0.; turn < 6; turn++ {
			away := maths.V(math.Cos(turn), 0, math.Sin(turn))
			if lie := coat.Lie(middle.Add(away.Scale(.004)), maths.Up); lie.Dot(away) < .9 {
				t.Errorf("%v from %v the hair lies %v", away, middle, lie)
			}
		}
	}
}

// TestAWhorlEndsAtItsReach
//
//	tests: Coat.Lie, Whorl
//	behaviour: several reaches from a whorl the hair lies as the stroke says
//	anti-test of: TestHairTurnsOutFromAWhorl
//	added: 2026-12-22
func TestAWhorlEndsAtItsReach(t *testing.T) {
	coat := plain()
	coat.Whorls = []Whorl{{At: Place{.2, 0, .1}, Reach: .03, Strong: 1.5}}
	if lie := coat.Lie(maths.V(.4, 0, .1), maths.Up); lie.Dot(maths.V(-1, 0, 0)) < .999 {
		t.Errorf("the hair lies %v", lie)
	}
}

// TestAPairedStrokeIsBrushedOnBothSides
//
//	tests: Coat.Lie, Stroke
//	behaviour: a paired stroke lies the same way on both sides, mirrored across the middle
//	added: 2026-12-22
func TestAPairedStrokeIsBrushedOnBothSides(t *testing.T) {
	coat := plain()
	coat.Strokes = []Stroke{{At: Place{0, 0, .1}, Toward: Place{-1, 0, 1}, Reach: .02, Paired: true}}
	right, left := coat.Lie(maths.V(0, 0, .1), maths.Up), coat.Lie(maths.V(0, 0, -.1), maths.Up)
	if right.Sub(across(left)).Len() > 1e-9 || right.Z <= 0 {
		t.Errorf("right %v, left %v", right, left)
	}
}

// TestAnUnpairedStrokeIsBrushedOnce
//
//	tests: Coat.Lie, Stroke
//	behaviour: an unpaired stroke to one side is not mirrored on the other
//	anti-test of: TestAPairedStrokeIsBrushedOnBothSides
//	added: 2026-12-22
func TestAnUnpairedStrokeIsBrushedOnce(t *testing.T) {
	coat := plain()
	coat.Strokes = []Stroke{{At: Place{0, 0, .1}, Toward: Place{-1, 0, 1}, Reach: .02}}
	if left := coat.Lie(maths.V(0, 0, -.1), maths.Up); left.Z <= 0 {
		t.Errorf("the far side lies %v, mirrored", left)
	}
}

// TestACoatGrowsAsDenseAndLongAsItSays
//
//	tests: Coat.Grow
//	behaviour: a square of skin grows its area's worth of strands, none reaching further than a strand's length
//	added: 2026-12-22
func TestACoatGrowsAsDenseAndLongAsItSays(t *testing.T) {
	count, points := strands(t, plain(), square())
	if want := 200; count < want*9/10 || count > want*11/10 {
		t.Errorf("%d strands, want about %d", count, want)
	}
	for _, p := range points {
		if p.Y > .01 || p.Y < -.0001 || p.X < -.0601 {
			t.Fatalf("a strand reaches %v", p)
		}
	}
}

// TestABarePatchGrowsNothing
//
//	tests: Coat.Grow, Coat.Here, Patch
//	behaviour: skin wholly inside a patch of no density has no strand
//	anti-test of: TestACoatGrowsAsDenseAndLongAsItSays
//	added: 2026-12-22
func TestABarePatchGrowsNothing(t *testing.T) {
	coat := plain()
	coat.Patches = []Patch{{At: Place{0, 0, 0}, Size: Place{1, 1, 1}, Soft: .1, Length: 1}}
	if count, _ := strands(t, coat, square()); count != 0 {
		t.Errorf("%d strands on bare skin", count)
	}
}

// TestACoarserCoatCoversAsMuch
//
//	tests: Coat.Coarser
//	behaviour: a third of the strands, each three times as wide, cover the same skin
//	added: 2026-12-22
func TestACoarserCoatCoversAsMuch(t *testing.T) {
	fine := plain()
	coarse := fine.Coarser(3)
	if math.Abs(coarse.Density*coarse.Radius-fine.Density*fine.Radius) > 1e-9 ||
		coarse.Density >= fine.Density {
		t.Errorf("density %v, radius %v", coarse.Density, coarse.Radius)
	}
}

// TestACoarserCoatIsNotLonger
//
//	tests: Coat.Coarser
//	behaviour: a coarser coat keeps the length and the lie of the fine one
//	anti-test of: TestACoarserCoatCoversAsMuch
//	added: 2026-12-22
func TestACoarserCoatIsNotLonger(t *testing.T) {
	fine := plain()
	if coarse := fine.Coarser(3); coarse.Length != fine.Length || coarse.Lift != fine.Lift {
		t.Errorf("length %v, lift %v", coarse.Length, coarse.Lift)
	}
}

// TestACoatIsDrawnNoThinnerThanAsked
//
//	tests: Coat.AtLeast, Coat.Root, Coat.Grow
//	behaviour: quadrupling hair width quarters the count, while a smaller minimum leaves it unchanged
//	ft:id=bioforms.pelage.no_thinner_than_asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestACoatIsDrawnNoThinnerThanAsked(t *testing.T) {
	coat := plain()
	coat.Density = 1e6
	all, _ := strands(t, coat, square())
	wide := 2 * coat.Radius // but each hair is up to a fifth off it
	few, _ := strands(t, coat.AtLeast(4*wide), square())
	if share := float64(few) / float64(all); share < .2 || share > .35 {
		t.Errorf("%d hairs of %d are left", few, all)
	}
	if same, _ := strands(t, coat.AtLeast(wide/2), square()); same != all {
		t.Errorf("%d hairs, and %d when thinner ones are allowed", all, same)
	}
	if _, err := coat.AtLeast(-wide).Grow(square(), TwoTone{}, 1); err == nil {
		t.Error("a coat was grown of hairs less than nothing wide")
	}
}

// TestACoatThatCannotGrowIsRefused
//
//	tests: Coat.Validate, Coat.Grow
//	behaviour: each number out of its range is refused, and nothing is grown from it
//	added: 2026-12-22
func TestACoatThatCannotGrowIsRefused(t *testing.T) {
	for name, spoil := range map[string]func(*Coat){
		"no length":     func(c *Coat) { c.Length = 0 },
		"fat":           func(c *Coat) { c.Radius = c.Length },
		"no density":    func(c *Coat) { c.Density = 0 },
		"endless":       func(c *Coat) { c.Density = math.Inf(1) },
		"lifted back":   func(c *Coat) { c.Lift = 120 },
		"no tuft":       func(c *Coat) { c.Tuft = 0 },
		"one bend":      func(c *Coat) { c.Bends = 1 },
		"glossier":      func(c *Coat) { c.Gloss = 2 },
		"not a number":  func(c *Coat) { c.Stray = math.NaN() },
		"unbrushed":     func(c *Coat) { c.Strokes = nil },
		"wayless":       func(c *Coat) { c.Strokes[0].Toward = Place{} },
		"weak whorl":    func(c *Coat) { c.Whorls = []Whorl{{Reach: .1}} },
		"flat patch":    func(c *Coat) { c.Patches = []Patch{{Soft: 1, Length: 1}} },
		"hairless long": func(c *Coat) { c.Patches = []Patch{{Size: Place{1, 1, 1}, Soft: 1}} },
	} {
		coat := plain()
		spoil(&coat)
		if _, err := coat.Grow(square(), TwoTone{}, 1); !errors.Is(err, ErrCoat) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestACheckedCoatIsNotRefused
//
//	tests: Coat.Validate
//	behaviour: a plain coat and a combed one are allowed
//	anti-test of: TestACoatThatCannotGrowIsRefused
//	added: 2026-12-22
func TestACheckedCoatIsNotRefused(t *testing.T) {
	if err := errors.Join(plain().Validate(), plain().Combed().Validate()); err != nil {
		t.Error(err)
	}
}

// TestASwatchWearsItsCoat
//
//	tests: Swatch, Coat.Combed, Under
//	behaviour: a swatch is a closed hide with hair on it, inside its box, and its hide is darker than its hair
//	added: 2026-12-22
func TestASwatchWearsItsCoat(t *testing.T) {
	paint := TwoTone{Dark: maths.RGB(.2, .2, .2), Light: maths.RGB(.4, .4, .4)}
	coat := plain().Combed()
	if len(coat.Strokes) != 2 || len(coat.Whorls) != 1 || len(coat.Patches) != 0 {
		t.Fatal("the swatch needs two strokes, one whorl and no patches")
	}
	made, box, err := Swatch(coat, paint, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(made) != 2 || !made[0].Shape.(*mesh.Mesh).Closed() {
		t.Fatalf("%d parts, the first closed or not", len(made))
	}
	if box.Min.Y > 0 || box.Max.Y < .11 || box.Max.X < .11 {
		t.Errorf("box %v", box)
	}
	top := maths.V(0, .05, 0)
	if under, over := (Under{paint}).At(top), paint.At(top); under.R >= over.R {
		t.Errorf("hide %v, hair %v", under, over)
	}
}

// TestASwatchOfABadCoatIsNotMade
//
//	tests: Swatch
//	behaviour: a coat that cannot grow gives no swatch
//	anti-test of: TestASwatchWearsItsCoat
//	added: 2026-12-22
func TestASwatchOfABadCoatIsNotMade(t *testing.T) {
	bad := plain()
	bad.Length = 0
	if made, _, err := Swatch(bad, TwoTone{}, 5); err == nil || made != nil {
		t.Errorf("made %d parts, %v", len(made), err)
	}
}

// TestASleekCoatShinesAsOneSurface
//
//	tests: Coat.Grow
//	behaviour: a sleek coat's strands stand where a plain one's do, and shade the way the skin faces
//	added: 2026-12-22
func TestASleekCoatShinesAsOneSurface(t *testing.T) {
	facing := func(sleek float64) (float64, []maths.Vec) {
		coat := plain()
		coat.Sleek = sleek
		made, err := coat.Grow(square(), TwoTone{}, 3)
		if err != nil {
			t.Fatal(err)
		}
		shape := made[0].Shape.(*mesh.Mesh)
		sum, normals := 0., shape.VertexNormals()
		for _, one := range normals {
			sum += one.Y
		}
		return sum / float64(len(normals)), shape.Points()
	}
	round, before := facing(0)
	flat, after := facing(1)
	if flat < .95 {
		t.Errorf("a wholly sleek coat faces up by %.2f", flat)
	}
	if round > .5 {
		t.Errorf("a plain coat faces up by %.2f, as a sleek one does", round)
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("corner %d moved from %v to %v", i, before[i], after[i])
		}
	}
}

// TestAFewHairsStandPastTheRest
//
//	tests: Guard, Coat.strand
//	behaviour: with a fifth guard hairs about a fifth of strands grow longer and the rest are left as they were
//	added: 2026-12-23
func TestAFewHairsStandPastTheRest(t *testing.T) {
	count, before := strands(t, plain(), square())
	coat := plain()
	coat.Guard = Guard{Share: .2, Length: 2, Lift: 10}
	same, after := strands(t, coat, square())
	if count != same || count == 0 {
		t.Fatalf("%d strands, and %d with guard hairs", count, same)
	}
	reach := func(points []maths.Vec, one int) float64 {
		far := 0.
		for _, corner := range points[one*5 : one*5+5] {
			far = math.Max(far, corner.Sub(points[one*5]).Len())
		}
		return far
	}
	longer := 0
	for one := range count {
		was, is := reach(before, one), reach(after, one)
		if is > was*1.3 {
			longer++
		} else if is != was {
			t.Fatalf("strand %d reaches %v and reached %v", one, is, was)
		}
	}
	if share := float64(longer) / float64(count); math.Abs(share-.2) > .06 {
		t.Errorf("%.3f of the strands are longer, want a fifth", share)
	}
}

// TestACoatIsNotAllGuardHairs
//
//	tests: Guard.checked, Coat.Validate
//	behaviour: guard hair shares, lengths and lifts out of range, or not numbers, are refused
//	anti-test of: TestAFewHairsStandPastTheRest
//	added: 2026-12-23
func TestACoatIsNotAllGuardHairs(t *testing.T) {
	for _, bad := range []Guard{{Share: .5, Length: 2}, {Share: -.1, Length: 2},
		{Share: .1, Length: .5}, {Share: .1, Length: 9}, {Share: .1, Length: 2, Lift: 80},
		{Share: math.NaN(), Length: 2}} {
		coat := plain()
		coat.Guard = bad
		if err := coat.Validate(); !errors.Is(err, ErrCoat) {
			t.Errorf("%+v gave %v", bad, err)
		}
	}
}

// TestACoatCannotBeMoreThanSleek
//
//	tests: Coat.Validate
//	behaviour: a sleek past one or that is no number is refused
//	anti-test of: TestASleekCoatShinesAsOneSurface
//	added: 2026-12-22
func TestACoatCannotBeMoreThanSleek(t *testing.T) {
	for _, bad := range []float64{-.1, 1.1, math.NaN()} {
		coat := plain()
		coat.Sleek = bad
		if err := coat.Validate(); !errors.Is(err, ErrCoat) {
			t.Errorf("sleek %v gave %v", bad, err)
		}
	}
}
