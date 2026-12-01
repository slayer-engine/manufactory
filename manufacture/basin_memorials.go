package manufacture

import (
	"math"

	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/texture"
)

type tidalMemorial struct{ king bool }

const (
	monumentStone slot = iota
	monumentCornice
	monumentBase
	monumentBronze
	monumentRough
)

func (row tidalMemorial) made(from seed) (good, error) {
	return row.madeAt(from, "quick")
}

func (row tidalMemorial) madeAt(from seed, detail string) (good, error) {
	around := 48
	if detail == "demo" {
		around = 72
	}
	work := gadgetAssembly{instrumentAssembly: instrumentAssembly{
		fine: cut{around: around},
		object: good{dressed: looks{
			monumentStone:   plain("pale monument stone", .74, .713, .653),
			monumentCornice: plain("worked pale marble", .66, .638, .586),
			monumentBase:    plain("weathered stepped granite", .438, .447, .434),
			monumentBronze:  plain("dark cast bronze", .074, .056, .036),
			monumentRough:   plain("rough pink granite", .541, .48, .429),
		}},
	}}
	if row.king {
		work.object.dressed[monumentStone] = plain("pink granite carving", .68, .589, .527)
		work.object.dressed[monumentCornice] = plain("finished granite of the inscription wall", .46, .396, .342)
		for _, slot := range []slot{monumentStone, monumentRough, monumentCornice} {
			material := work.object.dressed[slot]
			material.Texture = basinStoneTexture{material.Colour, .063}
		}
		kingMemorial(&work, from)
	} else {
		material := work.object.dressed[monumentStone]
		material.Texture = basinStoneTexture{material.Colour, .051}
		jeffersonMemorial(&work)
	}
	if work.trouble != nil {
		return good{}, work.trouble
	}
	return work.object, nil
}

type basinStoneTexture struct {
	base     maths.Light
	variance float64
}

func (stone basinStoneTexture) At(point maths.Vec) maths.Light { return stone.Within(point, 0) }

func (stone basinStoneTexture) Within(point maths.Vec, footprint float64) maths.Light {
	mineral := noise.Gradient(45, point.X*5, point.Y*7, point.Z*5)
	grain := noise.Gradient(51, point.X*73, point.Y*73, point.Z*73)
	tone := 1 + stone.variance*(mineral*texture.Detail(footprint, .16)+grain*texture.Detail(footprint, .014))
	return stone.base.Scale(tone)
}

func monumentRound(b *gadgetAssembly, at maths.Vec, role slot, profile ...[2]float64) {
	b.turned(maths.NewSubspace(at, maths.Identity, 1), role, profile...)
}

func monumentDisc(b *gadgetAssembly, y, r, h float64, role slot) {
	monumentRound(b, maths.V(0, y, 0), role, [2]float64{0, 0}, [2]float64{r, 0},
		[2]float64{r, h}, [2]float64{0, h})
}

func jeffersonMemorial(b *gadgetAssembly) {
	const floor = 4.05
	const colTop = 16.91
	for step := range 21 {
		monumentDisc(b, -.15+float64(step)*.2, 26.35-float64(step)*.235, .2, monumentBase)
	}
	monumentDisc(b, floor, 21.70, .27, monumentStone)
	monumentDisc(b, floor+.27, 20.56, .14, monumentCornice)
	for i := range 26 {
		a := (float64(i) + .5) * fullTurn / 26
		ionicColumn(b, maths.V(19.25*math.Sin(a), floor+.41, -19.25*math.Cos(a)), colTop, 1)
	}
	// The four large openings pierce the inner room, behind a distinct
	// outer colonnade. Cast bronze remains visible on the north axis.
	for quarter := range 4 {
		angle := (float64(quarter)*90 + 19) * maths.Degree
		frame := maths.NewSubspace(maths.V(0, 11.0, 0),
			maths.Rotation(maths.YAxis, -angle).Then(maths.Rotation(maths.XAxis, math.Pi/2)), 1)
		b.add(mechanismSolid{Kind: "ring", Radius: 15.99, Bore: 14.62, Length: 13.10, SweepDeg: 53}, frame, monumentStone)
		for c := range 4 {
			local := (float64(c) - 1.5) * 2.02
			turn := float64(quarter) * math.Pi / 2
			at := maths.V(local, floor+.38, -15.25)
			at = maths.Rotation(maths.YAxis, turn).Out(at)
			ionicColumn(b, at, colTop, .55)
		}
	}
	monumentDisc(b, colTop, 20.55, .34, monumentCornice)
	monumentDisc(b, colTop+.34, 20.10, 1.27, monumentStone)
	monumentDisc(b, colTop+1.61, 20.68, .57, monumentCornice)
	monumentDisc(b, colTop+2.18, 18.65, .55, monumentStone)
	monumentRound(b, maths.V(0, colTop+2.73, 0), monumentStone,
		[2]float64{0, 0}, [2]float64{18.30, 0}, [2]float64{18.16, .54},
		[2]float64{17.35, 2.14}, [2]float64{15.91, 3.85}, [2]float64{13.70, 5.39},
		[2]float64{10.95, 6.66}, [2]float64{7.50, 7.63}, [2]float64{4.02, 8.15},
		[2]float64{1.67, 8.31}, [2]float64{0, 8.36})
	northPortico(b, floor, colTop)
	jeffersonBronze(b, floor+.42)
}

func ionicColumn(b *gadgetAssembly, at maths.Vec, top, mass float64) {
	h := top - at.Y
	monumentRound(b, at, monumentStone, [2]float64{0, 0}, [2]float64{.91 * mass, 0},
		[2]float64{.91 * mass, .21}, [2]float64{.79 * mass, .33}, [2]float64{.83 * mass, .44},
		[2]float64{.73 * mass, .59}, [2]float64{.70 * mass, 1.18}, [2]float64{.69 * mass, 4.40},
		[2]float64{.565 * mass, h - .67}, [2]float64{.65 * mass, h - .53},
		[2]float64{.79 * mass, h - .31}, [2]float64{.79 * mass, h - .15}, [2]float64{0, h - .15})
	b.box(1.61*mass, .24, 1.34*mass, at.Add(maths.V(-.805*mass, h-.24, -.67*mass)), monumentCornice)
	for _, hand := range []float64{-1, 1} {
		centre := at.Add(maths.V(hand*.645*mass, h-.42, -.57*mass))
		b.add(mechanismSolid{Kind: "ring", Radius: .27 * mass, Bore: .125 * mass, Length: .24 * mass},
			maths.NewSubspace(centre, maths.Identity, 1), monumentCornice)
	}
}

func northPortico(b *gadgetAssembly, floor, columnTop float64) {
	// Two flights and a landing follow the surveyed rise from the basin.
	// The slabs continue through the soil where the DTM averages the treads.
	graniteStairs(b, 62, 14, -50.0, -39.1, -1.18, 1.74)
	b.box(62, .31, 8.25, maths.V(-31, -1.49, -58.25), monumentBase)
	b.box(58, .30, 3.14, maths.V(-29, 1.48, -39.15), monumentBase)
	graniteStairs(b, 39.6, 11, -36.05, -27.48, 1.83, floor+.40)
	b.box(31.4, .46, 16.15, maths.V(-15.7, floor-.05, -29.9), monumentBase)
	for i := range 8 {
		ionicColumn(b, maths.V((float64(i)-3.5)*3.76, floor+.41, -28.18), columnTop, 1)
	}
	for _, side := range []float64{-1, 1} {
		for _, depth := range []float64{-24.48, -20.70} {
			ionicColumn(b, maths.V(side*13.16, floor+.41, depth), columnTop, 1)
		}
	}
	b.box(31.6, .45, 16.8, maths.V(-15.8, columnTop, -30.2), monumentCornice)
	b.box(30.8, 1.34, 16.3, maths.V(-15.4, columnTop+.45, -29.84), monumentStone)
	b.box(32.2, .37, 16.65, maths.V(-16.1, columnTop+1.79, -30.16), monumentCornice)
	base := columnTop + 2.16
	tri := func(z, over float64) []maths.Vec {
		return []maths.Vec{maths.V(-16-over, base, z), maths.V(16+over, base, z), maths.V(0, base+5.64+over, z)}
	}
	b.add(alfaLoft{[][]maths.Vec{tri(-29.89, 0), tri(-13.57, 0)}}, maths.Local(), monumentStone)
	for _, side := range []float64{-1, 1} {
		p := maths.V(side*16.06, base, -30.075)
		q := maths.V(0, base+5.67, -30.075)
		b.rod(p, q, .22, monumentCornice)
	}
	for i, torso := range []float64{1.15, 1.79, 2.14, 1.74, 1.17} {
		x := (float64(i) - 2) * 2.05
		tunic := maths.V(x, base+.55, -30.04)
		b.rod(tunic, tunic.Add(maths.V(.10, torso, -.05)), .29, monumentCornice)
		b.rod(tunic.Add(maths.V(.10, torso-.05, -.09)), tunic.Add(maths.V(.11, torso+.29, -.09)), .174, monumentCornice)
		b.rod(tunic.Add(maths.V(.2, torso*.85, -.07)), tunic.Add(maths.V(.67, torso*.69, -.08)), .12, monumentCornice)
	}
}

func graniteStairs(b *gadgetAssembly, width float64, steps int, start, end, low, high float64) {
	depth := (end - start) / float64(steps)
	rise := (high - low) / float64(steps)
	for i := range steps {
		y := low + (float64(i)+1)*rise
		b.box(width, rise+.215, depth+.03, maths.V(-width/2, y-rise-.215, start+float64(i)*depth), monumentBase)
	}
}

func jeffersonBronze(b *gadgetAssembly, floor float64) {
	b.box(2.47, 1.36, 2.18, maths.V(-1.235, floor, -1.09), monumentBase)
	stand := floor + 1.36
	for _, x := range []float64{-.43, .46} {
		b.rod(maths.V(x, stand, -.08), maths.V(x*.78, stand+2.39, .08), .29, monumentBronze)
	}
	monumentRound(b, maths.V(0, stand+1.94, .11), monumentBronze, [2]float64{0, 0}, [2]float64{.70, 0},
		[2]float64{.76, .62}, [2]float64{.71, 1.42}, [2]float64{.83, 2.55},
		[2]float64{.52, 2.97}, [2]float64{.27, 3.1}, [2]float64{.29, 3.30}, [2]float64{.0, 3.30})
	b.rod(maths.V(-.73, stand+4.31, .15), maths.V(-.98, stand+2.39, -.31), .233, monumentBronze)
	b.rod(maths.V(.68, stand+4.31, .11), maths.V(.79, stand+2.82, -.41), .22, monumentBronze)
	monumentRound(b, maths.V(-.05, stand+4.91, -.032), monumentBronze, [2]float64{0, 0},
		[2]float64{.27, 0}, [2]float64{.344, .22}, [2]float64{.40, .47}, [2]float64{.32, .74}, [2]float64{0, .88})
}

func kingMemorial(b *gadgetAssembly, from seed) {
	// Continue the plaza below its paving grade. The shore around the
	// terrace falls away in the terrain model, exposing its foundation.
	monumentRound(b, maths.V(0, -2.30, 0), monumentBase,
		[2]float64{0, 0}, [2]float64{19.7, 0},
		[2]float64{19.1, .64}, [2]float64{17.75, 2.10},
		[2]float64{17.75, 2.30}, [2]float64{0, 2.30})
	for _, side := range []float64{-1, 1} {
		block := graniteBlockOf(from.sprout(21, int(side+1)), side, 7.5, 8.2, 6.4)
		at := maths.NewSubspace(maths.V(side*6.02, -.17, 15.1),
			maths.Rotation(maths.YAxis, side*.067), 1)
		b.add(block, at, monumentRough)
		for i := range 19 {
			angle := side * (.31 + .049*float64(i))
			r := 32.0
			x := r * math.Sin(angle)
			z := 31.5 - r*math.Cos(angle)
			pose := maths.NewSubspace(maths.V(x, -.08, z+12.8), maths.Rotation(maths.YAxis, angle), 1)
			b.boxAt(1.55, 2.15-.047*float64(i), .61, maths.V(-.775, 0, -.305), pose, monumentCornice)
			b.boxAt(1.55, .075, .71, maths.V(-.775, 2.15-.047*float64(i), -.355), pose, monumentRough)
		}
	}
	work := carvedStone{}
	b.add(work, maths.Local(), monumentStone)
}

type graniteBlock [][4]float64

func (rings graniteBlock) skin(cut) surface {
	var points [][]maths.Vec
	for _, ring := range rings {
		x, y, z, offset := ring[0], ring[1], ring[2], ring[3]
		points = append(points, []maths.Vec{
			maths.V(offset-x*.94, y, -z*.75), maths.V(offset-x*.19, y+.46, -z),
			maths.V(offset+x*.63, y+.2, -z*.89), maths.V(offset+x, y+.06, -z*.24),
			maths.V(offset+x*.85, y-.23, z*.84), maths.V(offset+x*.08, y+.39, z),
			maths.V(offset-x*.88, y, z*.79), maths.V(offset-x, y-.13, z*.17),
		})
	}
	return geometry.Loft[face](points)
}

func graniteBlockOf(from seed, side, w, h, d float64) graniteBlock {
	var rock graniteBlock
	for i, level := range []float64{0, .16, .49, .79, 1} {
		f := 1 - .31*level + from.swing(5, i, 0)*.067
		rock = append(rock, [4]float64{w * .5 * f, level * h, d * .5 * f, -side * w * .5 * (1 - f)})
	}
	return rock
}

type carvedStone struct{}

func (carvedStone) normals(skin surface) [][3]maths.Vec {
	return geometry.Creased(skin)
}

func (carvedStone) skin(cut) surface {
	const across, up = 106, 152
	p := func(i, j int) maths.Vec {
		y := 9.11 * float64(j) / up
		u := 2*float64(i)/across - 1
		w := 3.29 - .032*y + .12*math.Sin(y*.93)
		x := u * w
		z := -1.85 - stoneFigureDepth(x, y) - .16*math.Pow(math.Abs(u), 14)*math.Sin(y*3.5)
		return maths.V(x, y, z)
	}
	back := func(v maths.Vec) maths.Vec { return maths.V(v.X, v.Y, 2.23+.24*math.Cos(v.Y*.66)) }
	var walls surface
	for j := range up {
		for i := range across {
			a, b, c, d := p(i, j), p(i+1, j), p(i+1, j+1), p(i, j+1)
			walls = geometry.Quad(walls, d, c, b, a)
			walls = geometry.Quad(walls, back(a), back(b), back(c), back(d))
			if i == 0 {
				walls = geometry.Quad(walls, a, back(a), back(d), d)
			}
			if i == across-1 {
				walls = geometry.Quad(walls, b, c, back(c), back(b))
			}
			if j == 0 {
				walls = geometry.Quad(walls, a, b, back(b), back(a))
			}
			if j == up-1 {
				walls = geometry.Quad(walls, d, back(d), back(c), c)
			}
		}
	}
	return outwardMechanismSkin(walls)
}

// The portrait is cut as one relief in the granite. The brows, cheek
// bones, nose, moustache, jacket folds and crossed hands share its surface.
func stoneFigureDepth(x, y float64) float64 {
	g := func(cx, cy, rx, ry float64) float64 {
		u, v := (x-cx)/rx, (y-cy)/ry
		return math.Exp(-u*u - v*v)
	}
	line := func(x0, y0, x1, y1, radius float64) float64 {
		dx, dy := x1-x0, y1-y0
		t := min(1, max(0, ((x-x0)*dx+(y-y0)*dy)/(dx*dx+dy*dy)))
		u, v := x-x0-t*dx, y-y0-t*dy
		return math.Exp(-(u*u + v*v) / (radius * radius))
	}
	var depth float64
	depth += .82*g(0, 3.7, 1.52, 2.45) + .62*g(0, 5.92, 1.42, .77)
	depth += .98*g(0, 7.79, .79, .92) + .42*g(0, 8.22, .69, .41) + .46*g(0, 7.23, .56, .52)
	depth += .36*g(0, 6.89, .42, .40) + .345*g(0, 7.73, .22, .32) + .21*g(0, 7.55, .26, .15)
	depth += .10*g(0, 7.24, .30, .075) - .043*g(0, 7.31, .29, .039)
	depth += .095*g(0, 7.39, .305, .084) - .035*g(0, 7.48, .14, .061)
	for _, hand := range []float64{-1, 1} {
		depth += .24*g(hand*.51, 7.59, .235, .34) + .16*g(hand*.57, 7.28, .20, .42)
		depth -= .10 * g(hand*.34, 7.91, .205, .10)
		depth += .080 * g(hand*.35, 7.90, .145, .056)
		depth += .092*g(hand*.32, 8.045, .23, .099) + .205*g(hand*.74, 7.69, .15, .255)
		depth += .39 * line(hand*1.53, 5.77, hand*1.37, 4.57, .48)
		depth += .18 * line(hand*.36, 6.58, hand*.64, 5.55, .15)
		depth -= .058 * line(hand*.71, 6.10, hand*.20, 4.26, .102)
	}
	firstArm := .39 * line(-1.24, 4.48, .94, 5.19, .36)
	secondArm := .38 * line(1.28, 4.46, -.98, 4.88, .34)
	depth += max(firstArm, secondArm) + .22*min(firstArm, secondArm)
	depth += .215*g(-.99, 4.89, .395, .215) + .235*g(.95, 5.19, .38, .215)
	depth -= .065 * line(0, 6.59, -.04, 5.4, .087)
	return depth
}
