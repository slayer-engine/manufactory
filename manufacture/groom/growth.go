package groom

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Tissue is what a part of a growth is made of.
type Tissue int

// The tissues a growth can have.
const (
	Shell Tissue = iota // a barnacle's wall
	Flesh               // what sits in its mouth
	Nacre               // a mussel's blue-black shell
	Frond               // weed
	Tissues
)

// Body is one tissue of every growth in a coat, as one mesh.
type Body struct {
	Points, Normals []maths.Vec
	Faces           [][3]int
}

// Bodies is a coat's growth by tissue.
type Bodies [Tissues]Body

// Grown is the bodies that stand on the roots. aft is the way the water goes.
func (coat Coat) Grown(roots []Root, aft maths.Vec) *Bodies {
	made := &Bodies{}
	for _, root := range roots {
		switch coat.Grow {
		case Barnacle:
			made.barnacle(root)
		case Mussel:
			made.mussel(root, aft)
		case Weed:
			made.weed(root, aft)
		}
	}
	return made
}

// ways is two ways across the way out, turned as the root is.
func (root Root) ways() (maths.Vec, maths.Vec) {
	any := maths.YAxis
	if math.Abs(root.Out.Y) > .9 {
		any = maths.XAxis
	}
	u := root.Out.Cross(any).Unit()
	v := root.Out.Cross(u)
	s, c := math.Sincos(root.Turn)
	return u.Scale(c).Add(v.Scale(s)), v.Scale(c).Sub(u.Scale(s))
}

// grid adds rows of a closed ring of points, each row round the last, with
// normals from the points themselves. shut joins the last row at a point.
func (body *Body) grid(rows, sides int, where func(row, side int) maths.Vec, shut bool) {
	first := len(body.Points)
	at := func(r, k int) maths.Vec { return where(r, (k%sides+sides)%sides) }
	for r := range rows {
		for k := range sides {
			body.Points = append(body.Points, at(r, k))
			up := at(min(r+1, rows-1), k).Sub(at(max(r-1, 0), k))
			body.Normals = append(body.Normals, at(r, k+1).Sub(at(r, k-1)).Cross(up).Unit())
		}
	}
	for r := range rows - 1 {
		for k := range sides {
			a, b := first+r*sides+k, first+r*sides+(k+1)%sides
			c, d := a+sides, b+sides
			body.Faces = append(body.Faces, [3]int{a, b, d}, [3]int{a, d, c})
		}
	}
	if !shut {
		return
	}
	last, middle := first+(rows-1)*sides, maths.Vec{}
	for k := range sides {
		middle = middle.Add(body.Points[last+k])
	}
	middle = middle.Scale(1 / float64(sides))
	tip := len(body.Points)
	face := body.Points[last+1].Sub(body.Points[last]).Cross(middle.Sub(body.Points[last]))
	body.Points = append(body.Points, middle)
	body.Normals = append(body.Normals, face.Unit())
	for k := range sides {
		body.Faces = append(body.Faces, [3]int{last + k, last + (k+1)%sides, tip})
	}
}

// Grid adds rows of rings of points, open at both ends, wound outward when
// the rings turn right-handed about the way the rows go.
func (body *Body) Grid(rows, sides int, where func(row, side int) maths.Vec) {
	body.grid(rows, sides, where, false)
}

// barnacleWall is a whale barnacle's outline from its foot over the rim and
// down its throat: out from the middle and up from the skin, in radii. Picked
// after photographs of Coronula.
var barnacleWall = [][2]float64{
	{.90, -.12}, {1.0, .10}, {.99, .34}, {.88, .58}, {.70, .74}, {.54, .78},
	{.45, .70}, {.42, .48},
}

const barnacleSides = 30 // five to each of its six ribs

// barnacle is a squat ribbed dome open at the top, with flesh in its mouth.
func (made *Bodies) barnacle(root Root) {
	u, v := root.ways()
	radius := root.Size / 2
	lean := u.Scale(.35 * (root.Draw - .5))
	tall := .75 + .5*root.Draw
	at := func(out, up float64, k int, ribbed float64) maths.Vec {
		angle := 2 * math.Pi * float64(k) / barnacleSides
		s, c := math.Sincos(angle)
		rib := 1 + ribbed*(.055*math.Cos(6*angle)+.045*float64(1-2*(k%2)))
		return root.At.Add(u.Scale(out * rib * c * radius)).Add(v.Scale(out * rib * s * radius)).
			Add(root.Out.Add(lean).Scale(up * tall * radius))
	}
	made[Shell].grid(len(barnacleWall), barnacleSides, func(r, k int) maths.Vec {
		one := barnacleWall[r]
		return at(one[0], one[1], k, min(1, one[0]*1.2))
	}, false)
	if root.Draw < .16 {
		return // dead, and empty
	}
	flesh := [][2]float64{{.46, .40}, {.34, .56}, {.16, .66}}
	made[Flesh].grid(len(flesh), barnacleSides/3, func(r, k int) maths.Vec {
		return at(flesh[r][0], flesh[r][1], 3*k, 0)
	}, true)
}

// mussel is a shut pair of shells standing on their narrow end.
func (made *Bodies) mussel(root Root, aft maths.Vec) {
	u, v := root.ways()
	long := root.Out.Add(u.Scale(.9 * (root.Draw - .5))).Add(aft.Scale(.25)).Unit()
	u = u.Sub(long.Scale(u.Dot(long))).Unit()
	v = long.Cross(u)
	const rows, sides = 9, 14
	made[Nacre].grid(rows, sides, func(r, k int) maths.Vec {
		t := (float64(r) + .15) / (rows - .7)
		s, c := math.Sincos(2 * math.Pi * float64(k) / sides)
		wide := math.Pow(math.Sin(math.Pi*math.Pow(t, .72)), .75)
		// a sharp lip where the shells meet
		lip := math.Copysign(math.Pow(math.Abs(s), 1.35), s)
		bow := .10 * math.Sin(math.Pi*t)
		return root.At.Add(long.Scale((t - .06) * root.Size)).
			Add(u.Scale((.25*wide*c + bow) * root.Size)).
			Add(v.Scale(.17 * wide * lip * root.Size))
	}, true)
}

// weed is a flat frond that leaves the skin and trails off with the water.
func (made *Bodies) weed(root Root, aft maths.Vec) {
	const rows = 14
	u, _ := root.ways()
	step := root.Size / (rows - 1)
	line, across := make([]maths.Vec, rows), make([]maths.Vec, rows)
	at, way := root.At.Sub(root.Out.Scale(.01)), root.Out
	seed := math.Float64bits(root.Draw)
	for i := range rows {
		line[i] = at
		t := float64(i)
		sway := maths.V(noise.Gradient(seed, t*.45, .5, 0), noise.Gradient(seed+1, t*.45, .5, 0),
			noise.Gradient(seed+2, t*.45, .5, 0))
		way = way.Add(aft.Scale(.20)).Add(sway.Scale(.75)).Unit()
		across[i] = u.Sub(way.Scale(u.Dot(way))).Unit()
		at = at.Add(way.Scale(step))
	}
	half := min(.016+.030*root.Size, .06)
	made[Frond].grid(rows, 4, func(r, k int) maths.Vec {
		t := float64(r) / (rows - 1)
		wide := half * math.Sqrt(math.Max(.04, math.Sin(math.Pi*(.10+.88*t)))) *
			(1 + .25*math.Sin(9*t+root.Turn))
		ahead := line[min(r+1, rows-1)].Sub(line[max(r-1, 0)]).Unit()
		thick := ahead.Cross(across[r]).Scale(.004)
		switch k {
		case 0:
			return line[r].Add(across[r].Scale(wide))
		case 1:
			return line[r].Add(thick)
		case 2:
			return line[r].Sub(across[r].Scale(wide))
		}
		return line[r].Sub(thick)
	}, true)
}
