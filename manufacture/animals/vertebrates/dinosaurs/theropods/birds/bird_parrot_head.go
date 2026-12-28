package birds

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A parrot's head: a low flat crown that runs into the bill with hardly a
// step, small streaked feathers, a dark eye in a bare ring, a bare cere with
// a round nostril, and the sickle.
//
// It is drawn in the head's own lengths, as the other heads are: x forward
// from the condyle, one at the bill's root, y up, z to the right. The skull's
// stations are picked, from a kea's profile in photographs: the crown low and
// long, the head three quarters as high as it is long.

var birdParrotSkull = []birdProfilePoint{
	{-.40, -.06, -.30, .12},
	{-.35, .15, -.44, .28},
	{-.20, .34, -.55, .40},
	{.02, .475, -.59, .470},
	{.26, .525, -.56, .490},
	{.50, .520, -.48, .465},
	{.70, .475, -.36, .400},
	{.86, .405, -.25, .325}, // the chin runs back and down from the lower bill
	{.95, .355, -.17, .245},
	{1.00, .320, -.12, .180},
	{1.02, .285, -.08, .125}, // closed round the bill's root
}

var birdParrotEye = maths.V(.60, .175, 0)

// The head's proportions, in head lengths unless said; picked.
const (
	birdParrotRings   = 90
	birdParrotSides   = 96
	birdParrotEyeball = .096
	birdParrotRing    = .082 // the bare ring round the eye, to its middle
	birdParrotRingFat = .0150
	birdParrotEyeOut  = .28 // how far forward the eyes look, in radians
	birdParrotNeck    = .37 // the neck's half thickness at the skull
	birdParrotFull    = .74 // and at the chest, of the trunk's half width
	birdParrotRootY   = .255
	birdParrotStart   = -.22 // which way the bill leaves the head, in radians
)

// birdParrotSeat is how far the whole head is set forward and up from the
// neck's end, in head lengths: down, so that it sits sunk between the
// shoulders; picked.
var birdParrotSeat = maths.V(-.12, -.32, 0)

// parrotPlace carries a point of a parrot's head to where frame holds it.
func (body *birdBody) parrotPlace(frame skeleton.Frame) func(maths.Vec) maths.Vec {
	place := body.headPlace(frame, 1)
	return func(p maths.Vec) maths.Vec { return place(p.Add(birdParrotSeat)) }
}

// birdSickleBill is a parrot's bill in head lengths: chord long in a straight
// line from the cere to the tip, turning down by turn on the way, deep and
// wide at its root as shares of the chord. The curve is slack at the root and
// tightens toward the point.
func birdSickleBill(chord, turn, deep, wide float64) (upper, lower, cere []birdBillPoint) {
	const steps = 24
	line := make([]maths.Vec, steps+1)
	ways := make([]float64, steps+1)
	for i := range line {
		s := float64(i) / steps
		ways[i] = birdParrotStart - turn*(.55*s+.45*s*s)
		if i > 0 {
			middle := (ways[i-1] + ways[i]) / 2
			line[i] = line[i-1].Add(maths.V(math.Cos(middle), math.Sin(middle), 0))
		}
	}
	size := chord / line[steps].Len()
	root := maths.V(1, birdParrotRootY, 0)
	at := func(s, out, thick, half float64) birdBillPoint {
		place := math.Max(s, 0) * steps
		j := min(int(place), steps-1)
		way := ways[j] + (ways[j+1]-ways[j])*(place-float64(j))
		p := line[j].Add(line[j+1].Sub(line[j]).Scale(place - float64(j))).Scale(size)
		if s < 0 { // back into the head
			p = maths.V(math.Cos(way), math.Sin(way), 0).Scale(s * 1.13 * chord)
		}
		in := maths.V(math.Sin(way), -math.Cos(way), 0) // toward the inside of the curve
		top := root.Add(p).Sub(in.Scale(out))
		low := top.Add(in.Scale(thick))
		return birdBillPoint{top.X, top.Y, low.X, low.Y, half}
	}
	for i := -3; i <= 16; i++ {
		s := float64(i) / 16
		full := math.Max(s, 0)
		upper = append(upper, at(s, 0, math.Max(deep*chord*(1-math.Pow(full, 2.1)), .010),
			math.Max(wide/2*chord*(1-.25*full-.72*math.Pow(full, 2.6)), .006)))
	}
	for _, s := range []float64{-.20, -.10, 0, .10, .17, .23, .25} {
		thin := maths.Smooth(.11, .25, s)
		cere = append(cere, at(s, .030*(1-thin), deep*chord*(.86-.30*thin),
			wide/2*chord*(1.20-.24*thin)))
	}
	half := wide / 2 * chord
	x, y := root.X, root.Y-deep*chord
	for _, one := range [][5]float64{ // forward, top, low, of the chord; width
		{-.22, .04, -.22, .82}, {0, .04, -.23, .86}, {.12, .03, -.22, .84},
		{.22, .01, -.19, .74}, {.30, -.01, -.14, .54}, {.35, -.04, -.09, .20}} {
		lower = append(lower, birdBillPoint{x + one[0]*chord, y + one[1]*chord,
			x + one[0]*chord, y + one[2]*chord, half * one[3]})
	}
	return upper, lower, cere
}

// birdScuffPaint is a bare part: its colour, scuffed paler in patches and
// lined along its length, with a dark hole at a place on each side.
type birdScuffPaint struct {
	seed  uint64
	plain maths.Light
	scuff float64
	hole  maths.Vec
	wide  float64
}

// At is the colour at p.
func (paint birdScuffPaint) At(p maths.Vec) maths.Light {
	patch := noise.Fractal(paint.seed+31, p.X*7, p.Y*7, p.Z*7, 3)
	fine := noise.Gradient(paint.seed+32, p.X*55, p.Y*22, p.Z*55)
	colour := paint.plain.Scale(1 + paint.scuff*(1.3*patch+.5*fine))
	if paint.wide > 0 {
		away := math.Hypot(p.X-paint.hole.X, p.Y-paint.hole.Y)
		dark := 1 - maths.Smooth(.6*paint.wide, paint.wide, away)
		colour = colour.Scale(1 - .95*dark)
	}
	return colour
}

// birdHoop is a ring about nought, round the way z, its middle line of radius
// round and its own radius fat, finely beaded.
func birdHoop(round, fat float64) ([]maths.Vec, [][3]int) {
	const about, sides, beads = 120, 14, 30
	points, faces := []maths.Vec{}, [][3]int{}
	for i := range about {
		turn := 2 * math.Pi * float64(i) / about
		own := fat * (1 + .025*math.Cos(beads*turn))
		for k := range sides {
			angle := 2 * math.Pi * float64(k) / sides
			reach := round + own*math.Cos(angle)
			points = append(points, maths.V(reach*math.Cos(turn), reach*math.Sin(turn),
				own*math.Sin(angle)))
			a, b := i*sides+k, i*sides+(k+1)%sides
			c, d := ((i+1)%about)*sides+k, ((i+1)%about)*sides+(k+1)%sides
			faces = append(faces, [3]int{a, c, b}, [3]int{b, c, d})
		}
	}
	return points, faces
}

// ringed is how many times as wide as an old bird's the bare ring round the
// bird's eye is; a young parrot's is the wider.
func (body *birdBody) ringed() float64 { return body.species.pick("eye-ring", 0) }

// parrotSkull is the skull's rings in head lengths, the nape's first.
func parrotSkull() [][]maths.Vec {
	first, last := birdParrotSkull[0].x, birdParrotSkull[len(birdParrotSkull)-1].x
	rings := make([][]maths.Vec, birdParrotRings)
	for i := range rings {
		x := first + (last-first)*float64(i)/(birdParrotRings-1)
		s := birdSectionOf(birdParrotSkull, x)
		rings[i] = make([]maths.Vec, birdParrotSides)
		for k := range rings[i] {
			angle := 2 * math.Pi * float64(k) / birdParrotSides
			up, off := math.Sin(angle), math.Cos(angle)
			p := maths.V(x, (s.top+s.low)/2+(s.top-s.low)/2*up, s.wide*off)
			// a soft brow over the eye, and its socket
			eye := math.Hypot(p.X-birdParrotEye.X, p.Y-birdParrotEye.Y)
			brow := birdHump(p.X-.62, .20) * birdHump(p.Y-.285, .055)
			push := math.Min(1, math.Abs(p.Z)/.14) * (.030*brow - .022*birdHump(eye, .10))
			rings[i][k] = p.Add(maths.V(0, up, off).Scale(push))
		}
	}
	return rings
}

// parrotHead is what a parrot's head has that is not feathers: the bill's two
// halves, the cere with its nostrils, the eyes and their bare rings.
func (body *birdBody) parrotHead(frame skeleton.Frame, seed uint64,
	at maths.Subspace) ([]thing.Thing, []maths.Vec, error) {
	m := body.measures
	place := body.parrotPlace(frame)
	parts, all := []thing.Thing{}, []maths.Vec{}
	add := func(name string, points []maths.Vec, faces [][3]int, mirrored bool,
		material thing.Material, rest []maths.Vec) error {
		placed := make([]maths.Vec, len(points))
		for i, p := range points {
			placed[i] = place(p)
		}
		if mirrored {
			turned := make([][3]int, len(faces))
			for i, f := range faces {
				turned[i] = [3]int{f[0], f[2], f[1]}
			}
			faces = turned
		}
		shape, err := mesh.NewWithRestPoints(placed, rest, faces,
			geometry.UnitNormals(placed, faces), true)
		if err != nil {
			return err
		}
		material.Name = body.species.Name + " " + name
		parts = append(parts, thing.Thing{Shape: shape, Material: &material,
			Motion: thing.Still(at)})
		all = append(all, placed...)
		return nil
	}
	chord := m.bill / m.head
	upper, lower, cere := birdSickleBill(chord, body.species.pick("bill-turn", 0),
		m.billDepth/m.bill, m.billWidth/m.bill)
	nostril := maths.V((cere[3].topX+cere[3].lowX)/2, .62*cere[3].topY+.38*cere[3].lowY, 0)
	horn := func(region string, scuff float64) thing.Material {
		return thing.Material{Colour: body.colour(region), Gloss: .5, Satin: .38,
			Index: 1.54, Texture: birdScuffPaint{seed: seed, plain: body.colour(region),
				scuff: scuff}}
	}
	bare := thing.Material{Colour: body.colour("cere"), Gloss: .2, Satin: .6,
		Texture: birdScuffPaint{seed: seed + 5, plain: body.colour("cere"), scuff: .5,
			hole: nostril, wide: .036 * chord / .63}}
	for _, piece := range []struct {
		name     string
		table    []birdBillPoint
		material thing.Material
	}{{"upper bill", upper, horn("bill", .45)}, {"lower bill", lower, horn("lower-bill", .35)},
		{"cere", cere, bare}} {
		points, faces := birdHornSkin(piece.table)
		if err := add(piece.name, points, faces, false, piece.material, points); err != nil {
			return nil, nil, err
		}
	}
	section := birdSectionOf(birdParrotSkull, birdParrotEye.X)
	lift := (birdParrotEye.Y - (section.top+section.low)/2) / ((section.top - section.low) / 2)
	wide := section.wide * math.Sqrt(1-lift*lift)
	for _, side := range birdSides {
		out := maths.V(math.Sin(birdParrotEyeOut), .18, side.sign*math.Cos(birdParrotEyeOut)).Unit()
		ahead := birdUp.Cross(out).Unit().Scale(side.sign)
		up := out.Cross(ahead).Scale(side.sign)
		middle := maths.V(birdParrotEye.X, birdParrotEye.Y, side.sign*(wide-.066))
		turned := func(points []maths.Vec, forward float64) []maths.Vec {
			made := make([]maths.Vec, len(points))
			for i, p := range points {
				made[i] = middle.Add(ahead.Scale(p.X)).Add(up.Scale(p.Y)).
					Add(out.Scale(p.Z + forward))
			}
			return made
		}
		ball, faces := birdBallSkin(birdParrotEyeball)
		if err := add("eye "+side.name, turned(ball, 0), faces, side.sign < 0,
			thing.Material{Colour: body.colour("eye"), Gloss: .9, Satin: .12, Index: 1.38,
				Texture: birdEyePaint{iris: body.colour("eye")}}, ball); err != nil {
			return nil, nil, err
		}
		hoop, faces := birdHoop(birdParrotRing+.7*birdParrotRingFat*(body.ringed()-1),
			birdParrotRingFat*body.ringed())
		if err := add("eye ring "+side.name, turned(hoop, .048), faces, side.sign < 0,
			thing.Material{Colour: body.colour("ring"), Gloss: .2, Satin: .6}, hoop); err != nil {
			return nil, nil, err
		}
		collar, faces := birdHoop(.030*chord/.63, .010*chord/.63)
		points := make([]maths.Vec, len(collar))
		for i, p := range collar {
			points[i] = maths.V(nostril.X+p.X, nostril.Y+p.Y,
				side.sign*(m.billWidth/m.head*.5*.86+p.Z))
		}
		if err := add("nostril "+side.name, points, faces, side.sign < 0,
			thing.Material{Colour: body.colour("cere"), Gloss: .2, Satin: .6}, collar); err != nil {
			return nil, nil, err
		}
	}
	return parts, all, nil
}
