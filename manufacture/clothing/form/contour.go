package form

import (
	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// grain is the side of a cell the form's skin is found in, in metres.
const grain = .007

// contour is the skin where a field is nought.
func contour(field func(maths.Vec) float64, box maths.Box) ([]maths.Vec, [][3]int) {
	return solid.Contour(func(x, y float64) solid.Column {
		return func(z float64) float64 { return field(maths.V(x, y, z)) }
	}, box, grain)
}
