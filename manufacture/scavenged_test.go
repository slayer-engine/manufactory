// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/slayer-engine/manufactory/manufacture/cities"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// overlapTolerance is how far two parts' boxes may sink into each other,
// in metres, before they are said to overlap.
const overlapTolerance = 1e-6

// theAsk is a set's cluster, mostly tanks: six parts in ten tanks, two
// boats and two motorhomes.
var theAsk = ClusterAsk{Parts: map[string]float64{"sls-core-tank": 6,
	"alfa": 2, "winnebago": 2}}

// TestTheScavengedClusterIsOneGoodOfSeveralKindsAndBands
//
//	tests: scavengedRow.madeAt, good.slots, good.Bounds
//	behaviour: a cluster has 5 or more materials, one for its bands, and spans 20 m or more
//	ft:id=manufacture.scavenged.the_scavenged_cluster_is_one_good_of_several_kinds_and_bands
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheScavengedClusterIsOneGoodOfSeveralKindsAndBands(t *testing.T) {
	made, err := (scavengedRow{ask: theAsk}).madeAt(sow(1), "hull")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(made.slots()); got < 5 {
		t.Errorf("%d materials, want those of three kinds and the bands",
			got)
	}
	banded := false
	for _, look := range made.dressed {
		banded = banded || look.Name == "cities lashing"
	}
	if !banded {
		t.Error("no material of the cluster is the bands'")
	}
	if size := made.Bounds().Max.Sub(made.Bounds().Min); size.Len() < 20 {
		t.Errorf("the cluster spans only %v", size)
	}
}

// TestTheClustersPartsAreTheSetsAndDoNotOverlap
//
//	tests: laidOut, drawPart
//	behaviour: a cluster has the planned count of parts, all of kinds the set names, none overlapping
//	ft:id=manufacture.scavenged.the_clusters_parts_are_the_sets_and_do_not_overlap
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheClustersPartsAreTheSetsAndDoNotOverlap(t *testing.T) {
	laid, err := laidOut(sow(1), "hull", theAsk)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.parts) != laid.plan.Count {
		t.Fatalf("%d parts, want %d", len(laid.parts), laid.plan.Count)
	}
	for _, part := range laid.parts {
		if _, named := theAsk.Parts[part.kind]; !named {
			t.Errorf("a part is a %s, which the set does not name", part.kind)
		}
	}
	for first, one := range laid.cluster.Joins {
		for _, other := range laid.cluster.Joins[first+1:] {
			if cities.Overlap(laid.parts[one.Piece].piece.At(one.Offset),
				laid.parts[other.Piece].piece.At(other.Offset),
				overlapTolerance) {
				t.Fatalf("parts %d and %d overlap", one.Piece, other.Piece)
			}
		}
	}
}

// TestTheSetsCountAndSpacingAreTheClustersNotTheDatas
//
//	tests: laidOut
//	behaviour: asking for 5 yurts with bands 2 apart gives just that
//	ft:id=manufacture.scavenged.the_sets_count_and_spacing_are_the_clusters_not_the_datas
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheSetsCountAndSpacingAreTheClustersNotTheDatas(t *testing.T) {
	ask := ClusterAsk{Parts: map[string]float64{"yurt": 1}, Count: 5,
		BandSpacing: 2}
	laid, err := laidOut(sow(3), "hull", ask)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.parts) != 5 || laid.plan.Band.Spacing != 2 {
		t.Errorf("%d parts at a spacing of %v, want 5 at 2", len(laid.parts),
			laid.plan.Band.Spacing)
	}
	for _, part := range laid.parts {
		if part.kind != "yurt" {
			t.Errorf("a part is a %s, and only gers were named", part.kind)
		}
	}
}

// TestAHeavierWeightDrawsMoreOfThatKind
//
//	tests: laidOut
//	behaviour: weighted 9 to 1 over winnebagos, yurts make at least 28 of 40 parts
//	ft:id=manufacture.scavenged.a_heavier_weight_draws_more_of_that_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAHeavierWeightDrawsMoreOfThatKind(t *testing.T) {
	laid, err := laidOut(sow(9), "hull", ClusterAsk{Count: 40,
		Parts: map[string]float64{"yurt": 9, "winnebago": 1}})
	if err != nil {
		t.Fatal(err)
	}
	gers := 0
	for _, part := range laid.parts {
		if part.kind == "yurt" {
			gers++
		}
	}
	if gers < 28 || gers > 40 {
		t.Errorf("%d of 40 are gers, want most", gers)
	}
}

// TestTheSameSeedMakesTheSameScavengedCluster
//
//	tests: scavenged
//	behaviour: one seed docks the same parts in the same places, and another makes a different cluster
//	ft:id=manufacture.scavenged.the_same_seed_makes_the_same_scavenged_cluster
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheSameSeedMakesTheSameScavengedCluster(t *testing.T) {
	first, err := laidOut(sow(4), "hull", theAsk)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := laidOut(sow(4), "hull", theAsk)
	other, _ := laidOut(sow(5), "hull", theAsk)
	if first.report() != again.report() {
		t.Error("seed 4 made two clusters")
	}
	for index := range first.cluster.Joins {
		if first.cluster.Joins[index].Offset !=
			again.cluster.Joins[index].Offset {
			t.Fatalf("part %d docked in two places", index)
		}
	}
	if first.report() == other.report() &&
		first.cluster.Centre == other.cluster.Centre {
		t.Error("two seeds made one cluster")
	}
}

// TestEachPartIsTurnedByItsSeedInThreeDimensions
//
//	tests: laidOut, sow
//	behaviour: 12 tanks have unit axes, at least 10 of them pointing different ways
//	ft:id=manufacture.scavenged.each_part_is_turned_by_its_seed_in_three_dimensions
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEachPartIsTurnedByItsSeedInThreeDimensions(t *testing.T) {
	laid, err := laidOut(sow(2), "hull", ClusterAsk{Count: 12,
		Parts: map[string]float64{"sls-core-tank": 1}})
	if err != nil {
		t.Fatal(err)
	}
	across := map[string]bool{}
	for _, part := range laid.parts {
		axis := part.piece.Axis
		if math.Abs(axis.Len()-1) > 1e-9 {
			t.Fatalf("an axis of %v is not a unit direction", axis)
		}
		across[fmtAxis(axis)] = true
	}
	if len(across) < 10 {
		t.Errorf("only %d of 12 tanks point their own way", len(across))
	}
}

// fmtAxis is an axis rounded to a tenth, as a key, so that two tanks that
// point the same way to a tenth are counted as one.
func fmtAxis(axis maths.Vec) string {
	return fmt.Sprint(math.Round(axis.X*10), math.Round(axis.Y*10),
		math.Round(axis.Z*10))
}

// TestATurnedPartsAxisTurnsWithIt
//
//	tests: partOf
//	behaviour: a tank turned a quarter about z has its axis and long side along x
//	ft:id=manufacture.scavenged.a_turned_parts_axis_turns_with_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestATurnedPartsAxisTurnsWithIt(t *testing.T) {
	turn := maths.Rotation(maths.ZAxis, math.Pi/2)
	part, err := partOf("sls-core-tank", 1, turn, "hull")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(part.piece.Axis.X) < 0.999999 {
		t.Errorf("a tank turned a quarter turn about z has the axis %v",
			part.piece.Axis)
	}
	box := part.piece.Box
	if box.Max.X-box.Min.X < 60 || box.Max.Y-box.Min.Y > 10 {
		t.Errorf("its box is %v, want it long along x", box)
	}
}

// TestEveryPartIsCappedAtHullDetail
//
//	tests: MakeWithComplexity, good.skins, surface.meshed
//	behaviour: at hull, every mesh of a tank, winnebago, yurt and alfa-hero is closed
//	ft:id=manufacture.scavenged.every_part_is_capped_at_hull_detail
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestEveryPartIsCappedAtHullDetail(t *testing.T) {
	for _, name := range []string{"sls-core-tank", "winnebago", "yurt",
		alfaHeroLabel} {
		row, err := testKind(name)
		if err != nil {
			t.Fatal(err)
		}
		made, err := MakeWithComplexity(row, sow(1), "hull")
		if err != nil {
			t.Fatal(err)
		}
		skins := made.skins()
		for _, of := range made.slots() {
			look := made.dressed[of].Name
			if group := made.groups[of]; group != nil {
				for _, member := range group.Members() {
					if shut, ok := member.Mesh.(*mesh.Mesh); !ok || !shut.Closed() {
						t.Errorf("%s: a member of %q is not a closed mesh",
							name, look)
					}
				}
				continue
			}
			shut, err := skins[of].meshed()
			if err != nil || !shut.Closed() {
				t.Errorf("%s: %q is not a closed mesh: %v", name, look, err)
			}
		}
	}
}

// TestTheCoreTankIsTheColourOfTheSLSCoreStage
//
//	tests: makeOf
//	behaviour: the loose core tank has the colour and gloss of the SLS core stage
//	ft:id=manufacture.scavenged.the_core_tank_is_the_colour_of_the_sls_core_stage
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestTheCoreTankIsTheColourOfTheSLSCoreStage(t *testing.T) {
	var core *thing.Material
	for _, look := range mustMake(t, "sls-block-1", 1).dressed {
		if look.Name == slsCoreSection {
			core = look
		}
	}
	if core == nil {
		t.Fatal("the SLS has no core stage look")
	}
	for _, look := range mustMake(t, slsCoreTankKind, 1).dressed {
		t.Logf("the tank is %v, gloss %v; the SLS core stage is %v, %v",
			look.Colour, look.Gloss, core.Colour, core.Gloss)
		if look.Colour != core.Colour || look.Gloss != core.Gloss {
			t.Errorf("the tank's look differs from the SLS core stage's")
		}
	}
}

// newDraws is a stream of draws from a seed.
func newDraws(number uint64) *rand.Rand {
	return rand.New(rand.NewPCG(number, 1))
}

// TestAClusterTakesOnlyKindsThatAreMadeAndWeighted
//
//	tests: kindNamed, Clustered
//	behaviour: unknown or nested kinds, zero weights and negative numbers are refused for a cluster
//	ft:id=manufacture.scavenged.a_cluster_takes_only_kinds_that_are_made_and_weighted
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAClusterTakesOnlyKindsThatAreMadeAndWeighted(t *testing.T) {
	row, err := kindNamed(ClusterKind)
	if err != nil {
		t.Fatal(err)
	}
	for name, ask := range map[string]ClusterAsk{
		"a kind nobody has": {Parts: map[string]float64{"no-such-kind": 1}},
		"a cluster in it":   {Parts: map[string]float64{ClusterKind: 1}},
		"no weight":         {Parts: map[string]float64{"yurt": 0}},
		"a count below":     {Count: -1},
		"a spacing below":   {BandSpacing: -1},
	} {
		if _, err := Clustered(row, ask); err == nil {
			t.Errorf("a cluster of %s was taken", name)
		}
	}
	other, _ := kindNamed("yurt")
	if _, err := Clustered(other, theAsk); err == nil {
		t.Error("a yurt was given parts")
	}
	if _, err := Clustered(row, theAsk); err != nil {
		t.Errorf("the set's own cluster was refused: %v", err)
	}
}

// TestAPartOfAPartIsRefusedAndSoIsAnUnknownKind
//
//	tests: partOf
//	behaviour: a part that is a cluster, an unknown kind or an unknown level is refused
//	ft:id=manufacture.scavenged.a_part_of_a_part_is_refused_and_so_is_an_unknown_kind
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAPartOfAPartIsRefusedAndSoIsAnUnknownKind(t *testing.T) {
	turn := maths.Identity
	if _, err := partOf(ClusterKind, 1, turn, "hull"); err == nil {
		t.Error("a cluster was made a part of a cluster")
	}
	if _, err := partOf("no-such-kind", 1, turn, "hull"); err == nil {
		t.Error("a kind nobody has was made a part")
	}
	if _, err := partOf("yurt", 1, turn, "no such level"); err == nil {
		t.Error("a part was made at a level nobody names")
	}
}

// TestAPartEnclosesTheVolumeOfItsSolids
//
//	tests: partOf
//	behaviour: four kinds as parts enclose volumes in the ranges set for them
//	ft:id=manufacture.scavenged.a_part_encloses_the_volume_of_its_solids
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAPartEnclosesTheVolumeOfItsSolids(t *testing.T) {
	for name, between := range map[string][2]float64{
		"yurt": {40, 80}, "winnebago": {60, 90}, "alfa": {1, 1e6},
		"sls-core-tank": {3000, 3600}} {
		part, err := partOf(name, 1, maths.Identity, "quick")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if part.piece.Volume < between[0] || part.piece.Volume > between[1] {
			t.Errorf("%s encloses %v m^3, want %v to %v", name,
				part.piece.Volume, between[0], between[1])
		}
	}
}

// TestAScavengedClusterNeedsASownSeed
//
//	tests: scavengedRow.made
//	behaviour: a scavenged cluster from an empty seed is refused with errGood
//	ft:id=manufacture.scavenged.a_scavenged_cluster_needs_a_sown_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestAScavengedClusterNeedsASownSeed(t *testing.T) {
	if _, err := (scavengedRow{}).made(seed{}); !errors.Is(err, errGood) {
		t.Errorf("an unsown seed made a cluster: %v", err)
	}
}

// TestWithNoPartsDrawUsesTheHistoricalCandidates
//
//	tests: drawKind, scavengedModel
//	behaviour: with no parts named, 50 draws are all historical candidates and never a cluster
//	ft:id=manufacture.scavenged.with_no_parts_draw_uses_the_historical_candidates
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestWithNoPartsDrawUsesTheHistoricalCandidates(t *testing.T) {
	rng := newDraws(1)
	candidates, err := scavengedCandidates()
	if err != nil {
		t.Fatal(err)
	}
	for range 50 {
		name, err := drawKind(ClusterAsk{}, rng)
		if err != nil {
			t.Fatal(err)
		}
		if name == ClusterKind {
			t.Fatal("a cluster drew itself")
		}
		if !slices.Contains(candidates, name) {
			t.Fatalf("drew %q outside the historical candidate list", name)
		}
		if _, err := scavengedModel(name); err != nil {
			t.Fatalf("drew %q: %v", name, err)
		}
	}
}

// TestOnlyALengthInTheSizeRangeFits
//
//	tests: fitsSize
//	behaviour: a part fits from 3 m to 120 m long, ends included
//	ft:id=manufacture.scavenged.only_a_length_in_the_size_range_fits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-19
func TestOnlyALengthInTheSizeRangeFits(t *testing.T) {
	plan := cities.ClusterPlan{SizeLeast: 3, SizeMost: 120}
	for length, want := range map[float64]bool{2: false, 3: true, 50: true,
		120: true, 121: false} {
		if got := fitsSize(plan, length); got != want {
			t.Errorf("a part %v m long fits: %v, want %v", length, got, want)
		}
	}
}

// a good's length, taken face by face, is the longest side of the box of
// the faces it would keep.
//
//	tests: madePart, trianglesOf, longest, longestSide
//	behaviour: longestSide of a yurt, winnebago and tank equals that of the box round their triangles
//	ft:id=manufacture.scavenged.a_length_is_the_longest_side_of_the_box_of_the_faces
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestALengthIsTheLongestSideOfTheBoxOfTheFaces(t *testing.T) {
	for _, name := range []string{"yurt", "winnebago", "sls-core-tank"} {
		made, err := madePart(name, 1, "quick")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		faces, err := trianglesOf(made)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		box := cities.BoxOf(faces)
		_, want := longest(box.Max.Sub(box.Min))
		if got, err := longestSide(made); err != nil || got != want {
			t.Errorf("%s is %v m long face by face, %v by its box: %v",
				name, got, want, err)
		}
	}
}

// the faces a good is said to come to, walking none, are the faces it
// gives when every one is held: a yurt of plain surfaces, and a hubble
// with meshes that repeat.
//
//	tests: madePart, trianglesOf, heldFaces
//	behaviour: a yurt and hubble hold as many faces as their triangles count, and more than none
//	ft:id=manufacture.scavenged.the_faces_a_good_comes_to_are_the_faces_it_holds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestTheFacesAGoodComesToAreTheFacesItHolds(t *testing.T) {
	for _, name := range []string{"yurt", "hubble"} {
		made, err := madePart(name, 1, "quick")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		faces, err := trianglesOf(made)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := heldFaces(made); got != len(faces) || got == 0 {
			t.Errorf("%s comes to %d faces and holds %d", name, got,
				len(faces))
		}
	}
}

// a kind too heavy for a part is not drawn for one from the catalogue,
// and is still made when a set names it: a stand of kelp, whose fronds
// repeat past what a made thing's budgets are drawn up within.
//
//	tests: MakeWithComplexity, heldFaces, fittingPart
//	behaviour: a kelp past mostFaces is refused as too heavy for a part, and a yurt is not
//	ft:id=manufacture.scavenged.a_kind_too_heavy_for_a_part_is_drawn_again
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestAKindTooHeavyForAPartIsDrawnAgain(t *testing.T) {
	const kelp = "giant-kelp-moderate"
	row := testKelp(t, false)
	made, err := MakeWithComplexity(row, sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	if heldFaces(made) <= mostFaces {
		t.Fatalf("the kelp comes to %d faces, within %d: no heavy kind "+
			"is tried", heldFaces(made), mostFaces)
	}
	plan := cities.ClusterPlan{SizeLeast: 3, SizeMost: 120}
	_, err = fittingPart(plan, kelp, 1, maths.Identity, "quick")
	if !errors.Is(err, errHeavy) {
		t.Errorf("a heavy kind drawn from the catalogue: %v", err)
	}
	if _, err := fittingPart(plan, "yurt", 1, maths.Identity,
		"quick"); errors.Is(err, errHeavy) {
		t.Error("a yurt was too heavy for a part")
	}
}

// a kind drawn from the catalogue is measured before its faces are kept:
// one in the size range is the part partOf makes of it.
//
//	tests: fittingPart, partOf
//	behaviour: a yurt drawn as a fitting part has the length and volume of one made directly
//	ft:id=manufacture.scavenged.a_part_drawn_from_the_catalogue_that_fits_is_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestAPartDrawnFromTheCatalogueThatFitsIsMade(t *testing.T) {
	plan := cities.ClusterPlan{SizeLeast: 3, SizeMost: 120}
	drawn, err := fittingPart(plan, "yurt", 1, maths.Identity, "quick")
	if err != nil {
		t.Fatal(err)
	}
	whole, err := partOf("yurt", 1, maths.Identity, "quick")
	if err != nil {
		t.Fatal(err)
	}
	if drawn.piece.Length != whole.piece.Length ||
		drawn.piece.Volume != whole.piece.Volume {
		t.Errorf("drawn %v m and %v m^3, made %v m and %v m^3",
			drawn.piece.Length, drawn.piece.Volume, whole.piece.Length,
			whole.piece.Volume)
	}
}

// and one outside the size range is said not to fit, whichever side of
// the range it is on, and a kind that cannot be made says why itself.
//
//	tests: fittingPart
//	behaviour: a yurt out of the size range gives errNoFit, and an unknown kind another error
//	ft:id=manufacture.scavenged.a_part_drawn_from_the_catalogue_that_does_not_fit_is_not_made
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-23
func TestAPartDrawnFromTheCatalogueThatDoesNotFitIsNotMade(t *testing.T) {
	for name, plan := range map[string]cities.ClusterPlan{
		"too small": {SizeLeast: 1000, SizeMost: 2000},
		"too large": {SizeLeast: 0.001, SizeMost: 0.002}} {
		_, err := fittingPart(plan, "yurt", 1, maths.Identity, "quick")
		if !errors.Is(err, errNoFit) {
			t.Errorf("a yurt %s for the range: %v", name, err)
		}
	}
	_, err := fittingPart(cities.ClusterPlan{SizeLeast: 3, SizeMost: 120},
		"no-such-kind", 1, maths.Identity, "quick")
	if err == nil || errors.Is(err, errNoFit) {
		t.Errorf("a kind nobody makes: %v", err)
	}
}
