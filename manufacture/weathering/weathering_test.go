// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package weathering_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/weathering"
	"github.com/slayer-engine/scrith/maths"
)

// The made-up metal below. Picked 2026-12-22.
var iron = maths.RGB(.3, .3, .3)

// walked is how many places the walk below visits.
const walked = 4000

// places walks over the side of a hull five metres in radius.
func places(each func(at maths.Vec)) {
	for i := range walked {
		angle, z := float64(i)*.61803, float64(i%200)*.17-17
		each(maths.V(5*math.Cos(angle), 5*math.Sin(angle), z))
	}
}

// share is how many of the walk's places a metal paints as wanted.
func share(metal weathering.Metal, wanted func(maths.Light) bool) int {
	count := 0
	places(func(at maths.Vec) {
		if wanted(metal.At(at)) {
			count++
		}
	})
	return count
}

func rusty(c maths.Light) bool { return c.R > 1.8*c.G }
func green(c maths.Light) bool { return c.G > 1.3*c.R }

// TestNewMetalIsItsOwnColour
//
//	tests: Metal.At
//	behaviour: metal with no wear and no plates is its base colour everywhere
//	ft:id=manufacture.weathering.new_metal_is_its_own_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestNewMetalIsItsOwnColour(test *testing.T) {
	if own := share(weathering.Metal{Base: iron, Seed: 4}, func(c maths.Light) bool { return c == iron }); own != walked {
		test.Fatalf("%d of %d places are the base colour", own, walked)
	}
}

// TestWornMetalIsNotItsOwnColour
//
//	tests: Metal.At
//	behaviour: the same metal fully worn is its base colour almost nowhere
//	anti-test of: TestNewMetalIsItsOwnColour
//	ft:id=manufacture.weathering.worn_metal_is_not_its_own_colour
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestWornMetalIsNotItsOwnColour(test *testing.T) {
	if own := share(weathering.Metal{Base: iron, Seed: 4, Wear: 1}, func(c maths.Light) bool { return c == iron }); own > walked/100 {
		test.Fatalf("%d of %d places are still the base colour", own, walked)
	}
}

// TestIronRusts
//
//	tests: Metal.At
//	behaviour: worn iron is plainly red on at least a hundredth of a hull
//	ft:id=manufacture.weathering.iron_rusts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestIronRusts(test *testing.T) {
	if red := share(weathering.Metal{Base: iron, Seed: 4, Wear: 1}, rusty); red < walked/100 {
		test.Fatalf("%d of %d places are rust", red, walked)
	}
}

// TestBronzeGoesGreenAndNeverRusts
//
//	tests: Metal.At
//	behaviour: worn bronze is plainly green in places and red in none
//	anti-test of: TestIronRusts
//	ft:id=manufacture.weathering.bronze_goes_green_and_never_rusts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestBronzeGoesGreenAndNeverRusts(test *testing.T) {
	bronze := weathering.Metal{Base: iron, Seed: 4, Wear: 1, Copper: true}
	if red, verdigris := share(bronze, rusty), share(bronze, green); red != 0 || verdigris < walked/100 {
		test.Fatalf("of %d places %d are rust and %d verdigris", walked, red, verdigris)
	}
}

// TestPaintIsAReflectance
//
//	tests: Metal.At
//	behaviour: no channel of a worn, plated, ringed hull is under nought or over one
//	ft:id=manufacture.weathering.paint_is_a_reflectance
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestPaintIsAReflectance(test *testing.T) {
	metal := weathering.Metal{Base: maths.RGB(.6, .6, .6), Seed: 9, Wear: 1, Plates: true, Rings: 1}
	if out := share(metal, unreal); out != 0 {
		test.Fatalf("%d of %d places give back what no paint can", out, walked)
	}
}

func unreal(c maths.Light) bool { return min(c.R, c.G, c.B) < 0 || max(c.R, c.G, c.B) > 1 }

// TestAnUnrealBaseIsSeen
//
//	tests: Metal.At
//	behaviour: a base colour of three, unworn, is counted as over one everywhere
//	anti-test of: TestPaintIsAReflectance
//	ft:id=manufacture.weathering.an_unreal_base_is_seen
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAnUnrealBaseIsSeen(test *testing.T) {
	if out := share(weathering.Metal{Base: maths.RGB(3, 3, 3)}, unreal); out != walked {
		test.Fatalf("%d of %d places were seen to be over one", out, walked)
	}
}

// drift is the most two paints differ over the walk, the second asked in a
// space of its own.
func drift(whole, part weathering.Metal, space maths.Subspace) float64 {
	most := 0.0
	places(func(at maths.Vec) {
		a, b := whole.At(at), part.At(space.In(at))
		most = max(most, math.Abs(a.R-b.R)+math.Abs(a.G-b.G)+math.Abs(a.B-b.B))
	})
	return most
}

// aside is a part's own space, moved and turned.
func aside() maths.Subspace {
	return maths.NewSubspace(maths.V(1, 2, 3), maths.Rotation(maths.XAxis, .7), 1)
}

// TestPaintCarriesAcrossParts
//
//	tests: Metal.At
//	behaviour: a part that says its space is painted as the whole ship is at that place
//	ft:id=manufacture.weathering.paint_carries_across_parts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestPaintCarriesAcrossParts(test *testing.T) {
	whole := weathering.Metal{Base: iron, Seed: 4, Wear: 1, Rings: 1}
	part := whole
	part.Space = aside()
	if off := drift(whole, part, aside()); off > 1e-6 {
		test.Fatalf("the part's paint is up to %.6f off the ship's", off)
	}
}

// TestAPartWithNoSpaceIsPaintedElsewhere
//
//	tests: Metal.At
//	behaviour: a moved part that does not say its space does not match the ship
//	anti-test of: TestPaintCarriesAcrossParts
//	ft:id=manufacture.weathering.a_part_with_no_space_is_painted_elsewhere
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPartWithNoSpaceIsPaintedElsewhere(test *testing.T) {
	whole := weathering.Metal{Base: iron, Seed: 4, Wear: 1, Rings: 1}
	if off := drift(whole, whole, aside()); off < .05 {
		test.Fatalf("a misplaced part differs by only %.6f", off)
	}
}

// rough is how much neighbouring places differ, summed over the walk.
func rough(metal weathering.Metal, footprint float64) float64 {
	sum := 0.0
	places(func(at maths.Vec) {
		next := at.Add(maths.V(0, 0, .03))
		sum += math.Abs(metal.Within(at, footprint).G - metal.Within(next, footprint).G)
	})
	return sum
}

// TestSmallMarksFadeFarOff
//
//	tests: Metal.Within
//	behaviour: under a pixel half a metre wide, neighbours differ by under .7 of what they do near
//	ft:id=manufacture.weathering.small_marks_fade_far_off
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestSmallMarksFadeFarOff(test *testing.T) {
	metal := weathering.Metal{Base: iron, Seed: 4, Wear: 1, Plates: true, Rings: 1}
	if near, far := rough(metal, 0), rough(metal, .5); far > .7*near {
		test.Fatalf("roughness is %.2f near and %.2f far", near, far)
	}
}

// TestSmallMarksStayUnderASmallPixel
//
//	tests: Metal.Within
//	behaviour: under a pixel a millimetre wide nothing has faded
//	anti-test of: TestSmallMarksFadeFarOff
//	ft:id=manufacture.weathering.small_marks_stay_under_a_small_pixel
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestSmallMarksStayUnderASmallPixel(test *testing.T) {
	metal := weathering.Metal{Base: iron, Seed: 4, Wear: 1, Plates: true, Rings: 1}
	if near, close := rough(metal, 0), rough(metal, .001); math.Abs(near-close) > 1e-9*near {
		test.Fatalf("roughness is %.4f with no pixel and %.4f under a tiny one", near, close)
	}
}

// TestAPlatesEdgesAreWithinIt
//
//	tests: Plate
//	behaviour: no place is farther from its plate's edges than half the plate
//	ft:id=manufacture.weathering.a_plates_edges_are_within_it
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAPlatesEdgesAreWithinIt(test *testing.T) {
	places(func(at maths.Vec) {
		_, _, along, around := weathering.Plate(at)
		if along < 0 || along > weathering.Strake/2 || around < 0 || around > weathering.Course {
			test.Fatalf("at %v the edges are %.2f and %.2f away", at, along, around)
		}
	})
}

// TestAcrossASeamIsAnotherPlate
//
//	tests: Plate
//	behaviour: places either side of a strake's end are in different rows, both near an edge
//	anti-test of: TestAPlatesEdgesAreWithinIt
//	ft:id=manufacture.weathering.across_a_seam_is_another_plate
//	ft:role=property
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAcrossASeamIsAnotherPlate(test *testing.T) {
	const step = .01
	before, _, near, _ := weathering.Plate(maths.V(5, 0, weathering.Strake-step))
	after, _, far, _ := weathering.Plate(maths.V(5, 0, weathering.Strake+step))
	if after != before+1 || near > 2*step || far > 2*step {
		test.Fatalf("rows %d and %d, %.3f and %.3f from their edges", before, after, near, far)
	}
}

// TestAShellIsBetweenItsColours
//
//	tests: Shell.At
//	behaviour: every place on a shell is between its clean and dirty colours, and both show
//	ft:id=manufacture.weathering.a_shell_is_between_its_colours
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAShellIsBetweenItsColours(test *testing.T) {
	least, most := math.Inf(1), 0.0
	places(func(at maths.Vec) {
		c := weathering.Shell{Clean: maths.RGB(.8, .8, .8), Dirty: maths.RGB(.2, .2, .2), Seed: 3}.At(at)
		least, most = min(least, c.R), max(most, c.R)
	})
	if least < .2-1e-9 || most > .8+1e-9 || least > .35 || most < .65 {
		test.Fatalf("the shell runs from %.2f to %.2f", least, most)
	}
}

// TestAShellAsCleanAsItIsDirtyIsPlain
//
//	tests: Shell.At
//	behaviour: a shell whose two colours are one is that colour everywhere
//	anti-test of: TestAShellIsBetweenItsColours
//	ft:id=manufacture.weathering.a_shell_as_clean_as_it_is_dirty_is_plain
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestAShellAsCleanAsItIsDirtyIsPlain(test *testing.T) {
	places(func(at maths.Vec) {
		if c := (weathering.Shell{Clean: iron, Dirty: iron, Seed: 3}).At(at); math.Abs(c.R-iron.R) > 1e-12 {
			test.Fatalf("at %v a plain shell is %v", at, c)
		}
	})
}
