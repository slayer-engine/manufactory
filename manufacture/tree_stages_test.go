package manufacture

import (
	"slices"
	"strings"
	"testing"

	"github.com/janearc/slayer/maths"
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

// stagedDigest is the digest of a kind made at a detail from the
// staged seed.
func stagedDigest(t *testing.T, row Kind, detail string) string {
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
	return Digest(things, nil)
}

// bloomsOf is the bloom stages a species is drawn at.
func bloomsOf(species string) []string {
	if species == yoshinoSpecies {
		return BloomStageNames()
	}
	return []string{BloomNone}
}

// Every staged tree builds at every leaf stage and, for the Yoshino,
// every bloom over each, as a hull; and each stage of a species is a
// tree of its own, with a digest no other of its stages has.
func TestEveryStagedTreeBuildsAtEveryStage(t *testing.T) {
	for _, species := range StagedSpecies() {
		seen := map[string]TreeStage{}
		for _, leaves := range LeafStageNames() {
			for _, bloom := range bloomsOf(species) {
				stage := TreeStage{Leaves: leaves, Bloom: bloom}
				digest := stagedDigest(t, stagedTree(t, species, stage),
					"hull")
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

// sameHull is whether two stages of a species may make one hull: a
// plane's hull is its crown as a box, which is the same box in leaf,
// leafing and in bud, and in its two autumn stages too.
func sameHull(species string, one, other TreeStage) bool {
	boxed := map[string]string{LeafBudBreak: "green", LeafOut: "green",
		LeafFull: "green", LeafColouring: "autumn", LeafFalling: "autumn"}
	return species == planeSpecies && boxed[one.Leaves] != "" &&
		boxed[one.Leaves] == boxed[other.Leaves]
}

// The new stages build at the quick detail too, where their leaves,
// buds and litter are drawn one by one.
func TestTheNewStagesBuildNear(t *testing.T) {
	for _, row := range []struct {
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
	} {
		stagedDigest(t, stagedTree(t, row.species, row.stage), "quick")
	}
}

// A stage a kind already drew is drawn by that kind: the Yoshino and
// elm rows, and the plane at its season, make the same tree as the
// staged tree at their stage.
func TestTheStagesTheKindsDrewAreTheKinds(t *testing.T) {
	plane, err := StagedTree(planeSpecies)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		species string
		stage   TreeStage
		kind    string
		season  string
	}{
		{yoshinoSpecies, TreeStage{Leaves: LeafDormant},
			"yoshino-cherry-bare", ""},
		{yoshinoSpecies, TreeStage{Leaves: LeafDormant, Bloom: BloomOpen},
			"yoshino-cherry", ""},
		{yoshinoSpecies, TreeStage{Leaves: LeafColouring},
			"yoshino-cherry-autumn", ""},
		{elmSpecies, TreeStage{Leaves: LeafDormant},
			"american-elm-bare", ""},
		{elmSpecies, TreeStage{Leaves: LeafFull}, "american-elm", ""},
		{elmSpecies, TreeStage{Leaves: LeafColouring},
			"american-elm-autumn", ""},
		{planeSpecies, TreeStage{Leaves: LeafDormant}, "", "winter"},
		{planeSpecies, TreeStage{Leaves: LeafFull}, "", "summer"},
		{planeSpecies, TreeStage{Leaves: LeafColouring}, "", "autumn"},
	} {
		want, err := WithSeason(plane, row.season)
		if row.kind != "" {
			want, err = KindNamed(row.kind)
		}
		if err != nil {
			t.Fatal(err)
		}
		staged := stagedTree(t, row.species, row.stage)
		if Line(staged, stagedSeed, nil) != Line(want, stagedSeed, nil) {
			t.Errorf("%s at %v is not %s%s", row.species, row.stage,
				row.kind, row.season)
		}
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

// A Yoshino in bloom over its leaves has its flowers and its leaves,
// and one after its bloom has petals on the ground and no flowers open.
func TestTheYoshinoBloomsOverItsLeaves(t *testing.T) {
	open := madeLooks(t, stagedTree(t, yoshinoSpecies,
		TreeStage{Leaves: LeafOut, Bloom: BloomOpen}), "hull")
	if !open["ivory Yoshino petal"] || !open["Yoshino summer leaves"] {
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
