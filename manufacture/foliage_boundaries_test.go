// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/elements/fire/plume"
	"github.com/slayer-engine/scrith/maths"
)

// TestLegacyBladesKeepTheirRanksAndUnrelatedParts
//
//	tests: foliageSpray.skin, foliageSpray.twig, individualFoliage
//	behaviour: 16 blades make 64 faces, two-ranked ones alternate sides, and non-tube parts are left be
//	ft:id=manufacture.foliage_boundaries.legacy_blades_keep_their_ranks_and_unrelated_parts
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestLegacyBladesKeepTheirRanksAndUnrelatedParts(t *testing.T) {
	axis, err := newTube(measure.Metres(1), measure.Metres(.1), measure.Metres(.02))
	if err != nil {
		t.Fatal(err)
	}
	for _, style := range []int{1, 2} {
		spray := foliageSpray{envelope: axis, count: 16, seed: Sow(5), style: style}
		if skin := spray.skin(cut{around: 3}); len(skin) != 64 {
			t.Fatalf("style %d has %d blade faces", style, len(skin))
		}
		_, first, _ := spray.twig(0)
		_, second, _ := spray.twig(1)
		if style == 1 && (first != 0 || second != math.Pi) {
			t.Fatal("two-ranked legacy blades lost alternate sides")
		}
		if style == 2 && first == second {
			t.Fatal("seeded scale blades lost their spiral")
		}
	}
	untouched := part{of: leaf, shape: crownShape{maths.Box{Min: maths.V(-1, 0, -1), Max: maths.V(1, 2, 1)}}}
	result := individualFoliage(good{parts: []part{untouched}}, Sow(5), 0)
	if !reflect.DeepEqual(result.parts, []part{untouched}) {
		t.Fatal("a non-tube foliage descriptor was replaced")
	}
}

// TestRecursiveFoliagePropagatesPrototypeAndBarkRefusals
//
//	tests: newTube, conifer.madeAt
//	behaviour: a bad shoot style, a shoot with no faces and a two-sided trunk each report their cause
//	ft:id=manufacture.foliage_boundaries.recursive_foliage_propagates_prototype_and_bark_refusals
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestRecursiveFoliagePropagatesPrototypeAndBarkRefusals(t *testing.T) {
	axis, err := newTube(measure.Metres(.05), measure.Metres(.01), measure.Metres(.001))
	if err != nil {
		t.Fatal(err)
	}
	terminal := part{of: leaf, shape: axis, terminal: true, fine: cut{around: 3}}
	for _, test := range []struct {
		style int
		want  string
	}{
		{4, "unsupported shoot prototype key"},
		{1, "no faces"},
	} {
		_, err := recursiveFoliage(good{parts: []part{terminal}}, Sow(5), test.style, "quick")
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Fatalf("style %d lost %q: %v", test.style, test.want, err)
		}
	}
	row := norwayRow()
	row.FoliageStyle = 1
	row.Grows.Trunk.Sides = 2
	if _, err := row.madeAt(Sow(5), "quick"); !errors.Is(err, errCut) {
		t.Fatalf("recursive tree lost scaffold cause: %v", err)
	}
}

// TestUncheckedFireSmokeKeepsItsPlumeRefusal
//
//	tests: burner.Place
//	behaviour: placing a burner with empty smoke returns the very error the plume gives
//	ft:id=manufacture.foliage_boundaries.unchecked_fire_smoke_keeps_its_plume_refusal
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestUncheckedFireSmokeKeepsItsPlumeRefusal(t *testing.T) {
	spec := burnerFixture()
	spec.Smoke = &plume.Fire{}
	_, cause := plume.New(*spec.Smoke)
	if cause == nil {
		t.Fatal("empty plume accepted")
	}
	if _, _, err := (burner{spec: spec}).Place(maths.Subspace{}, 1, 0); !errors.Is(err, cause) {
		t.Fatalf("smoke cause: %v", err)
	}
}

// TestRingAssemblyRefusesAnUncheckedNonfinitePose
//
//	tests: around, canRow
//	behaviour: a ring of NaN radius is refused as an invalid placement
//	ft:id=manufacture.foliage_boundaries.ring_assembly_refuses_an_unchecked_nonfinite_pose
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestRingAssemblyRefusesAnUncheckedNonfinitePose(t *testing.T) {
	nonfinite := measure.Metres(math.NaN())
	if _, err := around(ring{Count: 1, Radius: nonfinite.InMetres()}, canRow(), Sow(5)); err == nil || !strings.Contains(err.Error(), "invalid placement") {
		t.Fatalf("nonfinite ring placement: %v", err)
	}
}
