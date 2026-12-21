// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package seasonal

import (
	"math"
	"strings"
	"testing"
)

// TestPlantPlanBudgetsExposedRootsAndBranchesTogether
//
//	tests: plan_limits
//	behaviour: plant plan budgets exposed roots and branches together
//	ft:id=manufacture.plan_limits.plant_plan_budgets_exposed_roots_and_branches_together
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPlantPlanBudgetsExposedRootsAndBranchesTogether(t *testing.T) {
	profile := plantProfiles["bruguiera-gymnorhiza"]
	roots := *profile.Roots
	profile.Roots = &roots
	profile.Roots.Habit = rootProp
	profile.Roots.Count.Minimum = 128
	profile.Roots.Count.Maximum = 128
	profile.Stems = 1
	profile.Children = 2
	profile.Orders = 7 // 255 scaffold axes, plus 256 prop-root segments.
	plan, err := profile.Plan(sow(1))
	if err != nil || len(plan.axes) != 255 || len(plan.roots) != 256 {
		t.Fatalf("near-budget plan: %d axes, %d roots, %v", len(plan.axes), len(plan.roots), err)
	}
	profile.Children = 4
	profile.Orders = 4 // 341 scaffold axes, plus 256 prop-root segments.
	if _, err := profile.Plan(sow(1)); err == nil || !strings.Contains(err.Error(), "budget") {
		t.Fatalf("expected combined woody-axis budget refusal, got %v", err)
	}
}

// TestPlantPlanRefusesDerivedNonfiniteGeometry
//
//	tests: plan_limits
//	behaviour: plant plan refuses derived nonfinite geometry
//	ft:id=manufacture.plan_limits.plant_plan_refuses_derived_nonfinite_geometry
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPlantPlanRefusesDerivedNonfiniteGeometry(t *testing.T) {
	base := plantProfiles["valley-oak"]
	for _, tc := range []struct {
		name   string
		change func(*Profile)
	}{
		{"root radius overflows", func(p *Profile) {
			p.Scale.Minimum, p.Scale.Maximum = math.MaxFloat64, math.MaxFloat64
			p.Slenderness = 2
		}},
		{"child length overflows", func(p *Profile) {
			p.Scale.Minimum, p.Scale.Maximum = 3, 3
			p.Reach = math.MaxFloat64
			p.Orders = 1
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile := base
			tc.change(&profile)
			if _, err := profile.Plan(sow(1)); err == nil {
				t.Fatal("accepted nonfinite derived axis")
			}
		})
	}
}

// TestPlantPlanRefusesNonfiniteExposedRoot
//
//	tests: plan_limits
//	behaviour: plant plan refuses nonfinite exposed root
//	ft:id=manufacture.plan_limits.plant_plan_refuses_nonfinite_exposed_root
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestPlantPlanRefusesNonfiniteExposedRoot(t *testing.T) {
	profile := plantProfiles["bruguiera-gymnorhiza"]
	roots := *profile.Roots
	profile.Roots = &roots
	profile.Roots.Spread = math.MaxFloat64
	profile.Scale.Minimum, profile.Scale.Maximum = 3, 3
	if _, err := profile.Plan(sow(1)); err == nil {
		t.Fatal("accepted nonfinite exposed root")
	}
}
