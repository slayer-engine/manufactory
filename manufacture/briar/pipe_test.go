// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package briar

import (
	"errors"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// captain is the photograph's pipe at seed one, made once for every test.
var captain = sync.OnceValues(func() ([]thing.Thing, error) {
	return Make(Photograph(1), 1)
})

// meshes is the captain's meshes that wear a look.
func meshes(test *testing.T, look string) []*shape.Mesh {
	test.Helper()
	things, err := captain()
	if err != nil {
		test.Fatal(err)
	}
	var found []*shape.Mesh
	for _, one := range things {
		if one.Material.Name == look {
			found = append(found, one.Shape.(*shape.Mesh))
		}
	}
	if len(found) == 0 {
		test.Fatalf("nothing is %s", look)
	}
	return found
}

// pieces is how many parts of a skin share no vertex with one another.
func pieces(count int, faces [][3]int) int {
	head := make([]int, count)
	for i := range head {
		head[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if head[i] != i {
			head[i] = find(head[i])
		}
		return head[i]
	}
	for _, face := range faces {
		head[find(face[1])] = find(face[0])
		head[find(face[2])] = find(face[0])
	}
	roots := map[int]bool{}
	for _, face := range faces {
		roots[find(face[0])] = true
	}
	return len(roots)
}

// TestThePipeIsRealSizeWithItsNoughtAtTheTeeth
//
//	tests: Make, lay
//	behaviour: 145 mm long, the button at nought, the bowl forward along -Z
//	ft:id=manufacture.briar.real_size_with_nought_at_the_teeth
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestThePipeIsRealSizeWithItsNoughtAtTheTeeth(test *testing.T) {
	wood := meshes(test, LookBriar)[0].Bounds()
	stem := meshes(test, LookStem)[0].Bounds()
	long := stem.Max.Z - wood.Min.Z
	if long < .140 || long > .150 {
		test.Errorf("%.4f m long", long)
	}
	if stem.Max.Z < 0 || stem.Max.Z > .003 || stem.Min.Y > 0 ||
		wood.Max.Z > -.06 {
		test.Errorf("stem %+v, wood %+v", stem, wood)
	}
	gold := meshes(test, LookGold)[0].Bounds()
	tall := gold.Max.Y - wood.Min.Y
	across := gold.Max.X - gold.Min.X
	if tall < .048 || tall > .052 || across < .040 || across > .048 {
		test.Errorf("the bowl is %.4f tall and %.4f across", tall, across)
	}
}

// TestAShorterPipeIsShorter
//
//	tests: lay, Bounds
//	behaviour: a shorter spec gives a shorter box, so length is not fixed
//	anti-test of: TestThePipeIsRealSizeWithItsNoughtAtTheTeeth
//	ft:id=manufacture.briar.a_shorter_pipe_is_shorter
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAShorterPipeIsShorter(test *testing.T) {
	short := Photograph(1)
	short.Length = .105
	got, long := Bounds(short), Bounds(Photograph(1))
	if d := (long.Max.Z - long.Min.Z) - (got.Max.Z - got.Min.Z); math.Abs(
		d-.04) > 1e-9 {
		test.Fatalf("40 mm shorter gave %.4f", d)
	}
}

// TestEveryPartStaysInTheBoxSaidWithoutMaking
//
//	tests: Bounds, Make
//	behaviour: no mesh of a bent or a straight pipe leaves the box
//	ft:id=manufacture.briar.every_part_stays_in_the_box
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestEveryPartStaysInTheBoxSaidWithoutMaking(test *testing.T) {
	straight := Photograph(1)
	straight.Bend, straight.Length = 0, .105
	made, err := Make(straight, 1)
	if err != nil {
		test.Fatal(err)
	}
	bent, err := captain()
	if err != nil {
		test.Fatal(err)
	}
	for _, one := range []struct {
		box    maths.Box
		things []thing.Thing
	}{{Bounds(straight), made}, {Bounds(Photograph(1)), bent}} {
		for _, part := range one.things {
			if got := part.Shape.Bounds(); !holds(one.box, got) {
				test.Errorf("%s: %+v leaves %+v", part.Material.Name, got, one.box)
			}
		}
	}
}

// holds says whether one box lies inside another.
func holds(outer, inner maths.Box) bool {
	return inner.Min.X >= outer.Min.X && inner.Min.Y >= outer.Min.Y &&
		inner.Min.Z >= outer.Min.Z && inner.Max.X <= outer.Max.X &&
		inner.Max.Y <= outer.Max.Y && inner.Max.Z <= outer.Max.Z
}

// TestABoxTooSmallIsCaught
//
//	tests: Bounds
//	behaviour: the check of the box fails a part that pokes out of it
//	anti-test of: TestEveryPartStaysInTheBoxSaidWithoutMaking
//	ft:id=manufacture.briar.a_box_too_small_is_caught
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestABoxTooSmallIsCaught(test *testing.T) {
	box := Bounds(Photograph(1))
	poking := box
	poking.Max.Z += .001
	if holds(box, poking) {
		test.Fatal("a part past the box was held")
	}
}

// TestTheWoodIsOneSkinWithTheChamberCut
//
//	tests: layout.skin, layout.field
//	behaviour: bowl and shank are one closed piece, hollow where the bore is
//	ft:id=manufacture.briar.one_skin_with_the_chamber_cut
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheWoodIsOneSkinWithTheChamberCut(test *testing.T) {
	wood := meshes(test, LookBriar)[0]
	if !wood.Closed() || pieces(len(wood.Vertices), wood.Faces) != 1 {
		test.Fatalf("closed %v, %d pieces", wood.Closed(),
			pieces(len(wood.Vertices), wood.Faces))
	}
	spec := Photograph(1)
	field := lay(spec).field(profile(spec))
	radius := boreRadius(spec)
	half := spec.BowlHeight / 2
	if field(maths.V(0, half, 0)) <= 0 || field(maths.V(0, half, radius+.003)) >= 0 {
		test.Error("the chamber is not cut, or its wall is not wood")
	}
}

// TestUnderTheChamberIsSolidWood
//
//	tests: layout.field, Spec.chamber
//	behaviour: the bore stops short of the heel
//	anti-test of: TestTheWoodIsOneSkinWithTheChamberCut
//	ft:id=manufacture.briar.under_the_chamber_is_solid
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestUnderTheChamberIsSolidWood(test *testing.T) {
	spec := Photograph(1)
	field := lay(spec).field(profile(spec))
	if field(maths.V(0, spec.BowlHeight*boreFloor/2, 0)) >= 0 {
		test.Fatal("the bore runs through the heel")
	}
}

// reliefSpread is how far the gold of a band stands from the bowl's axis at
// one height, the most less the least.
func reliefSpread(made sheet, up float64) float64 {
	least, most := math.Inf(1), math.Inf(-1)
	for _, p := range made.points {
		if math.Abs(p.Y-up) < .00008 {
			out := math.Hypot(p.X, p.Z)
			least, most = math.Min(least, out), math.Max(most, out)
		}
	}
	return most - least
}

// TestTheRimBandStandsInRelief
//
//	tests: rim, band.turned, chasing.height
//	behaviour: the work stands about a millimetre proud of its ground
//	ft:id=manufacture.briar.the_rim_band_stands_in_relief
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheRimBandStandsInRelief(test *testing.T) {
	gold := rim(Photograph(1), 1)
	made, _ := gold.turned()
	middle := gold.section[lipRows+1+beltRows/2].up
	if got := reliefSpread(made, middle); got < .0008 {
		test.Fatalf("the work stands only %.5f m", got)
	}
}

// TestTheRimsLipIsPlainAndRound
//
//	tests: lip, band.turned
//	behaviour: the flat top of the band carries no work
//	anti-test of: TestTheRimBandStandsInRelief
//	ft:id=manufacture.briar.the_rims_lip_is_plain
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheRimsLipIsPlainAndRound(test *testing.T) {
	spec := Photograph(1)
	made, _ := rim(spec, 1).turned()
	mouth := boreShare*spec.BowlWidth/2 + .0018
	for _, p := range made.points {
		if math.Abs(math.Hypot(p.X, p.Z)-mouth) < 1e-6 &&
			math.Abs(p.Y-spec.BowlHeight) > 1e-9 {
			test.Fatalf("the lip is not flat at %+v", p)
		}
	}
}

// packTop is the highest of the tobacco and its ash.
func packTop(things []thing.Thing) float64 {
	top := math.Inf(-1)
	for _, one := range things {
		if name := one.Material.Name; name == LookTobacco || name == LookAsh {
			top = math.Max(top, one.Shape.Bounds().Max.Y)
		}
	}
	return top
}

// TestAFullerPipeHasMoreTobacco
//
//	tests: pack, surface
//	behaviour: the tobacco stands higher the fuller the pipe
//	ft:id=manufacture.briar.a_fuller_pipe_has_more_tobacco
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAFullerPipeHasMoreTobacco(test *testing.T) {
	low, high := Photograph(1), Photograph(1)
	low.Fill, high.Fill = .2, .9
	lows := pack(low, 1).points
	highs := pack(high, 1).points
	top := func(points []maths.Vec) float64 {
		return slices.MaxFunc(points, func(a, b maths.Vec) int {
			return int(math.Copysign(1, a.Y-b.Y))
		}).Y
	}
	if top(highs)-top(lows) < .012 {
		test.Fatalf("fuller %.4f, emptier %.4f", top(highs), top(lows))
	}
}

// TestASmokedOutPipeHasNone
//
//	tests: layout.fitted
//	behaviour: at fill nought there is cake but no tobacco and no ash
//	anti-test of: TestAFullerPipeHasMoreTobacco
//	ft:id=manufacture.briar.a_smoked_out_pipe_has_none
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASmokedOutPipeHasNone(test *testing.T) {
	spec := Photograph(1)
	spec.Fill = 0
	things, err := lay(spec).fitted(nil, dressed(spec, 1, maths.Vec{}), 1)
	if err != nil {
		test.Fatal(err)
	}
	if !math.IsInf(packTop(things), -1) || len(things) != 2 {
		test.Fatalf("%d parts, top %g", len(things), packTop(things))
	}
}

// TestASeedChangesGrainWearAndFill
//
//	tests: Photograph, Grain.At
//	behaviour: two seeds differ in grain, fill and wear
//	ft:id=manufacture.briar.a_seed_changes_grain_wear_and_fill
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASeedChangesGrainWearAndFill(test *testing.T) {
	one, two := Photograph(1), Photograph(2)
	if one.Fill == two.Fill || one.Wear == two.Wear {
		test.Errorf("fill and wear held: %+v", two)
	}
	differ := 0
	for i := range 100 {
		at := maths.V(.02, float64(i)*.0004, .004)
		a := Grain{Seed: 1, Tall: .05}.At(at)
		if a != (Grain{Seed: 2, Tall: .05}).At(at) {
			differ++
		}
	}
	if differ < 50 {
		test.Fatalf("only %d of 100 places differ", differ)
	}
}

// TestASeedDoesNotChangeTheShape
//
//	tests: Photograph
//	behaviour: every seed has the photograph's shape, within its limits
//	anti-test of: TestASeedChangesGrainWearAndFill
//	ft:id=manufacture.briar.a_seed_does_not_change_the_shape
//	ft:role=property
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASeedDoesNotChangeTheShape(test *testing.T) {
	want := Bounds(Photograph(1))
	for seed := range uint64(50) {
		spec := Photograph(seed)
		if Bounds(spec) != want || spec.Check() != nil ||
			spec.Fill < leastFill || spec.Fill > mostFill {
			test.Fatalf("seed %d: %+v", seed, spec)
		}
	}
}

// TestTheCornersOfTheLimitsCanBeMade
//
//	tests: Make, Spec.Check
//	behaviour: the smallest and the largest pipe allowed both make meshes
//	ft:id=manufacture.briar.the_corners_of_the_limits_can_be_made
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestTheCornersOfTheLimitsCanBeMade(test *testing.T) {
	for _, end := range []func(limit) float64{
		func(one limit) float64 { return one.least },
		func(one limit) float64 { return one.most },
	} {
		spec := Spec{}
		for name, field := range spec.fields() {
			*field = end(limits[name])
		}
		if _, err := Make(spec, 1); err != nil {
			test.Errorf("%+v: %v", spec, err)
		}
	}
}

// TestASpecNobodyCouldMakeIsRefused
//
//	tests: Spec.Check, Make
//	behaviour: a value past its limit or no number is refused unmade
//	ft:id=manufacture.briar.a_spec_nobody_could_make_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestASpecNobodyCouldMakeIsRefused(test *testing.T) {
	long, unsaid := Photograph(1), Photograph(1)
	long.Length, unsaid.Bend = 2, math.NaN()
	for _, spec := range []Spec{long, unsaid, {}} {
		if _, err := Make(spec, 1); !errors.Is(err, ErrSpec) {
			test.Errorf("%+v gave %v", spec, err)
		}
	}
}

// TestThePhotographsSpecPasses
//
//	tests: Spec.Check
//	behaviour: the photograph's pipe is not refused
//	anti-test of: TestASpecNobodyCouldMakeIsRefused
//	ft:id=manufacture.briar.the_photographs_spec_passes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestThePhotographsSpecPasses(test *testing.T) {
	if err := Photograph(1).Check(); err != nil {
		test.Fatal(err)
	}
}
