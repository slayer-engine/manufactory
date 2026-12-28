//ninja:vow dojo this checks the private cap construction at its axis
// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	_ "embed"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/scrith/maths"
)

//go:embed testdata/slit-cylinder.yaml
var slitCylinderRaw []byte

// TestGroundObservatorySlitCylinderStaysClosedAtItsAxis
//
//	tests: slitCylinder.skin, surface.meshed, surface.placed
//	behaviour: a slit cylinder meshes at each inner radius and side count, closed once lifted
//	ft:id=manufacture.slit_cylinder.ground_observatory_slit_cylinder_stays_closed_at_its_axis
//	ft:role=correctness
//	ft:inputs=fixture:yaml
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-11-09
func TestGroundObservatorySlitCylinderStaysClosedAtItsAxis(test *testing.T) {
	var data struct {
		Outer, Height, Opening, Lift float64
		Inners                       []float64
		Sides                        []int
	}
	if err := yamlfile.Read("slit-cylinder.yaml", slitCylinderRaw,
		&data); err != nil {
		test.Fatal(err)
	}
	for _, inner := range data.Inners {
		shape := slitCylinder{outer: data.Outer, inner: inner,
			height: data.Height, opening: data.Opening * maths.Degree}
		for _, sides := range data.Sides {
			skin := shape.skin(cut{around: sides})
			if _, err := skin.meshed(); err != nil {
				test.Fatal("cap is not a valid mesh", inner, sides, err)
			}
			pose := maths.NewSubspace(maths.YAxis.Scale(data.Lift),
				maths.Identity, spaceOne)
			polygon, err := skin.placed(pose).meshed()
			if err != nil || !polygon.Closed() {
				test.Fatal("translated cap is not closed", inner, sides, err)
			}
		}
	}
}
