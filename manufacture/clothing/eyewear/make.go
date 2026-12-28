package eyewear

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// frontGrain is the side of the cells a front is found in, in millimetres,
// and frontReach the step its way out is measured by.
const (
	frontGrain = .42
	frontReach = .05
	// frontEdge is the cosine of the least turn, about 18 degrees, that is an
	// edge on a front with cut ones.
	frontEdge = .95
)

// or is the first stuff that was said.
func or(all ...*Stuff) Stuff {
	for _, one := range all {
		if one != nil {
			return *one
		}
	}
	return Stuff{Metal: "steel"}
}

// Things are the glasses to draw. Carry takes a place on the head at rest to
// where the pose has it; it must be a turn and a move and nothing else.
func (made *Glasses) Things(carry func(maths.Vec) maths.Vec) ([]thing.Thing, error) {
	parts, err := made.Parts()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", made.Row.Name, err)
	}
	var all []thing.Thing
	for _, part := range parts {
		if len(part.Each) > 0 {
			many, err := part.scattered(carry)
			if err != nil {
				return nil, err
			}
			all = append(all, many...)
			continue
		}
		count := len(part.Shape.Points)
		points, out := make([]maths.Vec, count), make([]maths.Vec, count)
		for i, at := range part.Shape.Points {
			points[i] = carry(at)
			out[i] = carry(at.Add(part.Shape.Out[i])).Sub(points[i])
		}
		body, err := mesh.NewWithRestPoints(points, part.Shape.Points, part.Shape.Faces, out, true)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", part.Stuff.Name, err)
		}
		one := thing.Thing{Shape: body, Material: part.Stuff}
		// a coating is far too thin to shade the eyes, and a renderer
		// would have a metal one stop a lamp as tin does
		one.Attrs.Clear = part.Stuff.Metal != nil && part.Stuff.Through > 0
		all = append(all, one)
	}
	return all, nil
}

// Part is one closed piece of a pair, as it lies on the head at rest. With
// Each it is a small thing that there are many of, and those are their places.
type Part struct {
	Stuff *thing.Material
	Shape *solid.Shape
	Each  []maths.Subspace
}

// Points are every place of a part, on the head at rest.
func (part Part) Points() []maths.Vec {
	if len(part.Each) == 0 {
		return part.Shape.Points
	}
	var all []maths.Vec
	for _, one := range part.Each {
		all = append(all, part.Shape.Set(one.Origin, one.Orientation, one.Scale).Points...)
	}
	return all
}

// scattered is a part there are many of, to draw, each where it is carried.
func (part Part) scattered(carry func(maths.Vec) maths.Vec) ([]thing.Thing, error) {
	body, err := mesh.NewWithRestPoints(part.Shape.Points, part.Shape.Points, part.Shape.Faces, part.Shape.Out, true)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", part.Stuff.Name, err)
	}
	var all []thing.Thing
	for _, one := range part.Each {
		at := carry(one.Origin)
		way := func(to maths.Vec) maths.Vec { return carry(one.Origin.Add(to)).Sub(at) }
		turn := maths.Orientation{X: way(one.Orientation.X), Y: way(one.Orientation.Y), Z: way(one.Orientation.Z)}
		all = append(all, thing.Thing{Shape: body, Material: part.Stuff, Motion: thing.Still(maths.NewSubspace(at, turn, one.Scale))})
	}
	return all, nil
}

// Parts are the pieces of the pair.
func (made *Glasses) Parts() ([]Part, error) {
	var all []Part
	add := func(part string, stuff *thing.Material, err error, shapes ...*solid.Shape) error {
		if err != nil {
			return fmt.Errorf("%s: %w", part, err)
		}
		for _, shape := range shapes {
			all = append(all, Part{Stuff: stuff, Shape: shape})
		}
		return nil
	}
	parts := made.Row.Made
	for _, one := range made.fronts() {
		stuff, err := one.stuff.material(made.Row.Name + " " + one.name)
		if err := add(one.name, stuff, err, one.shape); err != nil {
			return nil, err
		}
	}
	for _, one := range []struct {
		name   string
		stuff  Stuff
		shapes []*solid.Shape
	}{
		{"arm", or(parts.Temple, parts.Back, &parts.Front), made.temples()},
		{"arm tip", or(parts.Tips, parts.Temple, &parts.Front), made.tips()},
		{"hinge", or(parts.Hinge), made.hinges()},
		{"block", or(parts.Block), made.blocks()},
		{"nose pad", or(parts.Pads, &Stuff{Colour: [3]float64{.80, .78, .74}, Clear: true}), made.wirePads()},
		{"pad wire", parts.Front, made.padWires()},
	} {
		stuff, err := one.stuff.material(made.Row.Name + " " + one.name)
		if err := add(one.name, stuff, err, one.shapes...); err != nil {
			return nil, err
		}
	}
	small, err := made.small()
	if err != nil {
		return nil, err
	}
	all = append(all, small...)
	if coats := made.coats(); len(coats) > 0 {
		if err := add("coating", made.coat(), nil, coats...); err != nil {
			return nil, err
		}
	}
	glass, err := made.glass()
	return all, add("lens", glass, err, made.lenses()...)
}

// small is what a pair has many of: its flowers and its screws.
func (made *Glasses) small() ([]Part, error) {
	var all []Part
	if row := made.Row.Made.Flowers; row != nil {
		petal, err := row.Petal.material(made.Row.Name + " petals")
		if err != nil {
			return nil, err
		}
		stone, err := row.Stone.material(made.Row.Name + " stones")
		if err != nil {
			return nil, err
		}
		flat, round := blossom()
		each := made.flowers()
		all = append(all, Part{petal, flat, each}, Part{stone, round, each})
	}
	if made.Row.Rim.None {
		stuff, err := or(made.Row.Made.Hinge).material(made.Row.Name + " screws")
		if err != nil {
			return nil, err
		}
		all = append(all, Part{stuff, screw(made.front.unit), made.screws()})
	}
	return all, nil
}

// How a rimless pair is held together, in millimetres. Picked.
const (
	screwWide = 1.25 // a screw's radius
	screwHigh = .75
	onGlass   = 4.2 // how far a bar goes in over a lens from its edge
	inGlass   = 1.9 // and where in from the edge its screw is
	barAhead  = 1.2 // of the middle of a lens's edge: just on its face
)

// screw is a small domed head with a slot's worth cut off its top, face up z.
func screw(unit float64) *solid.Shape {
	wide, high := unit*screwWide, unit*screwHigh
	shape := solid.Turned([][2]float64{{0, -high}, {wide, -high}, {wide, .45 * high}, {.62 * wide, high}, {0, high}}, 24)
	// it is turned about y, and faces z
	return shape.Set(maths.Vec{}, maths.About(maths.XAxis, math.Pi/2), 1)
}

// screws are where a rimless pair's lenses are held: at each end of the
// bridge, and by each hinge.
func (made *Glasses) screws() []maths.Subspace {
	one, row := made.front, made.Row
	var all []maths.Subspace
	inner := one.unit * (row.Lens.Bridge/2 + inGlass)
	for _, sign := range signs {
		for _, at := range [2][2]float64{{inner, one.arched(inner, row.Bridge.High)}, {one.end - one.unit*(endOut+inGlass), one.unit * row.Hinge}} {
			flat := maths.V(sign*at[0], at[1], one.bulge(at[0]-one.middle, at[1])+one.unit*(barAhead+rimlessBar))
			way := func(to maths.Vec) maths.Vec { return made.turn.Out(one.turned(flat, to)) }
			all = append(all, maths.NewSubspace(made.placed(flat),
				maths.Orientation{X: way(maths.XAxis), Y: way(maths.YAxis), Z: way(maths.ZAxis)}, 1))
		}
	}
	return all
}

// layer is one colour of a front.
type layer struct {
	name  string
	stuff Stuff
	shape *solid.Shape
}

// fronts is the front, in one piece, in two layers, or with brows of their own.
func (made *Glasses) fronts() []layer {
	if brow := made.Row.Made.Brow; brow != nil {
		return []layer{
			{"front", made.Row.Made.Front, made.milled(func(at maths.Vec, far float64) float64 { return max(far, -made.front.browed(brow, at)) })},
			{"brow", brow.Stuff, made.milled(func(at maths.Vec, far float64) float64 { return max(far, made.front.browed(brow, at)) })},
		}
	}
	if stuff := made.Row.Made.Bridge; stuff != nil {
		return []layer{
			{"front", made.Row.Made.Front, made.milled(func(at maths.Vec, far float64) float64 { return max(far, made.front.parted(at)) })},
			{"bridge", *stuff, made.milled(func(at maths.Vec, _ float64) float64 { return made.front.barred(at) })},
		}
	}
	if made.Row.Made.Back == nil {
		return []layer{{"front", made.Row.Made.Front, made.milled(func(_ maths.Vec, far float64) float64 { return far })}}
	}
	const deep = .12 // of its depth: how far behind the middle the layers meet
	middle := -deep * made.front.unit * made.Row.Rim.Deep
	return []layer{
		{"front", made.Row.Made.Front, made.milled(func(at maths.Vec, far float64) float64 { return max(far, middle-at.Z) })},
		{"back of the front", *made.Row.Made.Back, made.milled(func(at maths.Vec, far float64) float64 { return max(far, at.Z-middle) })},
	}
}

// parted takes the bridge out of a front whose bridge is of something else,
// and leaves the pads that are under it.
func (one *front) parted(at maths.Vec) float64 {
	bridge := one.row.Bridge
	band := one.unit*(bridge.Thick/2+bridgeRun) - math.Abs(at.Y-one.arched(at.X, bridge.High))
	return min(one.gap()-math.Abs(at.X), band)
}

// gap is half of what there is between the two rims.
func (one *front) gap() float64 { return one.unit * (one.row.Lens.Bridge/2 - one.row.Rim.Nose) }

// barred is how far a place is outside a round bar in a bridge's place, that
// goes a little way into the front at each end.
func (one *front) barred(at maths.Vec) float64 {
	const into = 2.2 // millimetres
	bridge := one.row.Bridge
	off := math.Hypot(at.Y-one.arched(at.X, bridge.High), at.Z) - one.unit*bridge.Thick/2
	return max(off, math.Abs(at.X)-one.gap()-one.unit*into)
}

// browed is how far a place of the flat front is outside its brows.
func (one *front) browed(brow *Brow, at maths.Vec) float64 {
	aside := math.Abs(at.X) - one.middle
	round := math.Atan2(at.Y/one.row.Lens.High, aside/one.row.Lens.Wide) * 180 / math.Pi
	return max(brow.From-round, round-brow.To) * math.Pi / 180 * math.Hypot(aside, at.Y)
}

// milled is the skin of the front, or of what a cut leaves of it, on the head.
func (made *Glasses) milled(cut func(at maths.Vec, far float64) float64) *solid.Shape {
	one := made.front
	column := func(x, y float64) solid.Column {
		down := one.column(x, y)
		return func(z float64) float64 { return cut(maths.V(x, y, z), down(z)) }
	}
	field := func(at maths.Vec) float64 { return column(at.X, at.Y)(at.Z) }
	points, faces := solid.Contour(column, one.box(), one.unit*frontGrain)
	on, out := solid.Polished(field, points, one.unit*frontReach)
	sharp := one.row.Bevel > 0
	if sharp {
		on, out, faces = solid.Creased(field, points, faces, one.box(), one.unit*frontGrain)
	}
	shape := &solid.Shape{Faces: faces}
	for i, at := range on {
		shape.Points = append(shape.Points, made.placed(at))
		shape.Out = append(shape.Out, made.turn.Out(one.turned(at, out[i])))
	}
	if shape = solid.Tidied(shape); sharp {
		shape = solid.Sharpened(shape, frontEdge)
	}
	return shape
}

// temples are the two arms.
func (made *Glasses) temples() []*solid.Shape {
	var both []*solid.Shape
	temple := made.Row.Temple
	for _, path := range made.arms {
		both = append(both, solid.Sweep(path, maths.XAxis,
			func(share float64) solid.Section { return temple.section(made.front.unit, share) }, temple.Sharp))
	}
	return both
}

// tips are the sleeves on the ends of wire arms.
func (made *Glasses) tips() []*solid.Shape {
	temple := made.Row.Temple
	if temple.Tips == 0 {
		return nil
	}
	var both []*solid.Shape
	for _, path := range made.arms {
		first, long := len(path)-1, 0.0
		for first > 0 && long < made.front.unit*temple.Tips {
			long += path[first].Sub(path[first-1]).Len()
			first--
		}
		both = append(both, solid.Sweep(path[first:], maths.XAxis, func(share float64) solid.Section {
			// picked: a sleeve swells soon after it begins
			cut := temple.section(made.front.unit, 1)
			swell := 1 + 1.1*maths.Smooth(0, .5, share)
			return solid.Section{Side: cut.Side * (1 + .5*swell), Up: cut.Up * (1 + .5*swell)}
		}, 0))
	}
	return both
}

// hinges are the knuckles each arm turns on.
func (made *Glasses) hinges() []*solid.Shape {
	var both []*solid.Shape
	one, unit := made.front, made.front.unit
	const steps, radius = 24, 1.15 // places down a pin, and millimetres
	high := .9 * made.Row.Temple.High / 2
	for _, sign := range signs {
		x := sign * (one.end - unit*(made.Row.Temple.Thick+radius*.8))
		var pin []maths.Vec
		for k := range steps + 1 {
			y := made.Row.Hinge + high*(2*float64(k)/steps-1)
			pin = append(pin, made.placed(maths.V(x, unit*y, -unit*(made.Row.Rim.Deep/2+endBack))))
		}
		both = append(both, solid.Sweep(pin, maths.XAxis, func(share float64) solid.Section {
			// three knuckles, with a line between each and the next
			gap := math.Min(math.Abs(share-1./3), math.Abs(share-2./3))
			size := unit * radius * (1 - .3*math.Exp(-math.Pow(gap/.03, 2)))
			return solid.Section{Side: size, Up: size}
		}, 0))
	}
	return both
}

// blocks are the metal let into the two ends of a front, a hair proud of it.
func (made *Glasses) blocks() []*solid.Shape {
	if made.Row.Made.Block == nil {
		return nil
	}
	const wide, proud, steps = 3.4, .35, 4 // millimetres, and places along it
	one, unit := made.front, made.front.unit
	var both []*solid.Shape
	for _, sign := range signs {
		from, to := made.Row.Rim.Deep/2+proud, -made.Row.Rim.Deep/2-endBack*.8
		var path []maths.Vec
		for k := range steps + 1 {
			z := from + (to-from)*float64(k)/steps
			path = append(path, made.placed(maths.V(sign*(one.end-unit*(wide/2-proud)), unit*made.Row.Hinge, unit*z)))
		}
		both = append(both, solid.Sweep(path, maths.XAxis, func(float64) solid.Section {
			return solid.Section{Side: unit * wide / 2, Up: unit * (made.Row.Temple.High/2 + .4 + proud)}
		}, .22))
	}
	return both
}

// wirePads are the soft pads of a wire front. A moulded front has its own.
func (made *Glasses) wirePads() []*solid.Shape {
	var both []*solid.Shape
	for _, rest := range made.front.pads {
		if rest == nil || !made.Row.Rim.Wire {
			continue
		}
		var ways [3]maths.Vec
		for n, way := range rest.ways {
			ways[n] = made.turn.Out(way)
		}
		both = append(both, solid.Ball(made.at.Add(made.turn.Out(rest.middle)), ways, rest.half))
	}
	return both
}

// padWires are the wires a wire front holds its pads by: back from the rim
// and round to the pad.
func (made *Glasses) padWires() []*solid.Shape {
	var both []*solid.Shape
	unit := made.front.unit
	for k, rest := range made.front.pads {
		if rest == nil || !made.Row.Rim.Wire {
			continue
		}
		from, to := rest.root, rest.middle.Add(rest.ways[0].Scale(rest.half[0]*.6))
		out := maths.V(signs[k], 0, 0)
		one := from.Add(maths.V(0, unit*1.5, -unit*4)).Add(out.Scale(unit))
		two := to.Add(rest.ways[0].Scale(unit * 3.5)).Add(maths.V(0, 0, -unit*2))
		var path []maths.Vec
		const steps = 18
		for step := range steps + 1 {
			t := float64(step) / steps
			left := 1 - t
			at := from.Scale(left * left * left).Add(one.Scale(3 * t * left * left)).
				Add(two.Scale(3 * t * t * left)).Add(to.Scale(t * t * t))
			path = append(path, made.at.Add(made.turn.Out(at)))
		}
		both = append(both, solid.Sweep(path, maths.V(.2, .9, .4),
			func(float64) solid.Section { return solid.Section{Side: unit * .45, Up: unit * .45} }, 0))
	}
	return both
}
