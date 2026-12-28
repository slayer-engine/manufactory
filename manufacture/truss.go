package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// An open truss is the one shape behind a spacecraft's booms, masts and
// braced frames. Longerons run its whole length and carry the bending.
// Battens hold them apart in a frame at each station. Diagonals take the
// shear across each face of each bay.
//
// A coilable mast, as Voyager's magnetometer boom is, has three longerons
// and two thin tensioned cables crossed in every face; it stows as a coil
// in a canister at its root. A welded or bonded frame has stiff diagonal
// tubes instead, one a face, turning about bay by bay.
//
// We leave the real thing in two places. Real joints are hinged fittings
// and pins; here each is one round collar. Members are drawn thicker than
// life where life would not be seen at all.

// jointGirth is a joint collar's radius as a multiple of the longeron's:
// enough to take in every member that ends there. Picked by eye.
const jointGirth = 1.8

// jointReach is half a joint collar's length, in longeron radii, along the
// truss. Picked by eye.
const jointReach = 1.5

// braceSetback is how far a diagonal stops short of the longeron's axis,
// in longeron radii. A batten stops one radius short. The two differ so
// that no two members end on the same point inside a joint.
const braceSetback = 1.2

// An openTruss is a truss to be built: where its axis runs, where its
// longerons stand about it, and what it is made of.
type openTruss struct {
	// from and to are the ends of the axis.
	from, to maths.Vec
	// corners are where the longerons stand, each as an offset from the
	// axis, in order round it. Three make a triangle, four a box.
	corners []maths.Vec
	// bays is how many lengths the battens divide it into.
	bays int
	// longeron, batten and diagonal are the members' radii.
	longeron, batten, diagonal float64
	// crossed asks for two diagonals a face, as tensioned cables are;
	// without it there is one, turning about bay by bay.
	crossed bool
	// around is the sides of each member; nought keeps the assembly's.
	around int
	// rails, braces and joints are what each kind of part wears.
	rails, braces, joints slot
}

// openTruss builds a truss. One with no bay, or with fewer than three
// longerons, is refused.
func (assembly *instrumentAssembly) openTruss(truss openTruss) {
	if truss.bays < 1 || len(truss.corners) < triangleCorners {
		assembly.trouble = fmt.Errorf("manufacture: a truss of %d bays on "+
			"%d longerons: %w", truss.bays, len(truss.corners), errGood)
		return
	}
	fine := assembly.fine
	if truss.around > 0 {
		assembly.fine.around = truss.around
	}
	assembly.longerons(truss)
	assembly.battens(truss)
	assembly.diagonals(truss)
	assembly.fine = fine
}

// station is where a longeron stands at a station, counted from the root.
func (truss openTruss) station(station, corner int) maths.Vec {
	share := float64(station) / float64(truss.bays)
	along := truss.to.Sub(truss.from).Scale(share)
	around := truss.corners[corner%len(truss.corners)]
	return truss.from.Add(along).Add(around)
}

// longerons lays the longerons and the joint collar at every station.
func (assembly *instrumentAssembly) longerons(truss openTruss) {
	run := truss.to.Sub(truss.from).Unit()
	reach := run.Scale(truss.longeron * jointReach)
	for corner := range truss.corners {
		assembly.rod(truss.station(0, corner),
			truss.station(truss.bays, corner), truss.longeron, truss.rails)
		for station := range truss.bays + 1 {
			at := truss.station(station, corner)
			assembly.rod(at.Sub(reach), at.Add(reach),
				truss.longeron*jointGirth, truss.joints)
		}
	}
}

// battens frames every station, joint to joint round the truss.
func (assembly *instrumentAssembly) battens(truss openTruss) {
	for station := range truss.bays + 1 {
		for corner := range truss.corners {
			assembly.member(truss.station(station, corner),
				truss.station(station, corner+1), truss.longeron,
				truss.batten, truss.rails)
		}
	}
}

// diagonals braces every face of every bay.
func (assembly *instrumentAssembly) diagonals(truss openTruss) {
	setback := truss.longeron * braceSetback
	for bay := range truss.bays {
		for face := range truss.corners {
			near, next := face, face+1
			if (bay+face)%2 == 1 {
				near, next = next, near
			}
			assembly.member(truss.station(bay, near),
				truss.station(bay+1, next), setback,
				truss.diagonal, truss.braces)
			if truss.crossed {
				assembly.member(truss.station(bay, next),
					truss.station(bay+1, near), setback,
					truss.diagonal, truss.braces)
			}
		}
	}
}

// member is a rod from one point toward another, stopping a setback short
// of each, inside the joints that stand there.
func (assembly *instrumentAssembly) member(from, to maths.Vec,
	setback, radius float64, material slot,
) {
	short := to.Sub(from).Unit().Scale(setback)
	assembly.rod(from.Add(short), to.Sub(short), radius, material)
}

// triangleSection is the corners of a three-longeron mast of a radius
// about an axis that runs as run does, with one longeron uppermost. The
// run must not be upright.
func triangleSection(run maths.Vec, radius float64) []maths.Vec {
	side := run.Cross(maths.Up).Unit()
	up := side.Cross(run).Unit()
	corners := make([]maths.Vec, triangleCorners)
	for corner := range corners {
		turn := fullTurn * float64(corner) / triangleCorners
		corners[corner] = up.Scale(radius * math.Cos(turn)).
			Add(side.Scale(radius * math.Sin(turn)))
	}
	return corners
}

// boxSection is the corners of a four-longeron truss: across and up are
// the half widths, as offsets along the two ways square to its axis.
func boxSection(across, up maths.Vec) []maths.Vec {
	return []maths.Vec{
		across.Add(up).Scale(-1), across.Sub(up),
		across.Add(up), up.Sub(across),
	}
}
