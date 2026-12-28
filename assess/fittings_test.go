// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assess_test

import (
	"context"
	"testing"

	"github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// placedWarp is a warp solid under a path, at the middle of its own space.
func placedWarp(t *testing.T, path string, solid warp.Solid, err error) sassess.PartRef {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	return sassess.PartRef{Path: path, Bounds: solid.Bounds(),
		Value: warp.PlacedPart{Path: path, Solid: solid, Space: maths.Local()}}
}

// plug is a rod along z.
func plug(t *testing.T, path string, radius, from, to float64) sassess.PartRef {
	solid, err := warp.NewTube(warp.TubeSpec{Start: maths.V(0, 0, from),
		End: maths.V(0, 0, to), Up: maths.Up, StartRadius: radius,
		Ends: warp.ClosedEnds})
	return placedWarp(t, path, solid, err)
}

// plank is a flat bar with corners as sharp as asked, long along x.
func plank(t *testing.T, path string, long, up, corner float64) sassess.PartRef {
	t.Helper()
	run := maths.V(long, 0, 0)
	curve, err := warp.NewCurve([]warp.Knot{
		{Point: maths.V(-long/2, up, 0), Tangent: run},
		{Point: maths.V(long/2, up, 0), Tangent: run}}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	solid, err := warp.NewProfileSweep(warp.ProfileSweepSpec{Curve: curve,
		StartProfile: warp.RoundedRect{HalfWidth: .10, HalfHeight: .05,
			CornerRadius: corner}})
	return placedWarp(t, path, solid, err)
}

// warpCodes is how often the vehicle suite gives each code for some parts.
func warpCodes(t *testing.T, parts ...sassess.PartRef) map[string]int {
	t.Helper()
	subject, err := assess.SubjectFromParts("car", parts)
	if err != nil {
		t.Fatal(err)
	}
	suite, err := assess.VehicleCoachworkSuite(assess.VehicleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	report, err := suite.Assess(context.Background(), subject)
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]int{}
	for _, finding := range report.Findings() {
		codes[finding.Code]++
	}
	return codes
}

// TestSheetMetalIsAskedForItsEdgesAndSeams
//
//	tests: VehicleCoachworkSuite
//	behaviour: two long sharp panels let into each other are found
//	ft:id=assess.fittings.sheet_metal_is_asked_for_its_edges_and_seams
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestSheetMetalIsAskedForItsEdgesAndSeams(t *testing.T) {
	codes := warpCodes(t, plank(t, "door/skin#0", 1.2, 0, .001),
		plank(t, "sill/skin#1", 1.2, .06, .001))
	if codes["warp.sharp-exterior-edge"] != 2 || codes["warp.seam-overlap"] != 1 {
		t.Errorf("two sharp panels that overlap: got %v", codes)
	}
}

// TestALampIsNotAskedForItsEdgesAndSeams
//
//	tests: VehicleCoachworkSuite
//	behaviour: the rings of a lamp, and a stalk let into a panel, are quiet
//	ft:id=assess.fittings.a_lamp_is_not_asked_for_its_edges_and_seams
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-23
func TestALampIsNotAskedForItsEdgesAndSeams(t *testing.T) {
	codes := warpCodes(t, plug(t, "lamp/back#0", .07, -.06, -.04),
		plug(t, "lamp/lens#1", .06, -.05, -.01),
		plug(t, "mirror/stalk#2", .012, -.3, .3),
		plank(t, "door/skin#3", 1.2, 0, .02))
	if codes["warp.sharp-exterior-edge"] > 1 || codes["warp.seam-overlap"] != 0 {
		t.Errorf("a lamp and a stalk: got %v", codes)
	}
}
