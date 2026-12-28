package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A sail is let into a hull: its foot goes in through the plate, so that there
// is no gap round it. Where the hull is cut open under it, that foot would hang
// in the room as a closed box. Let in, it is cut off on the hull's own round.

// vehicleLetIn is a round hull along z that a part is let into. What of the part
// is inside it is not drawn.
type vehicleLetIn struct {
	// Middle is the hull's axis, x and y, in the vehicle's metres.
	Middle [2]float64 `yaml:"middle"`
	// Radius is where the part is cut: in the thickness of the hull's plate.
	Radius float64 `yaml:"radius"`
	// Way is a square way straight down through the part, for a hatch and its
	// ladder: its middle, x and z, and half its width.
	Way *[3]float64 `yaml:"way,omitempty"`
}

// check refuses a round that is none, and a way that is none.
func (hull *vehicleLetIn) check() error {
	if hull == nil {
		return nil
	}
	if !vehicleDims(hull.Radius) || !vehicleValues(hull.Middle[:], 10000) {
		return fmt.Errorf("let-in is a hull's middle, x and y, and its radius")
	}
	if way := hull.Way; way != nil &&
		(!vehicleDims(way[2]) || !vehicleValues(way[:2], 10000)) {
		return fmt.Errorf("a let-in's way is its middle, x and z, and half its width")
	}
	return nil
}

// besideWay are the flat pieces of one that are not in the way down: it is cut
// along each side of the square in turn, and what is left inside all four goes.
func (hull vehicleLetIn) besideWay(piece []cutCorner) [][]cutCorner {
	if hull.Way == nil {
		return [][]cutCorner{piece}
	}
	x, z, half := hull.Way[0], hull.Way[1], hull.Way[2]
	var beside [][]cutCorner
	for _, side := range []func(maths.Vec) float64{
		func(p maths.Vec) float64 { return p.X - x - half },
		func(p maths.Vec) float64 { return x - half - p.X },
		func(p maths.Vec) float64 { return p.Z - z - half },
		func(p maths.Vec) float64 { return z - half - p.Z },
	} {
		var out []cutCorner
		if out, piece = parted(piece, side); len(out) > 2 {
			beside = append(beside, out)
		}
	}
	return beside
}

// outside is a skin without what of it is in the hull, or in the way down. The
// frame puts the skin in the vehicle.
func (hull vehicleLetIn) outside(made bentSkin, frame maths.Subspace) bentSkin {
	var out bentSkin
	for i, one := range made.surface {
		piece := make([]cutCorner, len(one))
		for c := range one {
			piece[c] = cutCorner{frame.Out(one[c]),
				frame.Orientation.Out(made.corners[i][c])}
		}
		left, _ := parted(piece, func(p maths.Vec) float64 {
			return math.Hypot(p.X-hull.Middle[0], p.Y-hull.Middle[1]) -
				hull.Radius
		})
		for _, beside := range hull.besideWay(left) {
			out.fan(beside, frame)
		}
	}
	return out
}

// fan adds a flat piece with any number of corners, taken back into a frame.
func (made *bentSkin) fan(piece []cutCorner, frame maths.Subspace) {
	const least = 1e-12 // square metres; less is a line
	for i := 2; i < len(piece); i++ {
		corners := [3]cutCorner{piece[0], piece[i-1], piece[i]}
		var one face
		var normals [3]maths.Vec
		for c, at := range corners {
			one[c] = frame.In(at.at)
			normals[c] = frame.Orientation.In(at.normal).Unit()
		}
		if one[1].Sub(one[0]).Cross(one[2].Sub(one[0])).Len() <= least {
			continue
		}
		made.surface = append(made.surface, one)
		made.corners = append(made.corners, normals)
	}
}
