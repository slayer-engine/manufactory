// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// stagedSeed is the seed the staged trees are made from in these tests.
const stagedSeed = 8

// stagedTree is the tree of a species at a stage, or the test stops.
func stagedTree(t *testing.T, species string, stage TreeStage) Kind {
	t.Helper()
	row, err := StagedTree(species)
	if err != nil {
		t.Fatal(err)
	}
	staged, err := WithStage(row, stage)
	if err != nil {
		t.Fatal(err)
	}
	return staged
}

// stagedThings builds a kind from the staged seed and checks that it
// offers at least one drawable thing at the requested detail.
func stagedThings(t *testing.T, row Kind, detail string) []thing.Thing {
	t.Helper()
	made, err := MakeWithComplexity(row, Sow(stagedSeed), detail)
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Local())
	if err != nil || len(things) == 0 {
		t.Fatalf("%s at %s staged %d things, %v", row.name, detail,
			len(things), err)
	}
	return things
}

// bloomsOf is the bloom stages a species is drawn at.
func bloomsOf(species string) []string {
	if species == yoshinoSpecies {
		return BloomStageNames()
	}
	return []string{BloomNone}
}

// TestEveryStagedTreeBuildsAtEveryStage
//
//	tests: StagedSpecies, LeafStageNames, stagedTree, Digest
//	behaviour: every staged tree species builds distinct hulls across its leaf and bloom stages
//	added: 2026-12-20
//
//	ft:id=manufacture.tree_stages.every_staged_tree_builds_at_every_stage
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated
//	ft:objective=none
func TestEveryStagedTreeBuildsAtEveryStage(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		if len(StagedSpecies()) == 0 || len(LeafStageNames()) == 0 {
			t.Fatal("staged species or leaf stage table is empty")
		}
		return
	}
	for _, species := range StagedSpecies() {
		seen := map[string]TreeStage{}
		for _, leaves := range LeafStageNames() {
			for _, bloom := range bloomsOf(species) {
				stage := TreeStage{Leaves: leaves, Bloom: bloom}
				drawn := stagedThings(t, stagedTree(t, species, stage),
					"hull")
				digest := Digest(drawn, nil)
				if before, found := seen[digest]; found &&
					!sameHull(species, stage, before) {
					t.Errorf("%s: %v and %v are one tree", species,
						stage, before)
				}
				seen[digest] = stage
			}
		}
	}
}

// TestStagedTreeRefusesUnknownSpecies
//
//	tests: StagedTree
//	behaviour: requesting a staged tree for an unknown species returns an error
//	anti-test of: TestEveryStagedTreeBuildsAtEveryStage
//	added: 2026-12-20
//
//	ft:id=manufacture.tree_stages.staged_tree_refuses_unknown_species
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestStagedTreeRefusesUnknownSpecies(t *testing.T) {
	if _, err := StagedTree("unknown-species-fixture"); err == nil {
		t.Fatal("expected error for unknown staged tree species")
	}
}

// sameHull is whether two stages of a species may make one hull: a
// plane's hull is its crown as a box, which is the same box in leaf,
// leafing and in bud, and in its two autumn stages too.
func sameHull(species string, one, other TreeStage) bool {
	boxed := map[string]string{LeafBudBreak: "green", LeafOut: "green",
		LeafFull: "green", LeafColouring: "autumn", LeafFalling: "autumn"}
	return species == planeSpecies && boxed[one.Leaves] != "" &&
		boxed[one.Leaves] == boxed[other.Leaves]
}

// TestTheNewStagesBuildNear
//
//	tests: stagedTree, stagedThings
//	behaviour: new intermediate leaf and bloom stages resolve and build at quick detail
//	added: 2026-12-20
//
//	ft:id=manufacture.tree_stages.the_new_stages_build_near
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated
//	ft:objective=none
func TestTheNewStagesBuildNear(t *testing.T) {
	t.Parallel()
	rows := []struct {
		species string
		stage   TreeStage
	}{
		{elmSpecies, TreeStage{Leaves: LeafBudBreak}},
		{elmSpecies, TreeStage{Leaves: LeafOut}},
		{elmSpecies, TreeStage{Leaves: LeafFalling}},
		{planeSpecies, TreeStage{Leaves: LeafBudBreak}},
		{planeSpecies, TreeStage{Leaves: LeafOut}},
		{planeSpecies, TreeStage{Leaves: LeafFalling}},
		{yoshinoSpecies, TreeStage{Leaves: LeafOut, Bloom: BloomOpen}},
		{yoshinoSpecies, TreeStage{Leaves: LeafBudBreak,
			Bloom: BloomFallen}},
		{yoshinoSpecies, TreeStage{Leaves: LeafFalling}},
	}
	for _, row := range rows {
		kind := stagedTree(t, row.species, row.stage)
		if testing.Short() {
			_ = kind
			continue
		}
		stagedThings(t, kind, "quick")
	}
}

// TestStagedTreeRefusesUnknownLeafStage
//
//	tests: StagedTree, WithStage
//	behaviour: unknown leaf stage name is refused with an error
//	anti-test of: TestTheNewStagesBuildNear
//	added: 2026-12-20
//
//	ft:id=manufacture.tree_stages.staged_tree_refuses_unknown_leaf_stage
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestStagedTreeRefusesUnknownLeafStage(t *testing.T) {
	base, err := StagedTree(elmSpecies)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := WithStage(base, TreeStage{Leaves: "not-a-leaf-stage"}); err == nil {
		t.Fatal("expected error for unknown leaf stage")
	}
}

// TestStagedTreeDistinctStagesDiffer
//
//	tests: StagedTree, Line
//	behaviour: dormant and full-leaf stages produce distinct tree recipes
//	anti-test of: TestStagedTreeAliasesMatchNamedKinds
//	added: 2026-12-20
//
//	ft:id=manufacture.tree_stages.staged_tree_distinct_stages_differ
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated
//	ft:objective=none
func TestStagedTreeDistinctStagesDiffer(t *testing.T) {
	bare := stagedTree(t, elmSpecies, TreeStage{Leaves: LeafDormant})
	full := stagedTree(t, elmSpecies, TreeStage{Leaves: LeafFull})
	if testing.Short() {
		_ = bare
		_ = full
		return
	}
	if Line(bare, stagedSeed, nil) == Line(full, stagedSeed, nil) {
		t.Fatal("dormant and full-leaf elm produced identical line")
	}
}

// madeLooks is the names of the materials of a kind made at a detail.
func madeLooks(t *testing.T, row Kind, detail string) map[string]bool {
	t.Helper()
	made, err := MakeWithComplexity(row, Sow(stagedSeed), detail)
	if err != nil {
		t.Fatal(err)
	}
	things, err := made.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, one := range things {
		if one.Material != nil {
			names[one.Material.Name] = true
		}
	}
	return names
}

// A tree in bud wears its bud colour, a Yoshino in leaf its greens and
// one falling its autumn colours, and a plane in bud its green is the
// bud colour.
//
//	tests: MakeWithComplexity
//	behaviour: the elm in bud, Yoshino in leaf and falling and plane in bud wear that stage's looks
//	ft:id=manufacture.tree_stages.each_stage_wears_its_colours
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestEachStageWearsItsColours(t *testing.T) {
	elm := madeLooks(t, stagedTree(t, elmSpecies,
		TreeStage{Leaves: LeafBudBreak}), "hull")
	if !elm["swelling elm buds"] {
		t.Errorf("the elm in bud wears %v", elm)
	}
	cherry := madeLooks(t, stagedTree(t, yoshinoSpecies,
		TreeStage{Leaves: LeafFull}), "hull")
	if !cherry["Yoshino summer leaves"] || cherry["ivory Yoshino petal"] {
		t.Errorf("the Yoshino in leaf wears %v", cherry)
	}
	falling := madeLooks(t, stagedTree(t, yoshinoSpecies,
		TreeStage{Leaves: LeafFalling}), "hull")
	if !falling["amber cherry leaves"] {
		t.Errorf("the falling Yoshino wears %v", falling)
	}
	plane, err := MakeWithComplexity(stagedTree(t, planeSpecies,
		TreeStage{Leaves: LeafBudBreak}), Sow(stagedSeed), "hull")
	if err != nil {
		t.Fatal(err)
	}
	if got := plane.dressed[leaf].Colour; got != maths.RGB(profileBud.R,
		profileBud.G, profileBud.B) {
		t.Errorf("the plane in bud is %v", got)
	}
}

// A Yoshino leafing out wears its own opening colours and none of the
// summer greens, and the elm leafing out still wears its spring green.
//
//	tests: StagedTree, WithStage, MakeWithComplexity
//	behaviour: leafing out, the Yoshino wears olive bronze leaves and the elm spring leaves
//	ft:id=manufacture.tree_stages.a_yoshino_leafing_out_wears_its_own_palette
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestAYoshinoLeafingOutWearsItsOwnPalette(t *testing.T) {
	cherry := madeLooks(t, stagedTree(t, yoshinoSpecies,
		TreeStage{Leaves: LeafOut}), "hull")
	if !cherry["olive bronze Yoshino leaves"] ||
		cherry["Yoshino summer leaves"] {
		t.Errorf("the Yoshino leafing out wears %v", cherry)
	}
	elm := madeLooks(t, stagedTree(t, elmSpecies,
		TreeStage{Leaves: LeafOut}), "hull")
	if !elm["spring elm leaves"] {
		t.Errorf("the elm leafing out wears %v", elm)
	}
}

// The leaves of a Yoshino in leaf, opening, full or in autumn, give light
// of their own, and the buds do not.
//
//	tests: MakeWithComplexity
//	behaviour: Yoshino leaves glow from leaf out to falling, but not at bud break
//	ft:id=manufacture.tree_stages.yoshino_leaves_glow_but_buds_do_not
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestYoshinoLeavesGlowButBudsDoNot(t *testing.T) {
	for stage, glows := range map[string]bool{LeafOut: true, LeafFull: true,
		LeafColouring: true, LeafFalling: true, LeafBudBreak: false} {
		made, err := MakeWithComplexity(stagedTree(t, yoshinoSpecies,
			TreeStage{Leaves: stage}), Sow(stagedSeed), "hull")
		if err != nil {
			t.Fatal(err)
		}
		got := made.dressed[cherryFoliage].Glow != maths.Light{}
		if got != glows {
			t.Errorf("%s leaves glow is %v, want %v", stage, got, glows)
		}
	}
}

// leafLength is the mean length of the leaves in a skin: from a leaf's
// root to its tip, the sixth rim vertex.
func leafLength(skin surface) float64 {
	const facesToALeaf, tipFace = 10, 5 // elmLeaf's faces; the tip's
	var sum float64
	count := 0
	for first := 0; first+tipFace < len(skin); first += facesToALeaf {
		sum += skin[first+tipFace][1].Sub(skin[first][1]).Len()
		count++
	}
	return sum / float64(count)
}

// meanLeaf is the mean leaf length of a Yoshino at a leaf stage, as a
// hull or not, over forty sprays.
func meanLeaf(stage string, hull bool) float64 {
	leaves := make([]surface, leafRoles)
	tree := yoshinoCherry{look: lookAt(TreeStage{Leaves: stage}), hull: hull}
	for spray := range 40 {
		cherryLeafSpray(leaves, Sow(stagedSeed).sprout(5, spray),
			maths.V(0, 3, 0), tree, nil)
	}
	return leafLength(append(append(leaves[0], leaves[1]...), leaves[2]...))
}

// A hull of a crown leafing out draws its leaves whole, so a distant tree
// keeps its colour; near, they are the stage's share. A hull in full leaf
// draws them as it always did.
//
//	tests: cherryLeafSpray
//	behaviour: a hull's leaves are 1.3 times longer when leafing out, and unchanged in full leaf
//	ft:id=manufacture.tree_stages.a_hull_leafing_out_draws_whole_leaves
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestAHullLeafingOutDrawsWholeLeaves(t *testing.T) {
	near, far := meanLeaf(LeafOut, false), meanLeaf(LeafOut, true)
	if far < 1.3*near {
		t.Errorf("leaves leafing out are %g m near and %g m on a hull",
			near, far)
	}
	if meanLeaf(LeafFull, true) != meanLeaf(LeafFull, false) {
		t.Error("a hull in full leaf draws its leaves another length")
	}
}

// leafRoots is the root of each leaf in a skin of leaves, one leaf to
// every ten faces, the root being the first rim vertex of its first face.
func leafRoots(skin surface) []maths.Vec {
	const facesToALeaf = 10 // the faces elmLeaf draws for one leaf
	var roots []maths.Vec
	for first := 0; first < len(skin); first += facesToALeaf {
		roots = append(roots, skin[first][1])
	}
	return roots
}

// sprayOf is one spray of leaves of a Yoshino at a leaf stage, and the
// ends of the twigs drawn for it.
func sprayOf(stage string, twigs bool) ([]maths.Vec, []maths.Vec) {
	var ends []maths.Vec
	stem := func(end maths.Vec) { ends = append(ends, end) }
	if !twigs {
		stem = nil
	}
	leaves := make([]surface, leafRoles)
	tree := yoshinoCherry{look: lookAt(TreeStage{Leaves: stage})}
	var roots []maths.Vec
	for spray := range 40 {
		cherryLeafSpray(leaves, Sow(stagedSeed).sprout(5, spray),
			maths.V(0, 3, 0), tree, stem)
	}
	for _, skin := range leaves {
		roots = append(roots, leafRoots(skin)...)
	}
	return roots, ends
}

// Every leaf of a Yoshino in bud, leafing out, in full leaf, colouring or
// falling hangs from a twig: a twig ends where each leaf's root is, and
// there is no twig without one. A crown in leaf lies its leaves farther
// from the spray's pivot than a bud or an opening leaf does.
//
//	tests: cherryLeafSpray
//	behaviour: every near Yoshino leaf starts at a twig's end, close to its pivot
//	ft:id=manufacture.tree_stages.every_yoshino_leaf_hangs_from_a_twig
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestEveryYoshinoLeafHangsFromATwig(t *testing.T) {
	hands := map[string]float64{LeafOut: .06, LeafBudBreak: .06,
		LeafFull: .2, LeafColouring: .2, LeafFalling: .2}
	for stage, hand := range hands {
		roots, ends := sprayOf(stage, true)
		if len(roots) == 0 || len(roots) != len(ends) {
			t.Fatalf("%s: %d leaves and %d twigs", stage, len(roots),
				len(ends))
		}
		for _, root := range roots {
			if !slices.Contains(ends, root) {
				t.Errorf("%s: a leaf at %v hangs from no twig", stage, root)
			}
			if gap := root.Sub(maths.V(0, 3, 0)).Len(); gap > hand {
				t.Errorf("%s: a leaf is %g m from its pivot", stage, gap)
			}
		}
	}
}

// Anti-test: a stem that is nil, as on a hull, is never called, and the
// leaves are still drawn; a crown in leaf carries more to a spray than
// the nine of the old row.
//
//	tests: cherryLeafSpray
//	behaviour: a hull spray has leaves at three stages, and a near full crown has 40 sprays' worth
//	ft:id=manufacture.tree_stages.a_hull_draws_no_leaf_twigs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestAHullDrawsNoLeafTwigs(t *testing.T) {
	for _, stage := range []string{LeafOut, LeafFull, LeafColouring} {
		if roots, _ := sprayOf(stage, false); len(roots) == 0 {
			t.Errorf("a %s hull has no leaves", stage)
		}
	}
	if roots, _ := sprayOf(LeafFull, true); len(roots) < 40*cherrySprayLeaves {
		t.Errorf("a full crown has %d leaves on forty sprays", len(roots))
	}
}

// A Yoshino in bloom over its leaves has its flowers and its leaves,
// and one after its bloom has petals on the ground and no flowers open.
//
//	tests: MakeWithComplexity, good.Things
//	behaviour: in bloom the Yoshino wears petals and leaves, and after it the petals lie on the ground
//	ft:id=manufacture.tree_stages.the_yoshino_blooms_over_its_leaves
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestTheYoshinoBloomsOverItsLeaves(t *testing.T) {
	open := madeLooks(t, stagedTree(t, yoshinoSpecies,
		TreeStage{Leaves: LeafOut, Bloom: BloomOpen}), "hull")
	if !open["ivory Yoshino petal"] ||
		!open["olive bronze Yoshino leaves"] {
		t.Errorf("the Yoshino leafing in bloom wears %v", open)
	}
	after, err := MakeWithComplexity(stagedTree(t, yoshinoSpecies,
		TreeStage{Leaves: LeafOut, Bloom: BloomFallen}), Sow(stagedSeed),
		"hull")
	if err != nil {
		t.Fatal(err)
	}
	things, err := after.Things(maths.Local())
	if err != nil {
		t.Fatal(err)
	}
	const ground = .05 // metres; a fallen petal lies lower than this
	petals := 0
	for _, one := range things {
		if one.Material == nil || one.Material.Name != "ivory Yoshino petal" {
			continue
		}
		petals++
		if high := one.Shape.Bounds().Max.Y; high > ground {
			t.Errorf("a petal after the bloom is %g m up", high)
		}
	}
	if petals == 0 {
		t.Error("no petals lie under the Yoshino after its bloom")
	}
}

// The mapping of words is total: every leaf stage and bloom word is
// one WithStage takes, and each staged species has its foliage.
//
//	tests: LeafStageNames, StagedSpecies, StagedTree, FoliageOf
//	behaviour: there is a look for each leaf stage, and three staged species, only Yoshino flowering
//	ft:id=manufacture.tree_stages.every_stage_word_is_taken
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestEveryStageWordIsTaken(t *testing.T) {
	if len(LeafStageNames()) != len(stageLooks) {
		t.Errorf("%d leaf stages, %d looks", len(LeafStageNames()),
			len(stageLooks))
	}
	want := []string{planeSpecies, yoshinoSpecies, elmSpecies}
	if !slices.Equal(StagedSpecies(), want) {
		t.Errorf("staged species %v, want %v", StagedSpecies(), want)
	}
	for _, species := range StagedSpecies() {
		row, err := StagedTree(species)
		if err != nil {
			t.Fatal(err)
		}
		foliage := FoliageOf(row)
		if foliage.Species != species || !foliage.Deciduous ||
			foliage.Flowers != (species == yoshinoSpecies) {
			t.Errorf("%s says %+v", species, foliage)
		}
	}
}

// refusedWith is a refusal that must name every word given.
func refusedWith(t *testing.T, err error, words ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("taken; want a refusal naming %q", words)
	}
	for _, word := range words {
		if !strings.Contains(err.Error(), word) {
			t.Errorf("%q does not name %q", err, word)
		}
	}
}

// the anti-test: a stage word there is none of, a bloom on a tree
// without flowers, a kind with no stages and a species not drawn by
// stage are each refused, never drawn as something near.
//
//	tests: StagedTree, WithStage, KindNamed, FoliageOf
//	behaviour: unknown stages or species, or bloom on a flowerless tree, are refused by name
//	ft:id=manufacture.tree_stages.what_is_not_a_stage_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-01
func TestWhatIsNotAStageIsRefused(t *testing.T) {
	elm, err := StagedTree(elmSpecies)
	if err != nil {
		t.Fatal(err)
	}
	_, err = WithStage(elm, TreeStage{Leaves: "half-leaf"})
	refusedWith(t, err, "half-leaf", LeafFalling)
	_, err = WithStage(elm, TreeStage{Leaves: LeafFull, Bloom: "wilting"})
	refusedWith(t, err, "wilting", BloomFallen)
	_, err = WithStage(elm, TreeStage{Leaves: LeafFull, Bloom: BloomOpen})
	refusedWith(t, err, "american-elm", "no flowers")
	plane, err := StagedTree(planeSpecies)
	if err != nil {
		t.Fatal(err)
	}
	_, err = WithStage(plane, TreeStage{Leaves: LeafOut, Bloom: BloomFallen})
	refusedWith(t, err, "london-plane", "no flowers")
	memorial, err := KindNamed("jefferson-memorial")
	if err != nil {
		t.Fatal(err)
	}
	_, err = WithStage(memorial, TreeStage{Leaves: LeafFull})
	refusedWith(t, err, "jefferson-memorial", "stage")
	_, err = StagedTree("Quercus lobata")
	refusedWith(t, err, "Quercus lobata", yoshinoSpecies, elmSpecies)
	if got := FoliageOf(memorial); got != (Foliage{}) {
		t.Errorf("the memorial has foliage %+v", got)
	}
}
