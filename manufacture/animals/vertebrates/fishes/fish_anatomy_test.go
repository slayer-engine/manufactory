// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package fishes

import (
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/branching"
	"github.com/slayer-engine/scrith/maths/noise"
	"maps"
	"math"
	"testing"
	"time"
)

type testSeed uint64

func sow(n uint64) testSeed { return testSeed(n) }
func (s testSeed) Draw(a, b, c int) float64 {
	z := uint64(s) + noise.Golden*uint64(a+1) + 0xbf58476d1ce4e5b9*uint64(b+1) + 0x94d049bb133111eb*uint64(c+1)
	return noise.Stirred(z)
}
func (s testSeed) Swing(a, b, c int) float64      { return 2*s.Draw(a, b, c) - 1 }
func (s testSeed) Sprout(a, b int) branching.Seed { return sow(uint64(s.Draw(a, b, 3) * (1 << 53))) }
func (s testSeed) OnPiece(piece int) branching.Seed {
	if piece == 0 {
		return s
	}
	return sow(uint64(s.Draw(piece, 0, 4) * (1 << 53)))
}

var fishRead, fishError = func() (fishFile, error) {
	book, err := ReadFishProfiles("fish.yaml", fishRaw)
	if err != nil {
		return fishFile{}, err
	}
	return book.file, nil
}()

func planFish(name string, from branching.Seed) fishPlan {
	return fishPlan{name: name, species: fishRead.Species[name], from: from}
}

// fishNames are the species the file gives.
func fishNames(t *testing.T) []string {
	t.Helper()
	if fishError != nil {
		t.Fatal(fishError)
	}
	var names []string
	for name := range fishRead.Species {
		names = append(names, name)
	}
	return names
}

// fishWith is the file with one figure of one species changed.
func fishWith(name, key string, figure fishFigure) fishFile {
	file := fishFile{Read: fishRead.Read,
		Species: maps.Clone(fishRead.Species)}
	species := file.Species[name]
	species.Figures = maps.Clone(species.Figures)
	species.Figures[key] = figure
	file.Species[name] = species
	return file
}

// TestFishColumnIsTheSpecies holds each skeleton to its species' counts:
// precaudal and caudal vertebrae, caudal rays, the fins' rays and the
// finlets.
//
//	tests: buildFish, fishPlan.whole
//	behaviour: each fish has as many vertebrae, fin rays and finlets as its plan gives
//	ft:id=manufacture.fish_anatomy.fish_column_is_the_species
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishColumnIsTheSpecies(t *testing.T) {
	for _, name := range fishNames(t) {
		plan := planFish(name, sow(3))
		body, err := buildFish(plan)
		if err != nil {
			t.Fatal(err)
		}
		bones := body.bones
		precaudal := plan.whole("precaudal")
		counts := map[string]int{"P": precaudal,
			"Ca":                 plan.whole("vertebrae") - precaudal,
			"caudal-ray-":        plan.whole("caudal-rays"),
			"anal-ray-":          plan.whole("anal-rays"),
			"dorsal-finlet-":     plan.whole("dorsal-finlets"),
			"pectoral-left-ray-": plan.whole("pectoral-rays")}
		for prefix, want := range counts {
			if got := bones.Count(prefix); got != want {
				t.Fatalf("%s has %d bones named %s, not %d", name, got,
					prefix, want)
			}
		}
	}
}

// TestFishSeedsMakeDifferentFish holds the same seed to the same fish and
// two seeds to two sizes.
//
//	tests: fishPlan.length
//	behaviour: one seed gives one fish length, and another differs where the species has a range
//	ft:id=manufacture.fish_anatomy.fish_seeds_make_different_fish
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishSeedsMakeDifferentFish(t *testing.T) {
	for _, name := range fishNames(t) {
		one, again := planFish(name, sow(1)), planFish(name, sow(1))
		other := planFish(name, sow(2))
		if one.length() != again.length() {
			t.Fatalf("%s: one seed made two lengths", name)
		}
		row := fishRead.Species[name].Figures["length"]
		if row.Most > row.Least && one.length() == other.length() {
			t.Fatalf("%s: two seeds made one length", name)
		}
	}
}

// fishSwing is how far the column's vertebra nearest share s stands to
// the side in the stroke, of the fish's length.
func fishSwing(t *testing.T, name string, s float64) float64 {
	t.Helper()
	plan := planFish(name, sow(5))
	body, err := buildFish(plan)
	if err != nil {
		t.Fatal(err)
	}
	amplitude := body.plan.figure("amplitude")
	frames := body.bones.Frames(body.stroke(amplitude))
	at, _ := body.bones.Find(body.nearest(s))
	moved := frames[at].Apply(body.bones.Bone(at).Head())
	return math.Abs(moved.Z) / body.outline.length
}

// TestFishTunaBendsOnlyItsTail holds the tuna's middle to swing less
// than the sardine's, and its tail to swing.
//
//	tests: buildFish, fishBody.stroke
//	behaviour: a tuna's middle swings less than a sardine's, and its tail still swings
//	ft:id=manufacture.fish_anatomy.fish_tuna_bends_only_its_tail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishTunaBendsOnlyItsTail(t *testing.T) {
	const middle, tail = .5, .85
	tuna := fishSwing(t, "pacific-bluefin-tuna", middle)
	sardine := fishSwing(t, "pacific-sardine", middle)
	if !(tuna < sardine) {
		t.Fatalf("the tuna's middle swings %v, the sardine's %v", tuna,
			sardine)
	}
	if fishSwing(t, "pacific-bluefin-tuna", tail) == 0 {
		t.Fatal("the tuna's tail does not swing")
	}
}

// TestFishSchoolPacksByBodyLength holds the school's nearest fish to lie
// within a few body lengths of one another, not on top of one another.
//
//	tests: fishPlan.schoolPlaces
//	behaviour: in a school of 200 each sardine's nearest neighbour is 0.2 to 2 body lengths away
//	ft:id=manufacture.fish_anatomy.fish_school_packs_by_body_length
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishSchoolPacksByBodyLength(t *testing.T) {
	plan := planFish("pacific-sardine", sow(4))
	places := plan.schoolPlaces(200, 0)
	row := plan.species.Figures["length"]
	length := (row.Least + row.Most) / 2
	for i, place := range places {
		nearest := math.Inf(1)
		for j, other := range places {
			if i != j {
				nearest = math.Min(nearest,
					place.Origin.Sub(other.Origin).Len())
			}
		}
		if nearest < .2*length || nearest > 2*length {
			t.Fatalf("fish %d's nearest is %v away, %v lengths", i,
				nearest, nearest/length)
		}
	}
}

// TestFishRefusesAFigureWithNoBasis is an anti-test: a figure with no
// basis, a read one with no source, a name nobody reads, and a column
// with no caudal vertebrae are each refused.
//
//	tests: fishFile.checked
//	behaviour: a fish figure with no basis or source, an unknown name or an impossible range is refused
//	ft:id=manufacture.fish_anatomy.fish_refuses_a_figure_with_no_basis
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishRefusesAFigureWithNoBasis(t *testing.T) {
	name := fishNames(t)[0]
	cases := map[string]fishFile{
		"no basis": fishWith(name, "depth", fishFigure{Least: .2,
			Most: .3}),
		"read with no source": fishWith(name, "depth", fishFigure{
			Least: .2, Most: .3, Basis: fishFromRead}),
		"a name nobody reads": fishWith(name, "girth", fishFigure{
			Least: .2, Most: .3, Basis: fishFromPicked}),
		"no caudal vertebrae": fishWith(name, "precaudal", fishFigure{
			Least: 60, Most: 60, Basis: fishFromPicked}),
		"backward range": fishWith(name, "depth", fishFigure{Least: .3,
			Most: .2, Basis: fishFromPicked}),
	}
	for why, file := range cases {
		if err := file.checked(); err == nil {
			t.Fatalf("a file with %s was taken", why)
		}
	}
}

// TestFishSkinFollowsTheBones holds the skin at rest to be where the
// loft put it, and in the stroke to move with the tail.
//
//	tests: buildFish, fishBody.skin, fishBody.stroke
//	behaviour: a sardine's skin is at rest in the rest pose, and its tail end moves in a stroke
//	ft:id=manufacture.fish_anatomy.fish_skin_follows_the_bones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestFishSkinFollowsTheBones(t *testing.T) {
	plan := planFish("pacific-sardine", sow(6))
	body, err := buildFish(plan)
	if err != nil {
		t.Fatal(err)
	}
	rest := body.skin(body.bones.Frames(skeleton.Pose{}), fishSchoolRings,
		fishSchoolAround)
	for i, p := range rest.points {
		if !p.Near(rest.rest[i], 1e-9) {
			t.Fatalf("point %d moved at rest: %v from %v", i, p, rest.rest[i])
		}
	}
	frames := body.bones.Frames(body.stroke(.1))
	posed := body.skin(frames, fishSchoolRings,
		fishSchoolAround)
	last := len(posed.points) - 1
	if posed.points[last].Near(posed.rest[last], 1e-6) {
		t.Fatal("the tail's last point did not move in the stroke")
	}
}

// TestFishSchoolMotionPreservesSpacingWhileIndividualsWeave
//
//	tests: fishPlan.schoolPlaces, fishPlan.figure
//	behaviour: schooling fish turn and shift against each other but never close within 0.36 of a cell
//	ft:id=manufacture.fish_anatomy.fish_school_motion_preserves_spacing_while_individuals_weave
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestFishSchoolMotionPreservesSpacingWhileIndividualsWeave(t *testing.T) {
	for _, species := range []string{"pacific-sardine", "mediterranean-chromis"} {
		t.Run(species, func(t *testing.T) {
			plan := planFish(species, sow(410))
			rest := plan.schoolPlaces(60, 0)
			leastDistance, greatestRelativeTravel := math.Inf(1), 0.
			length := plan.species.Figures["length"]
			cell := plan.figure("school-spacing") * (length.Least + length.Most) / 2
			for sample := 1; sample <= 48; sample++ {
				places := plan.schoolPlaces(len(rest), time.Duration(sample)*125*time.Millisecond)
				for i, place := range places {
					if place.Scale != rest[i].Scale || place.Orientation == rest[i].Orientation {
						t.Fatalf("member %d did not turn without changing size", i)
					}
					for j := range i {
						separation := place.Origin.Sub(places[j].Origin)
						baseline := rest[i].Origin.Sub(rest[j].Origin)
						leastDistance = min(leastDistance, separation.Len()/cell)
						greatestRelativeTravel = max(greatestRelativeTravel, separation.Sub(baseline).Len()/cell)
					}
				}
			}
			t.Logf("minimum centre spacing %.2f cell; peak relative travel %.2f cells", leastDistance, greatestRelativeTravel)
			if leastDistance < .36 || greatestRelativeTravel < .30 {
				t.Fatal("formation collapses or moves like a rigid group")
			}
		})
	}
}
