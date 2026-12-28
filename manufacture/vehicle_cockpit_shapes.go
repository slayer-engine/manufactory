package manufacture

import (
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// How finely the things in a cockpit are cut. A pilot's eye is under a metre
// from them.
const (
	cockpitCorner = 6 // steps round a quarter of a rounded corner
	// cockpitFine is the same of a corner too small to be seen as a curve,
	// under cockpitTiny metres: a push-button or a lamp. It is still shaded round.
	cockpitFine  = 4
	cockpitTiny  = .003
	cockpitRound = 32 // sides of a knob, a lever or a rail
	cockpitBend  = 8  // places between two points of a bent rod
)

// cockpitColour is a colour in linear light, as a recipe writes one.
type cockpitColour = [3]float64

// cockpitMatter is what a piece is made of: a finish, and a colour over it
// where the finish has not the right one.
type cockpitMatter struct {
	finish string
	colour *cockpitColour
}

// cockpitPiece is everything of one name and one matter.
type cockpitPiece struct {
	name   string
	matter cockpitMatter
	skin   bentSkin
}

// cockpitWork gathers a cockpit's pieces, in the vehicle's frame.
type cockpitWork struct {
	pieces []cockpitPiece
	at     map[string]int
	// stock are the instruments, each in its place.
	stock []cockpitStock
}

// cockpitStock is a made thing seated in the cockpit.
type cockpitStock struct {
	name  string
	kind  Kind
	frame maths.Subspace
}

// add puts a closed skin, in its own frame, with the piece of that name.
func (work *cockpitWork) add(name string, matter cockpitMatter,
	frame maths.Subspace, skin surface) {
	if geometry.Volume(skin) < 0 {
		for i := range skin {
			skin[i][1], skin[i][2] = skin[i][2], skin[i][1]
		}
	}
	corners := geometry.CreasedAt(skin, smoothCreaseAt)
	if work.at == nil {
		work.at = map[string]int{}
	}
	key := name + "|" + matter.finish
	index, seen := work.at[key]
	if !seen {
		index = len(work.pieces)
		work.at[key] = index
		work.pieces = append(work.pieces,
			cockpitPiece{name: name, matter: matter})
	}
	into := &work.pieces[index].skin
	for i, one := range skin {
		var placed face
		var normals [3]maths.Vec
		for c := range one {
			placed[c] = frame.Out(one[c])
			normals[c] = frame.Orientation.Out(corners[i][c])
		}
		into.surface = append(into.surface, placed)
		into.corners = append(into.corners, normals)
	}
}

// reclined is a frame at a place, leaned back so many degrees: what looks aft
// in it looks a little up.
func reclined(at maths.Vec, degrees float64) maths.Subspace {
	return maths.NewSubspace(at,
		maths.Rotation(maths.XAxis, -degrees*maths.Degree), 1)
}

// looped joins closed rings of the same count into a skin, capped at its
// ends.
func looped(rings ...[]maths.Vec) surface {
	var skin surface
	for k := 1; k < len(rings); k++ {
		from, to := rings[k-1], rings[k]
		for i := range from {
			next := (i + 1) % len(from)
			skin = geometry.Quad(skin, from[i], from[next], to[next], to[i])
		}
	}
	first, last := rings[0], rings[len(rings)-1]
	near, far := geometry.Middle(first), geometry.Middle(last)
	for i := range first {
		next := (i + 1) % len(first)
		skin = append(skin, face{near, first[next], first[i]},
			face{far, last[i], last[next]})
	}
	return skin.withArea()
}

// roundedRing is a rectangle with round corners, in x and y at a depth.
func roundedRing(wide, tall, corner, z float64) []maths.Vec {
	return steppedRing(wide, tall, corner, z, cockpitCorner)
}

// steppedRing is a rounded ring with so many steps to a corner.
func steppedRing(wide, tall, corner, z float64, steps int) []maths.Vec {
	corner = min(corner, .499*wide, .499*tall)
	ring := make([]maths.Vec, 0, 4*(steps+1))
	for quarter, sign := range [][2]float64{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}} {
		for step := range steps + 1 {
			sine, cosine := math.Sincos((float64(quarter) +
				float64(step)/float64(steps)) * math.Pi / 2)
			ring = append(ring, maths.V(sign[0]*(wide/2-corner)+corner*cosine,
				sign[1]*(tall/2-corner)+corner*sine, z))
		}
	}
	return ring
}

// blockSkin is a box about its middle with every edge rounded.
func blockSkin(size maths.Vec, round float64) surface {
	round = min(round, .49*size.X, .49*size.Y, .49*size.Z)
	steps := cockpitCorner
	if round < cockpitTiny {
		steps = cockpitFine
	}
	var rings [][]maths.Vec
	for step := range 2 * (steps + 1) {
		turn, end := float64(step)/float64(steps), -1.0
		if step > steps {
			turn, end = float64(2*steps+1-step)/float64(steps), 1
		}
		sine, cosine := math.Sincos(turn * math.Pi / 2)
		in := round * (1 - sine)
		rings = append(rings, steppedRing(size.X-2*in, size.Y-2*in,
			max(round-in, 1e-4), end*(size.Z/2-round+round*cosine), steps))
	}
	return looped(rings...)
}

// block adds a box with round edges, its middle at a place in a frame.
func (work *cockpitWork) block(name string, matter cockpitMatter,
	frame maths.Subspace, middle, size maths.Vec, round float64) {
	work.add(name, matter,
		maths.NewSubspace(middle, maths.Identity, 1).Within(frame),
		blockSkin(size, round))
}

// turned adds a solid turned about the frame's z, from a list of radius and
// place along it.
func (work *cockpitWork) turned(name string, matter cockpitMatter,
	frame maths.Subspace, profile ...[2]float64) {
	var rings [][]maths.Vec
	for _, p := range profile {
		ring := make([]maths.Vec, cockpitRound)
		for i := range ring {
			sine, cosine := math.Sincos(fullTurn * float64(i) / cockpitRound)
			ring[i] = maths.V(p[0]*cosine, p[0]*sine, p[1])
		}
		rings = append(rings, ring)
	}
	work.add(name, matter, frame, looped(rings...))
}

// through is a smooth line through some points.
func through(points []maths.Vec) []maths.Vec {
	if len(points) < 3 {
		return points
	}
	near := func(i int) maths.Vec {
		return points[max(0, min(len(points)-1, i))]
	}
	line := []maths.Vec{points[0]}
	for i := 0; i+1 < len(points); i++ {
		a, b, c, d := near(i-1), near(i), near(i+1), near(i+2)
		for step := 1; step <= cockpitBend; step++ {
			t := float64(step) / cockpitBend
			line = append(line, b.Scale(2).
				Add(c.Sub(a).Scale(t)).
				Add(a.Scale(2).Sub(b.Scale(5)).Add(c.Scale(4)).Sub(d).Scale(t*t)).
				Add(b.Scale(3).Sub(a).Sub(c.Scale(3)).Add(d).Scale(t*t*t)).
				Scale(.5))
		}
	}
	return line
}

// ribbon adds a strip swept along a smooth line through some points: so wide
// across, and so thick toward up. A strip as thick as it is wide is a rod.
func (work *cockpitWork) ribbon(name string, matter cockpitMatter,
	frame maths.Subspace, up maths.Vec, wide, thick float64,
	points ...maths.Vec) {
	work.swept(name, matter, frame, wide, thick, func(way maths.Vec) maths.Vec {
		return way.Cross(up).Unit()
	}, points...)
}

// strap adds a strip that bends over things without turning: its width stays
// across, even where it runs the way another strip's up would point.
func (work *cockpitWork) strap(name string, matter cockpitMatter,
	frame maths.Subspace, across maths.Vec, wide, thick float64,
	points ...maths.Vec) {
	work.swept(name, matter, frame, wide, thick, func(way maths.Vec) maths.Vec {
		return across.Sub(way.Scale(across.Dot(way))).Unit()
	}, points...)
}

// swept adds a strip along a smooth line, its width along what sideways says
// for the way it is going.
func (work *cockpitWork) swept(name string, matter cockpitMatter,
	frame maths.Subspace, wide, thick float64,
	sideways func(way maths.Vec) maths.Vec, points ...maths.Vec) {
	line := through(points)
	const sides = 24
	corner := .45 * min(wide, thick)
	section := roundedRing(wide, thick, corner, 0)
	if wide == thick {
		section = section[:0]
		for i := range sides {
			sine, cosine := math.Sincos(fullTurn * float64(i) / sides)
			section = append(section, maths.V(wide/2*cosine, wide/2*sine, 0))
		}
	}
	rings := make([][]maths.Vec, len(line))
	for k, at := range line {
		way := line[min(k+1, len(line)-1)].Sub(line[max(k-1, 0)]).Unit()
		across := sideways(way)
		over := across.Cross(way).Unit()
		for _, p := range section {
			rings[k] = append(rings[k],
				at.Add(across.Scale(p.X)).Add(over.Scale(p.Y)))
		}
	}
	work.add(name, matter, frame, looped(rings...))
}
