// Package larder makes what a ship's larder and cellar are stocked with: food
// in glass, tins, crocks, kegs and lacquer boxes, their labels, the cradles
// that hold bottles in a seaway, and laid rope. Metres, y up, each thing
// standing on y nought with its front along plus z.
package larder

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// ErrLarder is something the larder cannot make. The error says what it takes.
var ErrLarder = errors.New("the larder cannot make this")

// Creases say how sharp a turn between two faces is before it is an edge.
const (
	// Round shades every turn as a curve.
	Round = -1.0
	// Edged keeps an edge where faces turn more than 45 degrees: its cosine.
	Edged = 0.7071
)

// Skin is a surface in the making. Paint is where each corner is on the
// thing's own chart, which its texture is asked at: round it, along it, and
// which piece it is.
type Skin struct {
	Corners, Paint []maths.Vec
	Faces          [][3]int
}

// Spot is a place on a surface by two shares, round it and along it.
type Spot func(u, v float64) maths.Vec

// Wrap adds a closed piece: rows of corners round it, one after another. The
// first and last rows are points, unless it is looped, as a ring is.
func (skin *Skin) Wrap(rows, round int, looped bool, piece float64, at Spot) {
	first, faces := len(skin.Corners), len(skin.Faces)
	for i := range rows + 1 {
		v := float64(i) / float64(rows)
		along := v
		if looped {
			along = float64(i%rows) / float64(rows)
		}
		for k := range round + 1 {
			around := float64(k%round) / float64(round)
			if !looped && i%rows == 0 {
				around = 0 // all of an end is one place
			}
			skin.Corners = append(skin.Corners, at(around, along))
			skin.Paint = append(skin.Paint,
				maths.V(float64(k)/float64(round), v, piece))
		}
	}
	skin.Grid(first, rows, round)
	if geometry.SignedVolume6(skin.Corners, skin.Faces[faces:]) < 0 {
		geometry.ReverseFaces(skin.Faces[faces:])
	}
}

// Sheet adds an open grid of corners. It faces the side from which u runs to
// the right as v goes up.
func (skin *Skin) Sheet(rows, across int, at, paint Spot) {
	first := len(skin.Corners)
	for i := range rows + 1 {
		for k := range across + 1 {
			u, v := float64(k)/float64(across), float64(i)/float64(rows)
			skin.Corners = append(skin.Corners, at(u, v))
			skin.Paint = append(skin.Paint, paint(u, v))
		}
	}
	skin.Grid(first, rows, across)
}

// Grid joins rows of corners already there, from a first one on. A face with
// two corners in one place, as at a point, is left out.
func (skin *Skin) Grid(first, rows, across int) {
	for i := range rows {
		for k := range across {
			a := first + i*(across+1) + k
			c := a + across + 1
			for _, face := range [][3]int{{a, a + 1, c}, {a + 1, c + 1, c}} {
				if !skin.pinched(face) {
					skin.Faces = append(skin.Faces, face)
				}
			}
		}
	}
}

// pinched is whether two of a face's corners are one place. Its area will not
// say: a product that is fused leaves a hair of it.
func (skin *Skin) pinched(face [3]int) bool {
	a, b, c := skin.Corners[face[0]], skin.Corners[face[1]],
		skin.Corners[face[2]]
	return a == b || b == c || c == a
}

// across is square to a face, twice its area long.
func (skin *Skin) across(face [3]int) maths.Vec {
	a := skin.Corners[face[0]]
	return skin.Corners[face[1]].Sub(a).Cross(skin.Corners[face[2]].Sub(a))
}

// Mesh is the skin shaded as curved but where it turns past a crease. A mesh
// given no normals is flat, which makes fruit look whittled.
func (skin *Skin) Mesh(crease float64) (*mesh.Mesh, error) {
	if len(skin.Faces) == 0 {
		return nil, fmt.Errorf("%w: a skin with no faces", ErrLarder)
	}
	ways := make([]maths.Vec, len(skin.Faces))
	meeting := make(map[maths.Vec][]int, len(skin.Corners))
	for i, face := range skin.Faces {
		ways[i] = skin.across(face)
		for _, corner := range face {
			at := skin.Corners[corner]
			meeting[at] = append(meeting[at], i)
		}
	}
	type shaded struct {
		corner int
		way    maths.Vec
	}
	kept := make(map[shaded]int, len(skin.Corners))
	var corners, paint, normals []maths.Vec
	faces := make([][3]int, len(skin.Faces))
	for i, face := range skin.Faces {
		for side, corner := range face {
			at := skin.Corners[corner]
			key := shaded{corner, blended(ways, meeting[at], i, crease)}
			place, known := kept[key]
			if !known {
				place = len(corners)
				kept[key] = place
				corners = append(corners, at)
				if len(skin.Paint) > 0 {
					paint = append(paint, skin.Paint[corner])
				}
				normals = append(normals, key.way)
			}
			faces[i][side] = place
		}
	}
	if len(paint) == 0 {
		return mesh.New(corners, faces, normals, true)
	}
	return mesh.NewWithRestPoints(corners, paint, faces, normals, true)
}

// blended is the way a face's corner looks: the sum of the faces that meet
// there and turn from it by less than a crease.
func blended(ways []maths.Vec, meeting []int, own int,
	crease float64) maths.Vec {
	var sum maths.Vec
	for _, other := range meeting {
		if crease <= Round ||
			ways[own].Dot(ways[other]) >=
				crease*ways[own].Len()*ways[other].Len() {
			sum = sum.Add(ways[other])
		}
	}
	if sum == (maths.Vec{}) {
		return ways[own]
	}
	return sum
}

// Cord adds a round line through places, both ends closed. The wander says
// how far its surface is from its middle, as a share, at an angle round it
// and a distance along it; nil is plain.
func (skin *Skin) Cord(places []maths.Vec, radius float64, round int,
	piece float64, wander func(angle, along float64) float64) {
	frames := carried(places)
	last := len(places) - 1
	rows := last + 2 // a point past each end closes it
	skin.Wrap(rows, round, false, piece, func(u, v float64) maths.Vec {
		row := int(math.Round(v*float64(rows))) - 1
		if row < 0 || row > last {
			return places[min(max(row, 0), last)]
		}
		angle, out := fullTurn*u, radius
		if wander != nil {
			out *= wander(angle, frames[row].along)
		}
		return places[row].Add(frames[row].side.Scale(out * math.Cos(angle))).
			Add(frames[row].up.Scale(out * math.Sin(angle)))
	})
}

// fullTurn is one turn, in radians.
const fullTurn = 2 * math.Pi

// carriedFrame is which way is out at a place on a line.
type carriedFrame struct {
	ahead, side, up maths.Vec
	along           float64
}

// carried takes a frame along a line without letting it spin.
func carried(places []maths.Vec) []carriedFrame {
	frames := make([]carriedFrame, len(places))
	last := len(places) - 1
	for i := range places {
		way := places[min(i+1, last)].Sub(places[max(i-1, 0)]).Unit()
		side := maths.V(0, 1, 0)
		if i > 0 {
			side = frames[i-1].side
			frames[i].along = frames[i-1].along +
				places[i].Sub(places[i-1]).Len()
		} else if math.Abs(way.Y) > .9 {
			side = maths.V(1, 0, 0)
		}
		side = side.Sub(way.Scale(side.Dot(way))).Unit()
		frames[i].ahead, frames[i].side, frames[i].up = way, side,
			way.Cross(side)
	}
	return frames
}
