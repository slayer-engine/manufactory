// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"maps"
	"testing"
)

// TestJetDisplayComponentsRecreateEachAssembly
//
//	tests: JetDisplay, MakeWithComplexity, jetProfile.sections
//	behaviour: a jet's sections add up to the whole engine, and exploding only spreads it along x
//	ft:id=manufacture.jet_display.jet_display_components_recreate_each_assembly
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-29
func TestJetDisplayComponentsRecreateEachAssembly(t *testing.T) {
	draw := func(kind, component string) good {
		t.Helper()
		row, err := JetDisplay(kind, component)
		if err != nil {
			t.Fatal(err)
		}
		made, err := MakeWithComplexity(row, Sow(5), "quick")
		if err != nil {
			t.Fatal(err)
		}
		return made
	}
	for _, profile := range jetProfiles {
		t.Run(profile.name, func(t *testing.T) {
			full := draw(profile.name, "")
			casing := draw(profile.name, "case")
			bounds := casing.Bounds()
			counts := casing.partCounts()
			for _, section := range profile.sections() {
				piece := draw(profile.name, section.node.Name)
				bounds = enclosing(bounds, piece.Bounds())
				for role, count := range piece.partCounts() {
					counts[role] += count
				}
			}
			if full.Bounds() != bounds || !maps.Equal(full.partCounts(), counts) {
				t.Fatal("installed component bounds or parts differ from the whole engine")
			}
			exposed, exploded := draw(profile.name, "exposed"), draw(profile.name, "exploded")
			span := func(made good) float64 { box := made.Bounds(); return box.Max.X - box.Min.X }
			if !maps.Equal(exposed.partCounts(), exploded.partCounts()) || span(exploded) <= span(exposed) {
				t.Fatal("exploding the core changed its parts or failed to separate them")
			}
		})
	}
}
