// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package seasonal

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// mangroveKinds are the profiles of the tidal shore, in the profile data.
var mangroveKinds = []string{"kandelia-obovata", "aegiceras-corniculatum",
	"avicennia-marina", "bruguiera-gymnorhiza", "sonneratia-apetala"}

// mangroveSeeds is how many different seeds a test grows of each kind.
const mangroveSeeds = 12

// rootsSignature is every root's two ends, in the plan's own order.
func rootsSignature(roots []plantAxis) string {
	var signature string
	for _, root := range roots {
		signature += fmt.Sprintf("%.6f,%.6f,%.6f>%.6f,%.6f,%.6f;",
			root.root.X, root.root.Y, root.root.Z,
			root.end.X, root.end.Y, root.end.Z)
	}
	return signature
}

// mangroveRoots is the profile's roots as a function of one profile's
// copy, so a change made by a test never reaches the shared book.
func mangroveRoots(t *testing.T, change func(*Roots)) Profile {
	t.Helper()
	profile := plantProfiles["avicennia-marina"]
	if profile.Roots == nil {
		t.Fatal("avicennia-marina has no roots")
	}
	copied := *profile.Roots
	change(&copied)
	profile.Roots = &copied
	return profile
}

// TestMangroveProfilesCarryRoots
//
//	tests: Profile
//	behaviour: every mangrove profile has a roots block
//	ft:id=manufacture.mangrove.mangrove_profiles_carry_roots
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveProfilesCarryRoots(t *testing.T) {
	for _, name := range mangroveKinds {
		if plantProfiles[name].Roots == nil {
			t.Fatalf("%s shows no roots", name)
		}
	}
}

// TestMangroveRootsDifferBySeed
//
//	tests: Profile.Plan
//	behaviour: each mangrove grows a different root system from each of mangroveSeeds seeds
//	ft:id=manufacture.mangrove.mangrove_roots_differ_by_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveRootsDifferBySeed(t *testing.T) {
	for _, name := range mangroveKinds {
		profile := plantProfiles[name]
		seen := map[string]bool{}
		for number := range uint64(mangroveSeeds) {
			plan, err := profile.Plan(sow(number))
			if err != nil {
				t.Fatal(err)
			}
			seen[rootsSignature(plan.roots)] = true
		}
		if len(seen) != mangroveSeeds {
			t.Fatalf("%s: %d seeds grew %d different root systems", name,
				mangroveSeeds, len(seen))
		}
	}
}

// TestMangroveRootsAreTheSameForTheSameSeed
//
//	tests: Profile.Plan
//	behaviour: one seed grows the same mangrove roots twice
//	ft:id=manufacture.mangrove.mangrove_roots_are_the_same_for_the_same_seed
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveRootsAreTheSameForTheSameSeed(t *testing.T) {
	for _, name := range mangroveKinds {
		profile := plantProfiles[name]
		first, err := profile.Plan(sow(5))
		if err != nil {
			t.Fatal(err)
		}
		second, err := profile.Plan(sow(5))
		if err != nil {
			t.Fatal(err)
		}
		if rootsSignature(first.roots) != rootsSignature(second.roots) {
			t.Fatalf("%s: one seed grew two root systems", name)
		}
	}
}

// TestMangroveRootsStandInTheGroundAndRiseOutOfIt
//
//	tests: Profile.Plan
//	behaviour: every mangrove root reaches above ground, and at least one of each plant's goes below it
//	ft:id=manufacture.mangrove.mangrove_roots_stand_in_the_ground_and_rise_out_of_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveRootsStandInTheGroundAndRiseOutOfIt(t *testing.T) {
	for _, name := range mangroveKinds {
		profile := plantProfiles[name]
		for number := range uint64(mangroveSeeds) {
			plan, err := profile.Plan(sow(number))
			if err != nil {
				t.Fatal(err)
			}
			if len(plan.roots) == 0 {
				t.Fatalf("%s seed %d grew no roots", name, number)
			}
			rooted, risen := 0, 0
			for _, root := range plan.roots {
				if root.root.Y < 0 || root.end.Y < 0 {
					rooted++
				}
				if root.root.Y > 0 || root.end.Y > 0 {
					risen++
				}
			}
			if rooted == 0 || risen != len(plan.roots) {
				t.Fatalf("%s seed %d: %d roots in the ground, %d above, of %d",
					name, number, rooted, risen, len(plan.roots))
			}
		}
	}
}

// TestMangroveRootCountsStayInTheirRange
//
//	tests: Profile.Plan
//	behaviour: each mangrove's root count stays within its profile's range, prop roots counted in pairs
//	ft:id=manufacture.mangrove.mangrove_root_counts_stay_in_their_range
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveRootCountsStayInTheirRange(t *testing.T) {
	for _, name := range mangroveKinds {
		profile := plantProfiles[name]
		roots := profile.Roots
		per := 1
		if roots.Habit == rootProp {
			per = 2
		}
		for number := range uint64(mangroveSeeds) {
			plan, err := profile.Plan(sow(number))
			if err != nil {
				t.Fatal(err)
			}
			count := len(plan.roots) / per
			if len(plan.roots)%per != 0 || count < roots.Count.Minimum ||
				count > roots.Count.Maximum {
				t.Fatalf("%s seed %d: %d roots outside %d to %d", name, number,
					count, roots.Count.Minimum, roots.Count.Maximum)
			}
		}
	}
}

// TestMangroveBoundsEncloseEveryRoot
//
//	tests: Profile.Plan, Plan.Bounds
//	behaviour: a mangrove plan's bounds hold both ends of every root in x and z
//	ft:id=manufacture.mangrove.mangrove_bounds_enclose_every_root
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveBoundsEncloseEveryRoot(t *testing.T) {
	for _, name := range mangroveKinds {
		plan, err := plantProfiles[name].Plan(sow(3))
		if err != nil {
			t.Fatal(err)
		}
		box := plan.Bounds()
		for _, root := range plan.roots {
			for _, end := range []float64{root.root.X, root.end.X} {
				if end < box.Min.X || end > box.Max.X {
					t.Fatalf("%s: a root's end at x %v leaves its bounds", name, end)
				}
			}
			for _, end := range []float64{root.root.Z, root.end.Z} {
				if end < box.Min.Z || end > box.Max.Z {
					t.Fatalf("%s: a root's end at z %v leaves its bounds", name, end)
				}
			}
		}
	}
}

// mangroveManySeeds is how many seeds a budget test grows of each kind,
// enough to meet the seeds that put a kind nearest its cell budget.
const mangroveManySeeds = 2000

// TestMangroveFoliageStaysInItsCellBudgetForManySeeds
//
//	tests: Profile.Plan, Profile.Attachments
//	behaviour: over many seeds no mangrove passes maximum-cells foliage cells
//	ft:id=manufacture.mangrove.mangrove_foliage_stays_in_its_cell_budget_for_many_seeds
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveFoliageStaysInItsCellBudgetForManySeeds(t *testing.T) {
	budget := int(plantValue("maximum-cells"))
	for _, name := range mangroveKinds {
		profile := plantProfiles[name]
		most := 0
		for number := range uint64(mangroveManySeeds) {
			plan, err := profile.Plan(sow(number))
			if err != nil {
				t.Fatalf("%s seed %d: %v", name, number, err)
			}
			cells, err := profile.Attachments(plan, "clumps")
			if err != nil {
				t.Fatalf("%s seed %d: %v", name, number, err)
			}
			most = max(most, len(cells))
		}
		if most == 0 || most > budget {
			t.Fatalf("%s: at most %d cells of %d", name, most, budget)
		}
	}
}

// TestPlantsWithoutARootsBlockGrowNoRoots
//
//	tests: Profile.Plan
//	behaviour: oak, alder, poplar, manzanita, brush and joshua tree plan no exposed roots
//	ft:id=manufacture.mangrove.plants_without_a_roots_block_grow_no_roots
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestPlantsWithoutARootsBlockGrowNoRoots(t *testing.T) {
	for _, name := range []string{"valley-oak", "alder", "poplar", "manzanita",
		"chaparral-brush", "joshua-tree"} {
		plan, err := plantProfiles[name].Plan(sow(5))
		if err != nil {
			t.Fatal(err)
		}
		if len(plan.roots) != 0 {
			t.Fatalf("%s grew %d roots without asking", name, len(plan.roots))
		}
	}
}

// TestPencilRootsStandApartFromTheTrunk
//
//	tests: Profile.Plan
//	behaviour: every avicennia pencil root stands at least root-clearance from the trunk
//	ft:id=manufacture.mangrove.pencil_roots_stand_apart_from_the_trunk
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestPencilRootsStandApartFromTheTrunk(t *testing.T) {
	clearance := plantValue("root-clearance")
	profile := plantProfiles["avicennia-marina"]
	for number := range uint64(mangroveSeeds) {
		plan, err := profile.Plan(sow(number))
		if err != nil {
			t.Fatal(err)
		}
		for _, root := range plan.roots {
			if away := math.Hypot(root.root.X, root.root.Z); away < clearance {
				t.Fatalf("a pencil root stands %v m from the trunk, under %v",
					away, clearance)
			}
		}
	}
}

// TestMangroveRootsValidateTheirOwnBlock
//
//	tests: Profile.validRoots
//	behaviour: a mangrove's roots block and a profile without one are both accepted
//	ft:id=manufacture.mangrove.mangrove_roots_validate_their_own_block
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveRootsValidateTheirOwnBlock(t *testing.T) {
	if err := plantProfiles["avicennia-marina"].validRoots(); err != nil {
		t.Fatal(err)
	}
	if err := plantProfiles["valley-oak"].validRoots(); err != nil {
		t.Fatalf("a profile without roots is refused: %v", err)
	}
}

// TestMangroveRootsRefuseWhatCannotBeRoots
//
//	tests: Profile.validRoots
//	behaviour: an unknown habit or a count, height, radius, tip or spread out of range is refused
//	ft:id=manufacture.mangrove.mangrove_roots_refuse_what_cannot_be_roots
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveRootsRefuseWhatCannotBeRoots(t *testing.T) {
	for name, change := range map[string]func(*Roots){
		"an unknown habit":       func(roots *Roots) { roots.Habit = "stilt" },
		"no habit":               func(roots *Roots) { roots.Habit = "" },
		"no roots":               func(roots *Roots) { roots.Count.Minimum = 0 },
		"fewer than the least":   func(roots *Roots) { roots.Count.Maximum = roots.Count.Minimum - 1 },
		"more than the budget":   func(roots *Roots) { roots.Count.Maximum = int(plantValue("maximum-roots")) + 1 },
		"no height":              func(roots *Roots) { roots.Height.Minimum = 0 },
		"a negative height":      func(roots *Roots) { roots.Height.Minimum = -0.1 },
		"a most under the least": func(roots *Roots) { roots.Height.Maximum = roots.Height.Minimum / 2 },
		"no radius":              func(roots *Roots) { roots.Radius = 0 },
		"a tip as wide as foot":  func(roots *Roots) { roots.Tip = 1 },
		"a tip wider than foot":  func(roots *Roots) { roots.Tip = 2 },
		"a negative tip":         func(roots *Roots) { roots.Tip = -0.1 },
		"no spread":              func(roots *Roots) { roots.Spread = 0 },
		"a field inside the trunk's clearance": func(roots *Roots) {
			roots.Spread = plantValue("root-clearance") / 100
		},
		"a radius that is not a number": func(roots *Roots) { roots.Radius = math.NaN() },
		"a spread without end":          func(roots *Roots) { roots.Spread = math.Inf(1) },
	} {
		if err := mangroveRoots(t, change).validRoots(); err == nil {
			t.Fatalf("%s was accepted as a root system", name)
		}
	}
}

// TestPropRootsMayReachNearerTheTrunkThanPencilRootsMay
//
//	tests: Profile.validRoots
//	behaviour: a prop root spread inside the trunk clearance is accepted
//	ft:id=manufacture.mangrove.prop_roots_may_reach_nearer_the_trunk_than_pencil_roots_may
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestPropRootsMayReachNearerTheTrunkThanPencilRootsMay(t *testing.T) {
	// a field inside the clearance is nonsense for upright roots, which
	// must stand clear of the trunk, but a prop starts at the trunk
	profile := mangroveRoots(t, func(roots *Roots) {
		roots.Habit = rootProp
		roots.Spread = plantValue("root-clearance") / 100
	})
	if err := profile.validRoots(); err != nil {
		t.Fatalf("a short prop root was refused: %v", err)
	}
}

// TestMangroveProfilesAreNamedAsRecalledOrPicked
//
//	tests: Profile
//	behaviour: every mangrove profile is marked picked, recalled and not looked up
//	ft:id=manufacture.mangrove.mangrove_profiles_are_named_as_recalled_or_picked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-20
func TestMangroveProfilesAreNamedAsRecalledOrPicked(t *testing.T) {
	for _, name := range mangroveKinds {
		profile := plantProfiles[name]
		if profile.Status != "picked" ||
			!strings.Contains(profile.By, "recalled") ||
			!strings.Contains(profile.By, "not looked up") {
			t.Fatalf("%s does not say what was recalled: %q", name, profile.By)
		}
	}
}
