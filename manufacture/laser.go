package manufacture

import (
	"errors"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/slayer/emit"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies"
	"github.com/janearc/slayer/scene/thing"
)

// beamFalloff is how far down the beam's Gaussian profile its box reaches:
// the light at the box's edge is a thousandth of the light at the centre.
const beamFalloff = 1000.0 // picked: porter's pick, for Jane's review

// beamEdge is how many widths out from the axis the profile has fallen to
// a thousandth, from its intensity of exp(-2 r^2 / w^2).
var beamEdge = math.Sqrt(math.Log(beamFalloff) / 2)

// errLaser is the refusal of a beam with no reach, no waist or no finite
// spread, whose box cannot be said.
var errLaser = errors.New("manufacture: a laser needs a reach and a " +
	"waist above nothing, and a finite spread")

// Laser is a launch: a beam of light from a place, toward a direction, of a
// spectrum and strength, with its waist, reach and spread. It is an object
// of the manufactory that makes no mesh: it lights a world.
type Laser struct {
	// Point is where the beam starts, which way it goes and what it
	// carries, at the moment the scene is staged.
	Point emit.Lit
	// Radius is the beam's waist, Reach how far it goes and Divergence its
	// half-angle.
	Radius, Reach measure.Length
	Divergence    measure.Angle
}

// extent is the box of the beam out to where its profile has fallen to a
// thousandth: its axis for its whole reach, widened by that many widths of
// the beam at its far end, which is the widest it is.
func (laser Laser) extent(from seed) (maths.Box, error) {
	return laser.Extent()
}

// Extent is the beam's box, in the frame its place is given in.
func (laser Laser) Extent() (maths.Box, error) {
	reach := laser.Reach.InMetres()
	width := laser.Radius.InMetres() +
		reach*math.Tan(laser.Divergence.InRadians())
	if !(reach > 0 && width > 0) || math.IsInf(width, 0) {
		return maths.Box{}, errLaser
	}
	end := laser.Point.At.Add(laser.Point.Toward.Unit().Scale(reach))
	return maths.SegmentBox(laser.Point.At, end, beamEdge*width), nil
}

// seen is how an eye sees the beam's box.
func (laser Laser) seen(from seed, at maths.Subspace,
	by strategies.Eye) (strategies.Seen, error) {
	if err := by.Check(); err != nil {
		return strategies.Seen{}, err
	}
	box, err := laser.Extent()
	if err != nil {
		return strategies.Seen{}, err
	}
	return by.Cover(transformed(box, at)), nil
}

// Staged adds the beam to a world as a lamp, as a set's laser has always
// been added: one lamp, at the end of the lamps there are.
func (laser Laser) Staged(world *thing.World) error {
	beam, err := emit.NewBeam(laser.Point, laser.Radius, laser.Reach,
		laser.Divergence)
	if err != nil {
		return err
	}
	world.Lamp(beam)
	return nil
}
