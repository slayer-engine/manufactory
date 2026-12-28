// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package primates

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
)

// covered is freckles all over, as thick and dark as they go.
var covered = Freckling{Seed: 9, Many: 1, Dark: 1, Spread: 1}

// freckled is the paint of some freckles on the head the chart was drawn on.
func freckled(t *testing.T, spec Freckling) *frecklePaint {
	t.Helper()
	paint, err := newFrecklePaint(AdultHuman().WithFreckles(spec))
	if err != nil {
		t.Fatal(err)
	}
	return paint
}

// browned is how much of the green a paint takes over a patch of skin, on the
// whole, about a place of the chart.
func browned(paint *frecklePaint, about maths.Vec, wide float64) float64 {
	const count = 24
	sum := 0.0
	for i := range count {
		for k := range count {
			at := about.Add(maths.V(float64(i)/count-.5, float64(k)/count-.5, 0).Scale(wide))
			sum += 1 - paint.over(maths.RGB(1, 1, 1), at, 0).G
		}
	}
	return sum / (count * count)
}

// TestFrecklesLieWhereTheSunFindsThem
//
//	tests: faceMarks.freckled, freckledArms
//	behaviour: they stand thickest on the nose and the upper cheeks, thinner on
//	  the forehead, the temples and the chin, and thinner again on the forearms
//	  and the shoulders; with no spread they keep to the nose and the cheeks
//	ft:id=manufacture.primates.freckles.freckles_lie_where_the_sun_finds_them
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestFrecklesLieWhereTheSunFindsThem(t *testing.T) {
	marks := referenceMarks()
	first := []maths.Vec{marks.noseBridge, marks.cheekbone.Add(maths.V(-.010, 0, 0))}
	second := []maths.Vec{marks.temple, marks.chin.Add(maths.V(.004, .006, 0)),
		mixPoint(marks.glabella, marks.hairline, .5)}
	third := []maths.Vec{{X: .262, Y: .930, Z: -.01}, {X: .160, Y: 1.385, Z: -.01}}
	for i, one := range first {
		for _, two := range second {
			if marks.freckled(one, 1) < 1.5*marks.freckled(two, 1) {
				t.Errorf("%v has %.2f, and %v %.2f", one, marks.freckled(one, 1), two,
					marks.freckled(two, 1))
			}
		}
		if thick := marks.freckled(one, 0); thick < .6 {
			t.Errorf("place %d has %.2f with no spread", i, thick)
		}
	}
	for _, far := range third {
		if thin := marks.freckled(far, 1); thin < .15 || thin > .4 {
			t.Errorf("%v has %.2f", far, thin)
		}
	}
	for _, away := range append(second, third...) {
		if some := marks.freckled(away, 0); some > .02 {
			t.Errorf("%v has %.2f with no spread", away, some)
		}
	}
}

// TestSomeSkinHasNoFreckles
//
//	tests: faceMarks.freckles, frecklePaint.over
//	behaviour: with freckles all over, there is still none on the lids, on the
//	  lips, under the jaw, in the ear or on the crown: the colour there is what
//	  it was, to the bit
//	anti-test of: TestFrecklesLieWhereTheSunFindsThem
//	ft:id=manufacture.primates.freckles.some_skin_has_no_freckles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestSomeSkinHasNoFreckles(t *testing.T) {
	marks, paint := referenceMarks(), freckled(t, covered)
	plain := maths.RGB(.4, .3, .2)
	for name, about := range map[string]maths.Vec{"the lids": marks.eye,
		"the lower lip": marks.lowerLip, "the ear": marks.ear,
		"under the jaw": marks.chin.Add(maths.V(0, -.022, -.03)),
		"the crown":     marks.hairline.Add(maths.V(0, .020, -.02)),
		"the other ear": maths.V(-marks.ear.X, marks.ear.Y, marks.ear.Z)} {
		for i := range 200 {
			at := about.Add(maths.V(.00002*float64(i%20), .00004*float64(i/20), 0))
			if got := paint.over(plain, at, 0); got != plain {
				t.Errorf("%s has a freckle at %v", name, at)
				break
			}
		}
	}
}

// TestAFreckleIsTheSkinsOwnColour
//
//	tests: frecklePaint.over
//	behaviour: on any tone of skin a freckle takes the same share of each band,
//	  the most of the blue and the least of the red, and never adds light
//	ft:id=manufacture.primates.freckles.a_freckle_is_the_skins_own_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestAFreckleIsTheSkinsOwnColour(t *testing.T) {
	const alike = 1e-9
	paint, marks := freckled(t, covered), referenceMarks()
	fair, deep, seen := maths.RGB(.70, .52, .43), maths.RGB(.16, .09, .06), 0
	for i := range 900 {
		at := marks.noseBridge.Add(maths.V(.0006*float64(i%30)-.009, .0005*float64(i/30)-.007, 0))
		one, two := paint.over(fair, at, 0), paint.over(deep, at, 0)
		red, green, blue := one.R/fair.R, one.G/fair.G, one.B/fair.B
		if math.Abs(red-two.R/deep.R)+math.Abs(green-two.G/deep.G)+
			math.Abs(blue-two.B/deep.B) > alike {
			t.Fatalf("%v is another share of %v than of %v", at, fair, deep)
		}
		if red > 1+alike || green > red+alike || blue > green+alike {
			t.Fatalf("the shares left are %.3f, %.3f and %.3f", red, green, blue)
		}
		if green < .8 {
			seen++
		}
	}
	if seen < 60 {
		t.Errorf("only %d of 900 places have a freckle", seen)
	}
}

// TestFrecklesStandInClusters
//
//	tests: frecklePaint.gathered, frecklePaint.over
//	behaviour: over a cheek and the nose some patches are nearly bare and some
//	  have far more than the mean, and one side of a face is not the other's
//	ft:id=manufacture.primates.freckles.freckles_stand_in_clusters
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestFrecklesStandInClusters(t *testing.T) {
	const patch, across, up = .006, 7, 3 // metres, and patches either side
	paint := freckled(t, Freckling{Seed: 4, Many: .5, Dark: .7, Spread: .5})
	middle := referenceMarks().cheekbone
	var all []float64
	sum, uneven := 0.0, 0.0
	for row := -up; row <= up; row++ {
		for column := 1; column <= across; column++ {
			at := maths.V(patch*float64(column), middle.Y+.7*patch*float64(row), middle.Z)
			left := browned(paint, at, patch)
			right := browned(paint, maths.V(-at.X, at.Y, at.Z), patch)
			all = append(all, left, right)
			sum += left + right
			uneven += math.Abs(left - right)
		}
	}
	mean := sum / float64(len(all))
	bare, full := 0, 0
	for _, one := range all {
		if one < .3*mean {
			bare++
		}
		if one > 1.7*mean {
			full++
		}
	}
	if bare < len(all)/10 || full < len(all)/10 {
		t.Errorf("of %d patches %d are bare and %d full", len(all), bare, full)
	}
	if uneven < .25*sum {
		t.Errorf("the sides differ by %.3f in %.3f", uneven, sum)
	}
}

// TestMoreIsMore
//
//	tests: frecklePaint.over
//	behaviour: more of many, and more of dark, each leave the skin browner, and a
//	  quarter of many is about a quarter
//	ft:id=manufacture.primates.freckles.more_is_more
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestMoreIsMore(t *testing.T) {
	brown := func(many, dark float64) float64 {
		paint := freckled(t, Freckling{Seed: 4, Many: many, Dark: dark})
		return browned(paint, referenceMarks().noseBridge, .030)
	}
	whole := brown(1, 1)
	if quarter := brown(.25, 1) / whole; quarter < .15 || quarter > .40 {
		t.Errorf("a quarter is %.2f of the whole", quarter)
	}
	if half := brown(.5, 1) / whole; half < .35 || half > .75 {
		t.Errorf("a half is %.2f of the whole", half)
	}
	if faint := brown(1, .4) / whole; faint < .3 || faint > .8 {
		t.Errorf("the faint are %.2f of the dark", faint)
	}
}

// TestNoFrecklesIsTheSkinAsItWas
//
//	tests: HumanSpec.freckled, freckledSkin.Within, HumanSpec.WithFreckles
//	behaviour: with none asked for, or many at nought, the skin is the very one it
//	  is without the word, and so is every colour in it
//	anti-test of: TestMoreIsMore
//	ft:id=manufacture.primates.freckles.no_freckles_is_the_skin_as_it_was
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoFrecklesIsTheSkinAsItWas(t *testing.T) {
	made := func(spec HumanSpec) texture.Footprinted {
		skin, err := spec.freckled(newHumanSkin(spec))
		if err != nil {
			t.Fatal(err)
		}
		return skin
	}
	plain, some := made(AdultHuman()), made(AdultHuman().WithFreckles(covered))
	none := made(AdultHuman().WithFreckles(Freckling{Seed: 3, Dark: 1, Spread: 1}))
	if _, same := none.(humanSkin); !same {
		t.Errorf("skin without freckles is a %T", none)
	}
	changed := 0
	for i := range 2000 {
		at := maths.V(.0009*float64(i%50)-.022, 1.530+.0008*float64(i/50), .09)
		if plain.Within(at, .0002) != none.Within(at, .0002) {
			t.Fatalf("the skin at %v is another", at)
		}
		if plain.Within(at, .0002) != some.Within(at, .0002) {
			changed++
		}
	}
	if changed < 200 {
		t.Errorf("only %d of 2000 places are changed by freckles all over", changed)
	}
}

// TestFrecklesPastTheirRangeAreRefused
//
//	tests: Freckling.check, HumanSpec.resolved
//	behaviour: a share past one or under nought is refused, and freckles alone
//	  need no living eyes and no weather
//	ft:id=manufacture.primates.freckles.freckles_past_their_range_are_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestFrecklesPastTheirRangeAreRefused(t *testing.T) {
	for _, wrong := range []Freckling{{Many: 1.1}, {Dark: -.1}, {Spread: 2}, {Many: math.NaN()}} {
		if AdultHuman().WithFreckles(wrong).Validate() == nil {
			t.Errorf("%+v was taken", wrong)
		}
	}
	if err := AdultHuman().WithFreckles(covered).Validate(); err != nil {
		t.Error(err)
	}
}
