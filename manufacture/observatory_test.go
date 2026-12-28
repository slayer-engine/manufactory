// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
)

func opticalSpec() Optical {
	return Optical{Diameter: measure.Metres(24), Aperture: measure.Metres(8),
		Opening: measure.Degrees(35), Azimuth: measure.Degrees(180),
		Altitude: measure.Degrees(55), Segmented: true}
}

// TestObservatoryMakesValidMeshesAtEveryComplexity
//
//	tests: Observatory, MakeWithComplexity, good.Things, good.Bounds
//	behaviour: an observatory meshes in three materials, 16.56 high, at every detail
//	ft:id=manufacture.observatory.observatory_makes_valid_meshes_at_every_complexity
//	ft:role=correctness
//	ft:inputs=seeded-rng
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestObservatoryMakesValidMeshesAtEveryComplexity(t *testing.T) {
	row, err := Observatory(opticalSpec())
	if err != nil {
		t.Fatal(err)
	}
	for _, detail := range Complexities() {
		made, err := MakeWithComplexity(row, Sow(5), detail)
		if err != nil {
			t.Fatal(err)
		}
		things, err := made.Things(maths.Subspace{})
		if err != nil {
			t.Fatalf("%s: %v", detail, err)
		}
		if len(things) != 3 {
			t.Errorf("%s has %d materials", detail, len(things))
		}
		if !(math.Abs(made.Bounds().Max.Y-16.56) <= 1e-9) {
			t.Errorf("unexpected enclosure extent %v", made.Bounds())
		}
	}
}

// TestDomeHasAnOpenSlitAndAClosedShell
//
//	tests: domeShell.skin, surface.meshed
//	behaviour: a ray passes through the dome's slit and hits beside it, though the shell mesh is closed
//	ft:id=manufacture.observatory.dome_has_an_open_slit_and_a_closed_shell
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestDomeHasAnOpenSlitAndAClosedShell(t *testing.T) {
	shape := domeShell{radius: 12, thick: 0.3, opening: 35 * maths.Degree}
	skin := shape.skin(cut{around: 40})
	edges := map[[2]maths.Vec]int{}
	for _, face := range skin {
		for i := range 3 {
			edges[[2]maths.Vec{face[i], face[(i+1)%3]}]++
		}
	}
	for edge, count := range edges {
		if count != 1 || edges[[2]maths.Vec{edge[1], edge[0]}] != 1 {
			t.Fatalf("open or multiply joined shell edge: %v", edge)
		}
	}
	mesh, err := skin.meshed()
	if err != nil {
		t.Fatal(err)
	}
	// Along the middle of the slit no dome is hit; beside it the shell is.
	for _, test := range []struct {
		x   float64
		hit bool
	}{{0, false}, {6, true}} {
		ray := maths.Ray{At: maths.V(test.x, 4, -20), Dir: maths.V(0, 0, 1)}
		_, hit := mesh.Hit(ray, 0, 20)
		if hit != test.hit {
			t.Errorf("x=%v hit=%v", test.x, hit)
		}
	}
}

// TestObservatoryRejectsAnInstrumentLargerThanItsEnclosure
//
//	tests: Observatory
//	behaviour: an observatory with a 24 m aperture in its enclosure is refused
//	ft:id=manufacture.observatory.observatory_rejects_an_instrument_larger_than_its_enclosure
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestObservatoryRejectsAnInstrumentLargerThanItsEnclosure(t *testing.T) {
	spec := opticalSpec()
	spec.Aperture = measure.Metres(24)
	if _, err := Observatory(spec); err == nil {
		t.Error("accepted an oversized telescope")
	}
}
