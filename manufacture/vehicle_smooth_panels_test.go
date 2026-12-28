// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import "testing"

// backingUnder is the finish of the shell under a small plated dome.
func backingUnder(t *testing.T, role slot) slot {
	t.Helper()
	spec := vehiclePartSpec{Panels: &vehiclePanels{Along: 1, Around: 4},
		Sections: [][]float64{{0, .1, 0, .2}, {1, .5, 0, .8}, {2, .1, 0, .2}}}
	build := &showcaseBuild{}
	build.plates(role, bodySheet(spec), spec.Panels, len(spec.Sections))
	var found []slot
	for _, one := range build.object.parts {
		if one.of != role {
			found = append(found, one.of)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d shells of another finish, want 1", len(found))
	}
	return found[0]
}

// TestGlassPlatesLieOnADarkGasket
//
//	tests: showcaseBuild.plates
//	behaviour: the shell seen through glass plates is dark, not paint
//	ft:id=manufacture.vehicle.glass_plates_lie_on_a_dark_gasket
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestGlassPlatesLieOnADarkGasket(t *testing.T) {
	if got := backingUnder(t, showcaseGlass); got != showcaseDark {
		t.Fatalf("backing is finish %v, want dark %v", got, showcaseDark)
	}
}

// TestPaintedPlatesKeepAPaintedSeam
//
//	tests: showcaseBuild.plates
//	behaviour: only glass takes the gasket; trim keeps the trim's seam
//	anti-test of: TestGlassPlatesLieOnADarkGasket
//	ft:id=manufacture.vehicle.painted_plates_keep_a_painted_seam
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-22
func TestPaintedPlatesKeepAPaintedSeam(t *testing.T) {
	if got := backingUnder(t, showcaseAccent); got != showcaseTrimSeam {
		t.Fatalf("backing is finish %v, want %v", got, showcaseTrimSeam)
	}
}
