// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// weepingWillow is the weeping willow's row in the built-in book.
const weepingWillow = "salix-sepulcralis"

// plantAt is a plant from the built-in book at a leaf stage, or as its
// row draws it for none, or the test's end.
func plantAt(t *testing.T, name, stage string) seasonalPlant {
	t.Helper()
	row, err := defaultPlantProfiles.NewPlant(name)
	if err != nil {
		t.Fatal(err)
	}
	if stage != "" {
		if row, err = WithStage(row, TreeStage{Leaves: stage}); err != nil {
			t.Fatal(err)
		}
	}
	return row.how.(seasonalPlant)
}

// leavesDrawn is the colour a plant's leaves are drawn in.
func leavesDrawn(plant seasonalPlant) maths.Light {
	return plant.looks()[leaf].Colour
}

// The willow's leaves open in its spring colour, are green in full leaf
// and turn its autumn colour; a row that says no spring colour opens its
// leaves in its green.
//
//	tests: PlantProfiles.NewPlant, WithStage, seasonalPlant.looks
//	behaviour: the weeping willow wears its spring, green and autumn colours at their stages
//	ft:id=manufacture.weeping_willow.the_weeping_willow_colours_its_leaves_by_season
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-02
func TestTheWeepingWillowColoursItsLeavesBySeason(t *testing.T) {
	profile := plantAt(t, weepingWillow, "").profile
	spring := *profile.Spring
	for stage, want := range map[string]maths.Light{
		LeafOut:       maths.RGB(spring.R, spring.G, spring.B),
		LeafFull:      maths.RGB(profile.Green.R, profile.Green.G, profile.Green.B),
		LeafColouring: maths.RGB(profile.Autumn.R, profile.Autumn.G, profile.Autumn.B),
	} {
		if got := leavesDrawn(plantAt(t, weepingWillow, stage)); got != want {
			t.Errorf("at %s the leaves are %v, want %v", stage, got, want)
		}
	}
	white := plantAt(t, "salix-alba", "")
	green := white.profile.Green
	if got := leavesDrawn(plantAt(t, "salix-alba", LeafOut)); got !=
		maths.RGB(green.R, green.G, green.B) {
		t.Errorf("a willow with no spring colour opens its leaves %v", got)
	}
}

// In summer the willow's leaves hang with its shoots nearly to the
// ground; in winter it keeps its wood and its shoots' wood, and no
// leaves.
//
//	tests: seasonalPlant.madeAt, PlantProfiles.NewPlant, WithSeason
//	behaviour: a winter weeping willow has no leaves but as much wood as in summer
//	ft:id=manufacture.weeping_willow.the_weeping_willow_is_bare_in_winter
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-02
func TestTheWeepingWillowIsBareInWinter(t *testing.T) {
	summer, err := plantAt(t, weepingWillow, "").madeAt(Sow(7), "quick")
	if err != nil {
		t.Fatal(err)
	}
	hung := plantAt(t, weepingWillow, "").profile.Weeping
	if summer.groups[leaf] == nil || summer.extent == nil ||
		summer.extent.Min.Y > hung.Clearance+1 {
		t.Fatalf("the summer willow has leaves %v, reaching down to %v",
			summer.groups[leaf] != nil, summer.extent)
	}
	row, err := defaultPlantProfiles.NewPlant(weepingWillow)
	if err != nil {
		t.Fatal(err)
	}
	if row, err = WithSeason(row, "winter"); err != nil {
		t.Fatal(err)
	}
	winter, err := row.how.(seasonalPlant).madeAt(Sow(7), "quick")
	if err != nil {
		t.Fatal(err)
	}
	if winter.groups[leaf] != nil {
		t.Error("the winter willow has leaves")
	}
	if len(winter.groups[body].Members()) !=
		len(summer.groups[body].Members()) {
		t.Errorf("the winter willow has %d pieces of wood, the summer %d",
			len(winter.groups[body].Members()),
			len(summer.groups[body].Members()))
	}
}

// springShoots is how many shoots the spring willow hangs at the least,
// more than the most the first draw's could.
const springShoots = 3000

// In spring, as its leaves open, the willow hangs a full crown of shoots:
// three thousand or more, in clumps with gaps between them, which the
// seasonal package's clump test holds; a curtain with no gap anywhere is
// no longer asked, since a willow's clumps leave gaps.
//
//	tests: seasonalPlant.staged
//	behaviour: a weeping willow leafing out hangs at least springShoots shoots
//	ft:id=manufacture.weeping_willow.the_spring_willow_hangs_many_shoots
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-03
func TestTheSpringWillowHangsManyShoots(t *testing.T) {
	profile := plantAt(t, weepingWillow, LeafOut).staged()
	plan, err := profile.Plan(Sow(7))
	if err != nil {
		t.Fatal(err)
	}
	shoots, err := profile.Shoots(plan, "quick")
	if err != nil {
		t.Fatal(err)
	}
	if len(shoots) < springShoots {
		t.Errorf("the spring willow hangs %d shoots, want %d or more",
			len(shoots), springShoots)
	}
}

// slopeRun is how far the slope runs for each metre it rises, as the
// distillery's hill falls about one in 2.3 (measured there,
// testdata/distillery/distillery.yaml).
const slopeRun = 2.3

// slopeUnder is ground rising one in slopeRun toward x through a thing's
// foot.
func slopeUnder(x, _ float64) float64 { return x / slopeRun }

// A plant whose roots or shoots reach the ground is made for the ground
// under it: the willow on a slope reaches lower than on flat ground, its
// downhill buttresses going into the falling ground. A plant that reaches
// no ground is refused one.
//
//	tests: Grounded, ReachesGround, extentOf
//	behaviour: on a slope the willow reaches lower than on flat, and a valley oak takes no ground
//	ft:id=manufacture.weeping_willow.a_willow_is_made_for_the_ground_under_it
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-03
func TestAWillowIsMadeForTheGroundUnderIt(t *testing.T) {
	row, err := defaultPlantProfiles.NewPlant(weepingWillow)
	if err != nil {
		t.Fatal(err)
	}
	grounded, err := Grounded(row, slopeUnder)
	if err != nil || !ReachesGround(row) {
		t.Fatalf("the willow is not made for the ground: %v", err)
	}
	flat, err := extentOf(row, Sow(41))
	if err != nil {
		t.Fatal(err)
	}
	sloped, err := extentOf(grounded, Sow(41))
	if err != nil {
		t.Fatal(err)
	}
	if sloped.Min.Y >= flat.Min.Y {
		t.Errorf("on a slope the willow reaches down to %.2f m, on flat "+
			"ground to %.2f", sloped.Min.Y, flat.Min.Y)
	}
	oak, err := defaultPlantProfiles.NewPlant("valley-oak")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Grounded(oak, slopeUnder); err == nil || ReachesGround(oak) {
		t.Error("a valley oak, which reaches no ground, was given one")
	}
}
