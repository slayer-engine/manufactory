// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package hair

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// thin is how wide the hairs of a pelt are, in metres.
const thin = .0004

// pelt is a groom of twenty thousand hairs of a length, each of two bends.
func pelt(t *testing.T, length float64) (*Groom, Surface) {
	t.Helper()
	skin := patch()
	made, err := New(skin, []Layer{{Seed: 1, Density: 2e6, Segments: 2, Sides: 3,
		Material: &thing.Material{Name: "fur"},
		Profile: func(Site) Strand {
			return Strand{Coverage: 1, Flow: maths.XAxis, Length: length,
				Radius: thin / 2, RootLift: .3, TipLift: .1}
		}}})
	if err != nil {
		t.Fatal(err)
	}
	return made, skin
}

// thinned is a pelt thinned for a width.
func thinned(t *testing.T, groom *Groom, least float64) *Groom {
	t.Helper()
	made, err := groom.Thinned(least)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// widths is how wide each hair of a pelt is, by where it is rooted, as a share
// of what it is when nothing is asked.
func widths(t *testing.T, groom *Groom, skin Surface, least float64) map[maths.Vec]float64 {
	t.Helper()
	made, err := groom.AtLeast(skin.Points, least)
	if err != nil {
		t.Fatal(err)
	}
	const corners = 5 // a root, a ring of three and a tip
	points, found := made[0].Shape.(*mesh.Mesh).Points(), map[maths.Vec]float64{}
	middle := thin / 2 * ShaftTaper{}.scale(.5)
	for from := 0; from < len(points); from += corners {
		ring := points[from+1 : from+corners-1]
		centre := ring[0].Add(ring[1]).Add(ring[2]).Scale(1. / 3)
		found[points[from]] = ring[0].Sub(centre).Len() / middle
	}
	return found
}

// total is all the widths together.
func total(found map[maths.Vec]float64) float64 {
	sum := 0.
	for _, wide := range found {
		sum += wide
	}
	return sum
}

// TestWiderHairsAreFewerAndCoverAsMuch
//
//	tests: Groom.AtLeast, Groom.Thinned
//	behaviour: asked for hairs a little and four times as wide, most are just that and none is wider, there are as many fewer, and together they are as wide as before
//	ft:id=bioforms.hair.wider_hairs_cover_as_much
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestWiderHairsAreFewerAndCoverAsMuch(t *testing.T) {
	groom, skin := pelt(t, .04)
	before := widths(t, groom, skin, 0)
	for _, times := range []float64{1.05, 1.5, 4} {
		found := widths(t, thinned(t, groom, times*thin), skin, times*thin)
		full := 0
		for _, wide := range found {
			if wide > times*1.001 {
				t.Fatalf("%g times: a hair is %.3f times as wide", times, wide)
			}
			if wide > times*.999 {
				full++
			}
		}
		if share := float64(full) / float64(len(found)); share < .65 {
			t.Errorf("%g times: only %.2f of the hairs are full wide", times, share)
		}
		if now := total(found) / total(before); math.Abs(now-1) > .04 {
			t.Errorf("%g times: they cover %.3f of what they did", times, now)
		}
	}
}

// TestNoHairAppearsAtOnce
//
//	tests: Groom.AtLeast, Groom.Thinned
//	behaviour: as the least width grows by fiftieths a pelt has the same hairs, none changes by more than a fifth of the full width in one step, one that has gone does not come back, and those a thinning left out had gone
//	ft:id=bioforms.hair.no_hair_appears_at_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoHairAppearsAtOnce(t *testing.T) {
	groom, skin := pelt(t, .04)
	before := widths(t, groom, skin, 0)
	for times := 1.; times < 3; times *= 1.02 {
		now := widths(t, groom, skin, times*thin)
		if len(now) != len(before) {
			t.Fatalf("at %.2f times there are %d hairs of %d", times, len(now),
				len(before))
		}
		for root, was := range before {
			if change := math.Abs(now[root]-was) / times; change > .2 {
				t.Fatalf("at %.2f times a hair changed by %.2f of its width",
					times, change)
			}
			if was < 1.5*gone*times && now[root] > 1.5*gone*times {
				t.Fatalf("at %.2f times a hair came back", times)
			}
		}
		before = now
	}
	left := widths(t, thinned(t, groom, 3*thin), skin, 3*thin)
	for root, wide := range widths(t, groom, skin, 3*thin) {
		if _, there := left[root]; !there && wide > 3*gone*1.001 {
			t.Fatalf("a hair %.3f times as wide was left out", wide)
		}
	}
	if len(left) > len(before)/2 {
		t.Errorf("%d hairs of %d are left at three times the width",
			len(left), len(before))
	}
}

// TestHairWideEnoughIsLeftAlone is the anti-test: where nothing is asked, or
// less than the hair has, it is the very same hair.
//
//	tests: Groom.At, Groom.AtLeast
//	behaviour: with no least width, and with one under the hair's own, every corner is where At has it; a short hair is made no wider than a third of its length
//	anti-test of: TestWiderHairsAreFewerAndCoverAsMuch
//	ft:id=bioforms.hair.wide_enough_is_left_alone
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestHairWideEnoughIsLeftAlone(t *testing.T) {
	groom, skin := pelt(t, .04)
	plain, err := groom.At(skin.Points)
	if err != nil {
		t.Fatal(err)
	}
	for _, least := range []float64{0, thin / 2, thin} {
		made, err := groom.AtLeast(skin.Points, least)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(made[0].Shape.(*mesh.Mesh).Points(),
			plain[0].Shape.(*mesh.Mesh).Points()) {
			t.Errorf("asked for %g m, the hairs are others", least)
		}
	}
	short, skin := pelt(t, 6*thin)
	for _, wide := range widths(t, short, skin, 10*thin) {
		if wide > 2.001 {
			t.Fatalf("a hair six times as long as wide is %.2f times as wide", wide)
		}
	}
}

// TestNoHairIsLessThanNothingWide
//
//	tests: Groom.AtLeast, Groom.Thinned
//	behaviour: a least width under nought, endless or no number is refused
//	anti-test of: TestWiderHairsAreFewerAndCoverAsMuch
//	ft:id=bioforms.hair.least_refusals
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-24
func TestNoHairIsLessThanNothingWide(t *testing.T) {
	groom, skin := pelt(t, .04)
	for _, least := range []float64{-1, math.NaN(), math.Inf(1)} {
		if made, err := groom.AtLeast(skin.Points, least); err == nil || made != nil {
			t.Errorf("hairs were made %g m wide", least)
		}
		if made, err := groom.Thinned(least); err == nil || made != nil {
			t.Errorf("a pelt was thinned for hairs %g m wide", least)
		}
	}
}
