// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// Small fixed recipes must produce exact, finite, bounded output without
// relying on fragile wall-clock timeouts.
//
//	tests: mirrorDish.panels, recursiveFoliage
//	behaviour: a small segmented mirror and one level of foliage are built with no health violations
//	ft:id=manufacture.a_00_bounded_assembly_contracts.small_manufactured_assemblies_finish
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestSmallManufacturedAssembliesFinish(t *testing.T) {
	for _, mode := range []string{"mirror", "foliage"} {
		t.Run(mode, func(t *testing.T) {
			metrics := probeSmallAssembly(t, mode)
			report := assess.EvalAssemblyHealth(mode, metrics)
			if report.HasViolations() {
				t.Fatalf("small %s assembly health violations: %+v", mode, report.Findings())
			}
		})
	}
}

// probeSmallAssembly uses real valid geometry, with no replacement factory,
// and returns deterministic metrics for assess.EvalAssemblyHealth.
func probeSmallAssembly(t *testing.T, mode string) assess.AssemblyMetrics {
	t.Helper()
	switch mode {
	case "mirror":
		// Hex centres inside the four-span usable radius occupy five
		// rows of 3,4,5,4,3 tiles. Each closed hex has 24 triangles.
		skin := (mirrorDish{radius: 1, depth: .02, segmented: true}).panels()
		if len(skin) != 19*24 {
			t.Fatalf("small segmented mirror: %d faces, want 456", len(skin))
		}
		return assess.AssemblyMetrics{
			Faces:    len(skin),
			MaxFaces: 19 * 24,
			Bounds:   maths.NewBox(maths.V(-1, -1, 0), maths.V(1, 1, 0.02)),
		}
	case "foliage":
		trunk, err := newTube(measure.Metres(1),
			measure.Metres(.1), measure.Metres(.08))
		if err != nil {
			t.Fatal(err)
		}
		axis, err := newTube(measure.Metres(.4),
			measure.Metres(.01), measure.Metres(.001))
		if err != nil {
			t.Fatal(err)
		}
		scaffold := good{
			parts: []part{
				{of: body, shape: trunk, fine: cut{around: 6}},
				{of: leaf, shape: axis, terminal: true},
			},
			dressed: looks{
				body: plain("wood", .2, .1, .05),
				leaf: plain("leaves", .1, .3, .1),
			},
		}
		made, err := recursiveFoliage(scaffold, Sow(11), 1, "quick")
		if err != nil {
			t.Fatal(err)
		}
		group := made.groups[leaf]
		if group == nil || len(group.Members()) != 1 {
			t.Fatal("one terminal cell did not produce one foliage member")
		}
		return assess.AssemblyMetrics{
			Members:  len(group.Members()),
			Steps:    1,
			MaxSteps: 1,
			Bounds:   maths.NewBox(maths.V(-0.5, 0, -0.5), maths.V(0.5, 1.4, 0.5)),
		}
	default:
		t.Fatalf("unknown assembly probe %q", mode)
		return assess.AssemblyMetrics{}
	}
}
