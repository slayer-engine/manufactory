package manufacture

import (
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// NewSphere makes a solid sphere with the given material and motion.
// The set reader checks the radius before staging calls this constructor.
func NewSphere(radius float64, material *thing.Material, motion thing.Motion) thing.Thing {
	return thing.Thing{
		Shape: shape.Sphere{Radius: radius}, Material: material, Motion: motion,
	}
}
