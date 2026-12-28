package weathering

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Painted is tongue-and-groove boarding under many coats of paint: a shadow
// in each groove, and the coats gone a little brown where lamps have been.
type Painted struct {
	Base          maths.Light
	Along, Across maths.Vec
	Board, Seam   float64
	Seed          uint64
}

// At is the paint at a place, seen from no distance.
func (coat Painted) At(point maths.Vec) maths.Light { return coat.Within(point, 0) }

// Within is the paint under a pixel footprint metres wide.
func (coat Painted) Within(point maths.Vec, footprint float64) maths.Light {
	across := point.Dot(coat.Across)/coat.Board + .5
	row := math.Floor(across)
	side := (.5 - math.Abs(across-row-.5)) * coat.Board
	groove := ease(coat.Seam, coat.Seam*.3, side) * ease(3*coat.Seam, .8*coat.Seam, footprint)
	stain := noise.Fractal(coat.Seed, point.X*1.4, point.Y*1.4, point.Z*1.4, 3)
	smoke := maths.RGB(coat.Base.R*.93, coat.Base.G*.86, coat.Base.B*.70)
	colour := mix(coat.Base, smoke, ease(-.2, .45, stain)).
		Scale(.97 + .06*noise.Hash2(coat.Seed, int64(row), 4))
	return colour.Scale(1 - .62*groove)
}
