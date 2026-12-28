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

// The feathered head of a shoebill: a great round skull covered in small
// feathers, a ledge of brow, a pale eye under a slanting lid, a tuft at the
// nape, and a bill as deep as the head, keeled along its top and ending in a
// nail.
//
// It is drawn in the head's own lengths, as the naked head is: x forward
// from the condyle, y up, z to the right. Every station is picked by eye.

var birdShoeSkull = []birdProfilePoint{
	{-.42, .06, -.14, .08},
	{-.34, .22, -.29, .21},
	{-.18, .37, -.42, .32},
	{.06, .47, -.49, .395},
	{.34, .525, -.49, .430},
	{.60, .520, -.46, .430},
	{.82, .470, -.43, .400},
	{1.00, .400, -.41, .360},
	{1.10, .350, -.39, .325},
}

var (
	birdShoeUpper = []birdBillPoint{
		{.84, .420, .84, -.270, .270},
		{1.06, .425, 1.06, -.215, .320},
		{1.32, .385, 1.32, -.120, .400},
		{1.62, .355, 1.62, -.050, .470},
		{1.94, .350, 1.92, -.035, .495},
		{2.24, .345, 2.19, -.075, .445},
		{2.50, .305, 2.40, -.140, .350},
		{2.70, .200, 2.55, -.205, .225},
		{2.82, .030, 2.66, -.250, .115},
		{2.86, -.160, 2.74, -.300, .055},
		{2.82, -.360, 2.80, -.370, .008},
	}
	birdShoeLower = []birdBillPoint{
		{.84, -.200, .84, -.460, .265},
		{1.10, -.140, 1.10, -.500, .315},
		{1.40, -.040, 1.40, -.515, .385},
		{1.74, .000, 1.74, -.490, .455},
		{2.06, -.010, 2.04, -.440, .425},
		{2.32, -.070, 2.29, -.375, .335},
		{2.52, -.150, 2.48, -.310, .200},
		{2.62, -.220, 2.60, -.250, .020},
	}
	birdShoeEye     = maths.V(.79, .215, 0)
	birdShoeNostril = maths.V(1.27, .285, 0)
)

// The head's proportions, in head lengths unless said; picked.
const (
	birdShoeLength  = 1.86 // the length the bill's stations were drawn to
	birdShoeRings   = 84
	birdShoeSides   = 96
	birdShoeEyeball = .112
	birdShoeEyeOut  = .50 // how far forward the eyes look, in radians
	birdShoeKeel    = .040
	birdShoeFeather = .30 // the crown's feathers, of the back's
	birdShoeBare    = .122
	birdShoeNeck    = .40 // the neck's half thickness at the skull
)

// The lids; picked. Each is a cap of a ball a little larger than the eye,
// tipped toward the bill by an angle and coming down to a share of the
// radius from the eye's middle. The upper lid's edge falls toward the bill
// on both sides, which from in front is a scowl.
const (
	birdLidOver  = 1.07
	birdScowl    = .60
	birdUpperLid = .06
	birdUnderLid = .52
)

// feathered is whether the bird's head and whole neck are feathered, and not
// naked past a ruff.
func (body *birdBody) feathered() bool {
	return body.species.Bill == birdShoe || body.species.parrot()
}

// neckEnds is a feathered neck's half thickness at the chest, of the trunk's
// half width, and at the skull, in head lengths.
func (body *birdBody) neckEnds() (chest, skull float64) {
	if body.species.parrot() {
		return birdParrotFull, birdParrotNeck
	}
	return birdNeckFull, birdShoeNeck
}

// ruffAt is where up the neck the feathers end, as a share.
func (body *birdBody) ruffAt() float64 {
	if body.feathered() {
		return 1
	}
	return birdRuffAt
}

// birdSectionOf is the section of table at x, eased through its stations.
func birdSectionOf(table []birdProfilePoint, x float64) birdProfilePoint {
	last := len(table) - 1
	for i := 1; ; i++ {
		a, b := table[i-1], table[i]
		if x <= b.x || i == last {
			t := math.Min(math.Max((x-a.x)/(b.x-a.x), 0), 1)
			p, q := table[max(i-2, 0)], table[min(i+1, last)]
			return birdProfilePoint{x: x,
				top:  birdCurve(p.top, a.top, b.top, q.top, t),
				low:  birdCurve(p.low, a.low, b.low, q.low, t),
				wide: birdCurve(p.wide, a.wide, b.wide, q.wide, t)}
		}
	}
}

// birdShoeBrow is how far the skull at p stands out over its plain shape: a
// ledge over the eye that comes down toward the bill, and the socket under
// it.
func birdShoeBrow(p maths.Vec) float64 {
	side := math.Min(1, math.Abs(p.Z)/.14)
	line := .350 - .42*(p.X-.79)
	brow := birdHump(p.X-.80, .27) * birdHump(p.Y-line, .060)
	eye := math.Hypot(p.X-birdShoeEye.X, p.Y-birdShoeEye.Y)
	return side * (.135*brow - .050*birdHump(eye, .13))
}

// birdShoeSkin is the skull's rings in head lengths, the nape's first.
func birdShoeSkin() [][]maths.Vec {
	first := birdShoeSkull[0].x
	last := birdShoeSkull[len(birdShoeSkull)-1].x
	rings := make([][]maths.Vec, birdShoeRings)
	for i := range rings {
		x := first + (last-first)*float64(i)/(birdShoeRings-1)
		s := birdSectionOf(birdShoeSkull, x)
		rings[i] = make([]maths.Vec, birdShoeSides)
		for k := range rings[i] {
			angle := 2 * math.Pi * float64(k) / birdShoeSides
			up, off := math.Sin(angle), math.Cos(angle)
			p := maths.V(x, (s.top+s.low)/2+(s.top-s.low)/2*up, s.wide*off)
			rings[i][k] = p.Add(maths.V(0, up, off).
				Scale(birdShoeBrow(p)))
		}
	}
	return rings
}

// birdShoeHorn is a half of the bill in head lengths: squarer across than a
// hooked bill, and with keel above nought a ridge along its top.
func birdShoeHorn(table []birdBillPoint,
	keel float64) ([]maths.Vec, [][3]int) {
	const rings, sides, round, square = 120, 96, .78, .42
	rows := [][]maths.Vec{}
	last := len(table) - 1
	bent := func(v, power float64) float64 {
		return math.Copysign(math.Pow(math.Abs(v), power), v)
	}
	for i := 0; i <= rings; i++ {
		place := float64(i) / rings * float64(last)
		j := min(int(place), last-1)
		t := place - float64(j)
		p, a, b, q := table[max(j-1, 0)], table[j], table[j+1],
			table[min(j+2, last)]
		top := maths.V(birdCurve(p.topX, a.topX, b.topX, q.topX, t),
			birdCurve(p.topY, a.topY, b.topY, q.topY, t), 0)
		low := maths.V(birdCurve(p.lowX, a.lowX, b.lowX, q.lowX, t),
			birdCurve(p.lowY, a.lowY, b.lowY, q.lowY, t), 0)
		wide := math.Max(birdCurve(p.wide, a.wide, b.wide, q.wide, t), .006)
		middle, half := top.Add(low).Scale(.5), top.Sub(low).Scale(.5)
		row := make([]maths.Vec, sides)
		for k := range row {
			angle := 2 * math.Pi * float64(k) / sides
			// the edges the two halves meet at are square, the rest round
			power := round
			if (math.Sin(angle) < 0) == (keel > 0) {
				power = square
			}
			up, off := bent(math.Sin(angle), round),
				bent(math.Cos(angle), power)
			ridge := 0.0
			if up > 0 {
				ridge = keel * (birdHump(off, .20) - .5*birdHump(off-
					math.Copysign(.42, off), .18)) * math.Min(1, wide/.2)
			}
			row[k] = middle.Add(half.Scale(up)).
				Add(half.Unit().Scale(ridge)).
				Add(birdAcross.Scale(wide * off))
		}
		rows = append(rows, row)
	}
	return birdTube(rows)
}

// birdShoePaint colours a shoebill's bill: pinkish horn, broken by grey
// streaks and blotches that run along it, darker on the nail.
type birdShoePaint struct {
	seed uint64
	horn maths.Light
}

// At is the horn's colour at p.
func (paint birdShoePaint) At(p maths.Vec) maths.Light {
	colour := paint.horn
	blend := func(to maths.Light, share float64) {
		share = math.Min(math.Max(share, 0), 1)
		colour = colour.Scale(1 - share).Add(to.Scale(share))
	}
	grey := maths.RGB(.150, .145, .145)
	wander := noise.Gradient(paint.seed+9, p.X*2.2, p.Y*3, p.Z*3)
	streak := noise.Gradient(paint.seed+10, p.X*1.6+wander,
		p.Y*13+2*wander, p.Z*13)
	blotch := noise.Gradient(paint.seed+11, p.X*2.4, p.Y*6, p.Z*6)
	fleck := noise.Gradient(paint.seed+12, p.X*14, p.Y*52, p.Z*52)
	blend(grey, .75*birdWay(0, 1, (streak-.06)/.26))
	blend(grey, .65*birdWay(0, 1, (blotch-.12)/.26))
	blend(grey.Scale(.6), .45*birdWay(0, 1, (fleck-.18)/.25))
	blend(maths.RGB(.13, .115, .105), .8*birdWay(0, 1, (p.X-2.60)/.20))
	nostril := math.Hypot((p.X-birdShoeNostril.X)/.070,
		(p.Y-birdShoeNostril.Y)/.016)
	if math.Abs(p.Z) > .10 {
		blend(maths.RGB(.010, .008, .008), 1.3*birdHump(nostril, .8))
	}
	return colour.Scale(1 + .10*noise.Gradient(paint.seed+13, p.X*70,
		p.Y*12, p.Z*12))
}

// birdStarePaint colours a pale eye by the way out from its middle: a small
// pupil, a wide iris with fine spokes, and a dark rim.
type birdStarePaint struct {
	seed uint64
	iris maths.Light
}

// At is the eye's colour on the side p points to from the eye's middle.
func (paint birdStarePaint) At(p maths.Vec) maths.Light {
	way := p.Unit()
	off := math.Acos(math.Min(1, math.Abs(way.Z)))
	switch {
	case off < .36:
		return maths.RGB(.004, .004, .004)
	case off < 1.10:
		spoke := noise.Gradient(paint.seed+14,
			9*math.Atan2(way.Y, way.X), off*3, 0)
		return paint.iris.Scale((1 + .25*spoke) *
			birdWay(1, .55, (off-.75)/.35))
	}
	return maths.RGB(.016, .015, .015)
}

// birdLid is a cap of a ball of radius about nought: the part of it on the
// side of way past share of the radius.
func birdLid(radius, share float64, way maths.Vec) ([]maths.Vec, [][3]int) {
	const rings, sides = 24, 64
	way = way.Unit()
	across := way.Cross(birdAcross).Unit()
	third := way.Cross(across)
	rows := make([][]maths.Vec, rings)
	for i := range rows {
		tilt := math.Acos(share) * float64(i+1) / rings
		rows[i] = make([]maths.Vec, sides)
		for k := range rows[i] {
			turn := 2 * math.Pi * float64(k) / sides
			rows[i][k] = way.Scale(radius * math.Cos(tilt)).
				Add(across.Scale(radius * math.Sin(tilt) * math.Cos(turn))).
				Add(third.Scale(radius * math.Sin(tilt) * math.Sin(turn)))
		}
	}
	return birdTube(rows)
}

// headPlace carries a point in head lengths to where frame holds the skull;
// what lies past the bill's root is stretched by reach.
func (body *birdBody) headPlace(frame skeleton.Frame,
	reach float64) func(maths.Vec) maths.Vec {
	condyle := body.atlasEnd()
	return func(p maths.Vec) maths.Vec {
		if p.X > 1 {
			p.X = 1 + (p.X-1)*reach
		}
		return frame.Apply(condyle.Add(p.Scale(body.measures.head)))
	}
}

// headCoat covers a feathered head: small feathers from the nape to the
// bill, none on the eye, and a tuft at the nape.
func (dress *birdDresser) headCoat(frame skeleton.Frame) {
	body := dress.body
	m := body.measures
	place := body.headPlace(frame, 1)
	rest := birdShoeSkin()
	posed := make([][]maths.Vec, len(rest))
	for i, ring := range rest {
		posed[i] = make([]maths.Vec, len(ring))
		for k, p := range ring {
			posed[i][k] = place(p)
		}
	}
	hide := newBirdHide(posed)
	dress.under = append(dress.under, birdUnder{hide, body.colour("face").
		Scale(.5)})
	plain := birdHide{rings: rest, normals: rest}
	crown, face := body.colour("crown"), body.colour("face")
	contour := m.contour * m.length
	where := func(ring, side float64) maths.Vec {
		p, _ := plain.at(ring, side)
		return p
	}
	colour := func(ring, side float64) maths.Light {
		p := where(ring, side)
		dark := birdHump(p.Y-(.27-.42*(p.X-.79)), .09) *
			birdHump(p.X-.80, .30)
		t := birdWay(0, 1, (p.X-.45)/.5)
		return crown.Scale(1 - t).Add(face.Scale(t)).Scale(1 - .60*dark)
	}
	dress.cover(hide, birdCoat{from: 0, to: birdShoeRings - 1, row: 600,
		stand: .10, rise: .0005, wild: .3,
		long: func(ring, _ float64) float64 {
			return contour * birdShoeFeather *
				birdWay(1.35, .55, ring/birdShoeRings)
		}, colour: colour, fringe: func(ring, side float64) maths.Light {
			return colour(ring, side).Scale(1.5)
		}, edge: .12, bare: func(ring, side float64) bool {
			p := where(ring, side)
			return math.Hypot(p.X-birdShoeEye.X-.02, p.Y-birdShoeEye.Y) <
				birdShoeBare && math.Abs(p.Z) > .1
		}})
	for i := 0; i < 5; i++ {
		ring := 15 + 3*float64(i)
		dress.cover(hide, birdCoat{from: ring, to: ring + .4, row: 700 + i,
			slim: .55, wild: 1, stand: .34, rise: .001,
			long: func(_, _ float64) float64 {
				return contour * (.55 + .07*float64(i))
			}, colour: func(_, _ float64) maths.Light {
				return crown.Scale(.8)
			}, fringe: func(_, _ float64) maths.Light {
				return crown.Scale(1.3)
			}, edge: .10, bare: func(ring, side float64) bool {
				p := where(ring, side)
				return p.Y < .12 || math.Abs(p.Z) > .16
			}})
	}
}

// shoeHead is what a feathered head has that is not feathers: the two halves
// of the bill, the eyes and their lids.
func (body *birdBody) shoeHead(frame skeleton.Frame, seed uint64,
	at maths.Subspace) ([]thing.Thing, []maths.Vec, error) {
	m := body.measures
	place := body.headPlace(frame, m.bill/m.head/birdShoeLength)
	parts, all := []thing.Thing{}, []maths.Vec{}
	add := func(points, rest []maths.Vec, faces [][3]int,
		material *thing.Material) error {
		placed := make([]maths.Vec, len(points))
		for i, p := range points {
			placed[i] = place(p)
		}
		shape, err := mesh.NewWithRestPoints(placed, rest, faces,
			geometry.UnitNormals(placed, faces), true)
		if err != nil {
			return err
		}
		material.Name = body.species.Name + " " + material.Name
		parts = append(parts, thing.Thing{Shape: shape, Material: material,
			Motion: thing.Still(at)})
		all = append(all, placed...)
		return nil
	}
	horn := birdShoePaint{seed: seed, horn: body.colour("bill")}
	for _, half := range []struct {
		name  string
		table []birdBillPoint
		keel  float64
	}{{"upper bill", birdShoeUpper, birdShoeKeel},
		{"lower bill", birdShoeLower, 0}} {
		points, faces := birdShoeHorn(half.table, half.keel)
		if err := add(points, points, faces, &thing.Material{
			Name: half.name, Colour: body.colour("bill"), Gloss: .35,
			Texture: horn}); err != nil {
			return nil, nil, err
		}
	}
	section := birdSectionOf(birdShoeSkull, birdShoeEye.X)
	lift := (birdShoeEye.Y - (section.top+section.low)/2) /
		((section.top - section.low) / 2)
	wide := section.wide * math.Sqrt(1-lift*lift)
	lid := body.colour("face").Scale(.42)
	for _, side := range birdSides {
		out := maths.V(math.Sin(birdShoeEyeOut), 0,
			side.sign*math.Cos(birdShoeEyeOut))
		ahead := maths.V(math.Cos(birdShoeEyeOut), 0,
			-side.sign*math.Sin(birdShoeEyeOut))
		middle := maths.V(birdShoeEye.X, birdShoeEye.Y,
			side.sign*(wide-.066))
		ball, faces := birdBallSkin(birdShoeEyeball)
		upper, upperFaces := birdLid(birdLidOver*birdShoeEyeball,
			birdUpperLid, maths.V(math.Sin(birdScowl),
				math.Cos(birdScowl), 0))
		under, underFaces := birdLid(birdLidOver*birdShoeEyeball,
			birdUnderLid, maths.V(0, -1, 0))
		for _, piece := range []struct {
			points   []maths.Vec
			faces    [][3]int
			material *thing.Material
		}{
			{ball, faces, &thing.Material{Name: "eye " + side.name,
				Colour: body.colour("eye"), Gloss: .7, Index: 1.38,
				Texture: birdStarePaint{seed: seed,
					iris: body.colour("eye")}}},
			{upper, upperFaces, &thing.Material{Name: "upper lid " +
				side.name, Colour: lid}},
			{under, underFaces, &thing.Material{Name: "lower lid " +
				side.name, Colour: lid}},
		} {
			points := make([]maths.Vec, len(piece.points))
			for i, p := range piece.points {
				points[i] = middle.Add(ahead.Scale(p.X)).
					Add(birdUp.Scale(p.Y)).Add(out.Scale(p.Z))
			}
			turned := piece.faces
			if side.sign < 0 { // a mirrored eye's faces run the other way
				turned = make([][3]int, len(piece.faces))
				for i, f := range piece.faces {
					turned[i] = [3]int{f[0], f[2], f[1]}
				}
			}
			if err := add(points, piece.points, turned,
				piece.material); err != nil {
				return nil, nil, err
			}
		}
	}
	return parts, all, nil
}
