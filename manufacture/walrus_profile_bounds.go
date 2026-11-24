package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
)

// checkFieldGrid refuses a rig whose field would be cut at a mesher face.
// The mesher samples this exact lattice before skinning the result, so a
// negative boundary sample would produce an open, silently clipped hide.
// Checking mass centres also catches a flipper wholly outside the grid.
func (rig *walrusRig) checkFieldGrid(outline *walrusOutline, pose walrusPose) error {
	masses, err := rig.walrusMasses(outline)
	if err != nil {
		return err
	}
	field, err := rig.walrusField(outline, masses, pose != walrusSwimming)
	if err != nil {
		return err
	}
	point := func(i, j, k int) maths.Vec {
		return maths.V(-1.9+float64(i)*(3.8/walrusGridX)+.000137,
			-.75+float64(j)*(1.5/walrusGridY)+.000193,
			-1+float64(k)*(2.0/walrusGridZ)+.000233)
	}
	low, high := point(0, 0, 0), point(walrusGridX, walrusGridY, walrusGridZ)
	for _, mass := range masses {
		p := mass.centre
		if p.X < low.X || p.X > high.X || p.Z < low.Z || p.Z > high.Z || p.Y < low.Y || p.Y > high.Y {
			return fmt.Errorf("manufacture: walrus field mass lies outside its grid")
		}
	}
	check := func(i, j, k int) error {
		value := field(point(i, j, k))
		if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
			return fmt.Errorf("manufacture: walrus field reaches its grid boundary")
		}
		return nil
	}
	for j := 0; j <= walrusGridY; j++ {
		for k := 0; k <= walrusGridZ; k++ {
			if err := check(0, j, k); err != nil {
				return err
			}
			if err := check(walrusGridX, j, k); err != nil {
				return err
			}
		}
	}
	for i := 0; i <= walrusGridX; i++ {
		for k := 0; k <= walrusGridZ; k++ {
			if err := check(i, 0, k); err != nil {
				return err
			}
			if err := check(i, walrusGridY, k); err != nil {
				return err
			}
		}
		for j := 0; j <= walrusGridY; j++ {
			if err := check(i, j, 0); err != nil {
				return err
			}
			if err := check(i, j, walrusGridZ); err != nil {
				return err
			}
		}
	}
	return nil
}
