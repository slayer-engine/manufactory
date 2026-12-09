package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufactory/manufacture/geometry"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/mesh"
)

// The mosasaur skin is built in parts. A lofted part is a stack of rings
// laid along an axis, each ring a superellipse with its own dorsal
// height, ventral depth and half-width. A planform part is a thin solid
// grown from a flat outline.
//
// Neither copies an earlier animal's skin: the older implicit field,
// the feedback skins and their section tables are not read by this
// file. The rig that poses the skin is the older model's, called
// through its exported landmark function.

// The numbers a cross-section key carries, in order.
const (
	// skinKeyCentre is the height of the section's centre above the axis.
	skinKeyCentre = iota
	// skinKeyUp is the dorsal half-height above the section's centre.
	skinKeyUp
	// skinKeyDown is the ventral half-height below the section's centre.
	skinKeyDown
	// skinKeyHalf is the lateral half-width.
	skinKeyHalf
	// skinKeyPower is the superellipse exponent: 2 is an ellipse, more
	// is squarer.
	skinKeyPower
	// skinFields is how many numbers a key carries.
	skinFields
)

// skinKey is a cross-section at one place along an axis, in metres.
type skinKey struct {
	at     float64
	values [skinFields]float64
}

// skinSample is what a displacement function is told about a surface
// point: where it is before displacement, which way is out, how far
// along the axis it lies, and how far round the ring it is measured from
// the ventral midline, in metres.
type skinSample struct {
	point  maths.Vec
	out    maths.Vec
	along  float64
	around float64
}

// skinSolid is a surface in rest space, before any pose.
type skinSolid struct {
	points  []maths.Vec
	faces   [][3]int
	normals []maths.Vec
}

// skinFrame places a part built in its own coordinates: a local point
// (a, b, c) lands at origin + a*ex + b*ey + c*ez.
type skinFrame struct {
	origin, ex, ey, ez maths.Vec
}

// at is the place of a local point.
func (frame skinFrame) at(local maths.Vec) maths.Vec {
	return frame.origin.Add(frame.ex.Scale(local.X)).
		Add(frame.ey.Scale(local.Y)).Add(frame.ez.Scale(local.Z))
}

// skinHermite is the cubic through two values with two slopes, at t.
func skinHermite(first, second, slopeFirst, slopeSecond, t float64) float64 {
	squared, cubed := t*t, t*t*t
	return (2*cubed-3*squared+1)*first + (cubed-2*squared+t)*slopeFirst +
		(-2*cubed+3*squared)*second + (cubed-squared)*slopeSecond
}

// skinSlope is the slope of one field at key i, from its neighbours.
func skinSlope(keys []skinKey, i, field int) float64 {
	low, high := max(i-1, 0), min(i+1, len(keys)-1)
	return (keys[high].values[field] - keys[low].values[field]) /
		(keys[high].at - keys[low].at)
}

// skinBlend is the section between keys at a place along the axis: a
// smooth cubic through each field, flat beyond the first and last key.
// Keys must run in increasing place.
func skinBlend(keys []skinKey, at float64) [skinFields]float64 {
	last := len(keys) - 1
	if at <= keys[0].at {
		return keys[0].values
	}
	if at >= keys[last].at {
		return keys[last].values
	}
	i := 0
	for keys[i+1].at < at {
		i++
	}
	width := keys[i+1].at - keys[i].at
	t := (at - keys[i].at) / width
	var out [skinFields]float64
	for field := range out {
		out[field] = skinHermite(keys[i].values[field],
			keys[i+1].values[field], skinSlope(keys, i, field)*width,
			skinSlope(keys, i+1, field)*width, t)
	}
	return out
}

// skinRing is the offset (height, lateral) at an angle round a section.
// Angle zero is the right flank, a quarter turn is the back.
func skinRing(section [skinFields]float64, turn float64) (float64, float64) {
	cosine, sine := math.Cos(turn), math.Sin(turn)
	exponent := 2 / section[skinKeyPower]
	lateral := section[skinKeyHalf] *
		math.Copysign(math.Pow(math.Abs(cosine), exponent), cosine)
	reach := section[skinKeyUp]
	if sine < 0 {
		reach = section[skinKeyDown]
	}
	height := section[skinKeyCentre] +
		reach*math.Copysign(math.Pow(math.Abs(sine), exponent), sine)
	return height, lateral
}

// skinLoft describes one lofted part. Its axis is local x.
type skinLoft struct {
	// keys are the cross-sections, in increasing place.
	keys []skinKey
	// stops are the places of the rings, in order, either way along x.
	stops []float64
	// sides is how many points go round a ring; a patch has one more
	// column than sides.
	sides int
	// ends are the two places the closed part ends, where a cap closes it.
	ends [2]float64
	// round is how far from each end the rings shrink, so the end is a
	// rounded cap and not a flat disc.
	round [2]float64
	// patch makes an open sheet over a part of the ring, between turns,
	// with no caps and no rounding.
	patch bool
	// turns are the first and last angle of a patch.
	turns [2]float64
	// inset pulls the whole surface in by this many metres.
	inset float64
	// displace is how far to move a point along its outward direction.
	displace func(skinSample) float64
}

// skinStops is count rings spread evenly through a span, each in the
// middle of its share, so that neither end of the span is a ring.
func skinStops(from, to, step float64) []float64 {
	count := max(2, int(math.Ceil(math.Abs(to-from)/step)))
	stops := make([]float64, count)
	for i := range stops {
		stops[i] = from + (to-from)*(float64(i)+.5)/float64(count)
	}
	return stops
}

// skinStopsBetween is rings spread evenly with a ring on each end.
func skinStopsBetween(from, to, step float64) []float64 {
	count := max(2, int(math.Ceil(math.Abs(to-from)/step))+1)
	stops := make([]float64, count)
	for i := range stops {
		stops[i] = from + (to-from)*float64(i)/float64(count-1)
	}
	return stops
}

// shrink is the share of a section kept at a place: one, except within
// the rounding length of an end, where it follows a quarter ellipse.
func (loft skinLoft) shrink(at float64) float64 {
	if loft.patch {
		return 1
	}
	share := 1.
	for end := range loft.ends {
		reach := loft.round[end]
		near := math.Abs(at - loft.ends[end])
		if reach > 0 && near < reach {
			gap := 1 - near/reach
			share = math.Min(share, math.Sqrt(math.Max(1-gap*gap, 1e-4)))
		}
	}
	return share
}

// turnAt is the angle of column j.
func (loft skinLoft) turnAt(column int) float64 {
	if loft.patch {
		share := float64(column) / float64(loft.sides)
		return loft.turns[0] + (loft.turns[1]-loft.turns[0])*share
	}
	return 2 * math.Pi * float64(column) / float64(loft.sides)
}

// vertex is the surface point of a ring at an angle, displaced.
func (loft skinLoft) vertex(at float64, section [skinFields]float64,
	share, turn float64) maths.Vec {
	scaled := section
	for _, field := range []int{skinKeyUp, skinKeyDown, skinKeyHalf} {
		scaled[field] *= share
	}
	height, lateral := skinRing(scaled, turn)
	base := maths.V(at, height, lateral)
	out := maths.V(0, height-scaled[skinKeyCentre], lateral)
	if out.Len() < 1e-12 {
		out = maths.V(0, 1, 0)
	}
	out = out.Unit()
	push := -loft.inset
	if loft.displace != nil {
		push += loft.displace(skinSample{point: base, out: out, along: at,
			around: skinAround(section, turn)})
	}
	return base.Add(out.Scale(push * share))
}

// skinAround is how far round a ring from the ventral midline an angle
// lies, in metres, from the ring's approximate perimeter.
func skinAround(section [skinFields]float64, turn float64) float64 {
	mean := (section[skinKeyUp] + section[skinKeyDown]) / 2
	perimeter := 2 * math.Pi * math.Sqrt((mean*mean+
		section[skinKeyHalf]*section[skinKeyHalf])/2)
	turned := math.Mod(turn+math.Pi/2+4*math.Pi, 2*math.Pi)
	return turned / (2 * math.Pi) * perimeter
}

// build makes the surface.
func (loft skinLoft) build() skinSolid {
	columns := loft.sides
	if loft.patch {
		columns++
	}
	var solid skinSolid
	for _, at := range loft.stops {
		section := skinBlend(loft.keys, at)
		share := loft.shrink(at)
		for column := 0; column < columns; column++ {
			solid.points = append(solid.points,
				loft.vertex(at, section, share, loft.turnAt(column)))
		}
	}
	index := func(ring, column int) int {
		return ring*columns + column%columns
	}
	flip := loft.patch && loft.stops[len(loft.stops)-1] < loft.stops[0]
	pairs := columns
	if loft.patch {
		pairs = columns - 1
	}
	for ring := 0; ring+1 < len(loft.stops); ring++ {
		for column := 0; column < pairs; column++ {
			a, b := index(ring, column), index(ring+1, column)
			c, d := index(ring, column+1), index(ring+1, column+1)
			if flip {
				b, c = c, b
				solid.faces = append(solid.faces, [3]int{a, b, c},
					[3]int{c, b, d})
				continue
			}
			solid.faces = append(solid.faces, [3]int{a, b, c},
				[3]int{b, d, c})
		}
	}
	if !loft.patch {
		loft.cap(&solid, columns)
	}
	return solid
}

// cap closes both ends of a ring stack with a fan to a centre point.
func (loft skinLoft) cap(solid *skinSolid, columns int) {
	last := len(loft.stops) - 1
	for end, ring := range []int{0, last} {
		section := skinBlend(loft.keys, loft.ends[end])
		centre := len(solid.points)
		solid.points = append(solid.points,
			maths.V(loft.ends[end], section[skinKeyCentre], 0))
		for column := 0; column < columns; column++ {
			a := ring*columns + column
			b := ring*columns + (column+1)%columns
			solid.faces = append(solid.faces, [3]int{centre, a, b})
		}
	}
}

// place moves a part built in local coordinates into a frame.
func (solid skinSolid) place(frame skinFrame) skinSolid {
	moved := skinSolid{points: make([]maths.Vec, len(solid.points)),
		faces: solid.faces}
	for i, point := range solid.points {
		moved.points[i] = frame.at(point)
	}
	return moved
}

// skinMerge is several parts as one surface of separate pieces.
func skinMerge(parts ...skinSolid) skinSolid {
	var whole skinSolid
	for _, part := range parts {
		offset := len(whole.points)
		whole.points = append(whole.points, part.points...)
		for _, face := range part.faces {
			whole.faces = append(whole.faces, [3]int{face[0] + offset,
				face[1] + offset, face[2] + offset})
		}
	}
	return whole
}

// mesh poses a surface through a binding and makes the traced mesh. A
// closed surface has its faces turned to face out first; the rest points
// are the unposed points, so surface paint follows the pose. A surface
// that is not smooth is shaded face by face, which shows relief finer
// than its vertex normals would keep.
func (solid skinSolid) mesh(bind func(maths.Vec) maths.Vec,
	closed, smooth bool) (*mesh.Mesh, error) {
	faces := append([][3]int(nil), solid.faces...)
	if closed {
		if err := orientBioformFaces(solid.points, faces); err != nil {
			return nil, err
		}
	}
	posed := make([]maths.Vec, len(solid.points))
	for i, point := range solid.points {
		posed[i] = bind(point)
	}
	if !smooth {
		return mesh.NewWithRestPoints(posed, solid.points, faces, nil, false)
	}
	normals := geometry.SmoothNormals(posed, faces)
	if solid.normals != nil {
		solid.sculptHeadNormals(posed, normals, bind)
	}
	return mesh.NewWithRestPoints(posed, solid.points, faces, normals, true)
}
