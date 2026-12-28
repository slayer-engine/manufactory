package canids

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

const (
	// lidReach is how far round the ball the lids go from its front, in degrees.
	lidReach = 105.
	degree   = math.Pi / 180
)

// looking is an eye's paint by the way from its middle, x its front: a dark
// pupil, an iris darker at its edge, and what little white there is.
type looking struct{ iris maths.Light }

// At is the eye's colour at p, a point of a ball of radius one.
func (paint looking) At(p maths.Vec) maths.Light {
	const pupil, edge = .36, .95 // radians from the front
	away := math.Acos(math.Max(-1, math.Min(1, p.Unit().X)))
	round := math.Atan2(p.Z, p.Y)
	ray := 1 + .25*noise.Gradient(5, math.Cos(round)*9, math.Sin(round)*9, away*2)
	iris := paint.iris.Scale(ray * (1.25 - .85*maths.Smooth(.55, edge, away)))
	out := iris.Scale(maths.Smooth(pupil-.03, pupil+.03, away))
	whole := maths.Smooth(edge-.03, edge+.05, away)
	return out.Scale(1 - whole).Add(maths.RGB(.24, .17, .14).Scale(whole))
}

// socket is where one eye is at rest and how its lids open.
type socket struct {
	middle, facing maths.Vec
	ahead, up      maths.Vec // along the lids toward the nose, and across them
	wide, tall     float64   // half the opening, in radians
	radius         float64
}

// socketOf is the row's eye on the side given.
func socketOf(row eyeRow, right bool) socket {
	made := socket{middle: sided(vec(row.At), right), facing: sided(vec(row.Facing).Unit(), right),
		wide: row.Wide * degree, tall: row.Tall * degree, radius: row.Radius}
	flat := func(way maths.Vec) maths.Vec {
		return way.Sub(made.facing.Scale(way.Dot(made.facing))).Unit()
	}
	ahead := flat(maths.V(1, 0, 0))
	up := flat(maths.V(0, 1, 0))
	up = up.Sub(ahead.Scale(up.Dot(ahead))).Unit()
	turn := row.Slant * degree // the outer corner up, and so the inner down
	made.ahead = ahead.Scale(math.Cos(turn)).Sub(up.Scale(math.Sin(turn)))
	made.up = up.Scale(math.Cos(turn)).Add(ahead.Scale(math.Sin(turn)))
	return made
}

// open is how far from the front the lids' edge is, by the way round: an
// almond, drawn to a corner at each end.
func (eye socket) open(round float64) float64 {
	const almond = 1.4
	along := math.Pow(math.Abs(math.Cos(round))/eye.wide, almond)
	over := math.Pow(math.Abs(math.Sin(round))/eye.tall, almond)
	return math.Pow(along+over, -1/almond)
}

// at is a point so far from the front, so far round, and at a share of the
// ball's radius.
func (eye socket) at(away, round, radius float64) maths.Vec {
	out := eye.facing.Scale(math.Cos(away)).
		Add(eye.ahead.Scale(math.Sin(away) * math.Cos(round))).
		Add(eye.up.Scale(math.Sin(away) * math.Sin(round)))
	return eye.middle.Add(out.Scale(radius * eye.radius))
}

// past is how far outside the lids' edge p is, in radians.
func (eye socket) past(p maths.Vec) float64 {
	way := p.Sub(eye.middle).Unit()
	return math.Acos(math.Max(-1, math.Min(1, way.Dot(eye.facing)))) -
		eye.open(math.Atan2(way.Dot(eye.up), way.Dot(eye.ahead)))
}

// lidPaint is a lid: leather at its edge, and the coat past that.
type lidPaint struct {
	worn    coat
	leather maths.Light
	eye     socket
}

// At is the lid's colour at p, a rest point.
func (paint lidPaint) At(p maths.Vec) maths.Light {
	past := maths.Smooth(.07, .17, paint.eye.past(p)) // a wider rim is a goggle
	return paint.leather.Scale(1 - past).Add(hide{paint.worn}.At(p).Scale(past))
}

// eye is one eye: its ball, and its lids, a shell round the ball with an
// almond cut from it.
func (flesh *body) eye(right bool, worn coat, fur pelage.Coat, seed uint64) ([]thing.Thing, error) {
	const around, across, thick, bare = 72, 16, 1.07, 3
	row := flesh.profile.Eye
	moved, err := flesh.Stood.On(row.On, right)
	if err != nil {
		return nil, err
	}
	eye := socketOf(row, right)
	rest := []maths.Vec{}
	for i := -2; i <= across; i++ {
		for k := range around {
			round := 2 * math.Pi * float64(k) / around
			edge := eye.open(round)
			away, radius := edge+.02, .985 // the edge turns in to the ball
			switch {
			case i == -1:
				away, radius = edge, 1.05
			case i >= 0:
				away = edge + .04 + (lidReach*degree-edge-.04)*float64(i)/across
				radius = thick
			}
			rest = append(rest, eye.at(away, round, radius))
		}
	}
	faces := [][3]int{}
	for i := range across + 2 {
		for k := range around {
			a, b := i*around+k, i*around+(k+1)%around
			faces = append(faces, [3]int{a, a + around, b}, [3]int{b, a + around, b + around})
		}
	}
	f := faces[len(faces)/2]
	if rest[f[1]].Sub(rest[f[0]]).Cross(rest[f[2]].Sub(rest[f[0]])).
		Dot(rest[f[0]].Sub(eye.middle)) < 0 {
		geometry.ReverseFaces(faces)
	}
	lid := carried(rest, faces, moved)
	shape, err := lid.Mesh()
	if err != nil {
		return nil, err
	}
	parts := []thing.Thing{{Shape: shape, Material: &thing.Material{Name: "lids",
		Texture: lidPaint{worn, light(flesh.dog.Leather), eye}, Gloss: .08, Satin: .5}}}
	short := fur // the lids' fur is short, and none grows at their edge
	short.Length *= .35
	short.Radius = math.Min(short.Radius, short.Length/12) // a far dog's hairs are wide
	grown, err := short.Grow(pelage.Skin{Points: lid.Points, Rest: lid.Rest,
		Faces: faces[bare*2*around:]}, worn, seed+17)
	if err != nil {
		return nil, err
	}
	ball, err := eye.ball(moved)
	if err != nil {
		return nil, err
	}
	return append(append(parts, grown...), thing.Thing{Shape: ball,
		Material: &thing.Material{Name: "eye", Colour: light(row.Iris),
			Texture: looking{light(row.Iris)}, Gloss: .95, Satin: .06, Index: 1.38}}), nil
}

// ball is the eye's ball, its front bulging as the clear of an eye does. Its
// corners rest at the way each is from its middle, x its front.
func (eye socket) ball(moved muscle.Motion) (*mesh.Mesh, error) {
	const rows, bulge, clear = 48, .05, .6
	ways, faces := globe(rows)
	points, normals := make([]maths.Vec, len(ways)), make([]maths.Vec, len(ways))
	across := eye.facing.Cross(eye.up)
	for i, p := range ways {
		way := eye.facing.Scale(p.X).Add(eye.up.Scale(p.Y)).Add(across.Scale(p.Z))
		away := math.Acos(math.Max(-1, math.Min(1, p.X)))
		swell := 1 + bulge*math.Exp(-away*away/(clear*clear))
		points[i] = moved.Frame.Apply(eye.middle.Add(way.Scale(swell * eye.radius)))
		normals[i] = moved.Frame.Direction(way)
	}
	return mesh.NewWithRestPoints(points, ways, faces, normals, true)
}

// globe is a ball of radius one, its poles up and down, wound to face out.
func globe(rows int) ([]maths.Vec, [][3]int) {
	points, faces := []maths.Vec{maths.V(0, 1, 0)}, [][3]int{}
	around := 2 * rows
	for i := 1; i < rows; i++ {
		down := math.Pi * float64(i) / float64(rows)
		for k := range around {
			turn := 2 * math.Pi * float64(k) / float64(around)
			points = append(points, maths.V(math.Sin(down)*math.Cos(turn), math.Cos(down),
				math.Sin(down)*math.Sin(turn)))
		}
	}
	last := len(points)
	points = append(points, maths.V(0, -1, 0))
	at := func(i, k int) int { return 1 + (i-1)*around + k%around }
	for k := range around {
		faces = append(faces, [3]int{0, at(1, k+1), at(1, k)},
			[3]int{last, at(rows-1, k), at(rows-1, k+1)})
		for i := 1; i < rows-1; i++ {
			faces = append(faces, [3]int{at(i, k), at(i, k+1), at(i+1, k+1)},
				[3]int{at(i, k), at(i+1, k+1), at(i+1, k)})
		}
	}
	return points, faces
}
