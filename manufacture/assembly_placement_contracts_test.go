// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestFireLightQuadratureAcceptsBothDocumentedEndpoints
//
//	tests: Burn, burner.Place
//	behaviour: a fire of 3 or 8 light cells is placed with volumes and lamps
//	ft:id=manufacture.assembly_placement_contracts.fire_light_quadrature_accepts_both_documented_endpoints
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestFireLightQuadratureAcceptsBothDocumentedEndpoints(t *testing.T) {
	for _, cells := range []int{3, 8} {
		spec := burnerFixture()
		spec.LightCells = cells
		made, err := Burn(spec)
		if err != nil {
			t.Fatalf("%d cells refused: %v", cells, err)
		}
		volumes, lamps, err := made.Place(maths.Subspace{}, 1, 0)
		if err != nil || len(volumes) == 0 || len(lamps) == 0 {
			t.Fatalf("%d cells lost fire or lighting: volumes %d lamps %d error %v", cells, len(volumes), len(lamps), err)
		}
	}
}

// TestFirePlacementRejectsPositiveHandedButNonorthonormalBases
//
//	tests: Burn, burner.Place
//	behaviour: a fire placed on a stretched, skewed or mirrored basis is refused with nothing returned
//	ft:id=manufacture.assembly_placement_contracts.fire_placement_rejects_positive_handed_but_nonorthonormal_bases
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestFirePlacementRejectsPositiveHandedButNonorthonormalBases(t *testing.T) {
	made, err := Burn(burnerFixture())
	if err != nil {
		t.Fatal(err)
	}
	for _, basis := range []maths.Orientation{
		{X: maths.XAxis.Scale(2), Y: maths.YAxis, Z: maths.ZAxis},
		{X: maths.XAxis, Y: maths.YAxis.Scale(2), Z: maths.ZAxis},
		{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis.Scale(2)},
		{X: maths.XAxis, Y: maths.XAxis.Add(maths.YAxis).Unit(), Z: maths.ZAxis},
		{X: maths.XAxis, Y: maths.YAxis, Z: maths.XAxis.Add(maths.ZAxis).Unit()},
		{X: maths.XAxis, Y: maths.YAxis, Z: maths.YAxis.Add(maths.ZAxis).Unit()},
		{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis.Neg()},
	} {
		volumes, lamps, err := made.Place(maths.Subspace{Orientation: basis}, 1, 0)
		if err == nil || !strings.Contains(err.Error(), "invalid fire placement") || volumes != nil || lamps != nil {
			t.Fatalf("invalid basis returned partial fire: basis %v volumes %d lamps %d error %v", basis, len(volumes), len(lamps), err)
		}
	}
}

// TestFirePlacementHoldsEachOrthogonalityBoundary
//
//	tests: Burn, burner.Place
//	behaviour: basis axes may be off square by just under 1e-9 and no more
//	ft:id=manufacture.assembly_placement_contracts.fire_placement_holds_each_orthogonality_boundary
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestFirePlacementHoldsEachOrthogonalityBoundary(t *testing.T) {
	made, err := Burn(burnerFixture())
	if err != nil {
		t.Fatal(err)
	}
	for _, delta := range []float64{math.Nextafter(1e-9, 0), 1e-9, math.Nextafter(1e-9, math.Inf(1))} {
		for axis := range 3 {
			basis := maths.Orientation{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis}
			switch axis {
			case 0:
				basis.Y.X = delta
			case 1:
				basis.Z.X = delta
			case 2:
				basis.Z.Y = delta
			}
			_, _, err := made.Place(maths.Subspace{Orientation: basis}, 1, 0)
			if (err == nil) != (delta < 1e-9) {
				t.Fatalf("dot pair %d at %.18g: %v", axis, delta, err)
			}
		}
	}
}
