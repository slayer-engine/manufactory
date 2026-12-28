package assess

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The sizes of the net a floor is laid on, in metres.
const (
	groundPitch = .005 // a cell: a gap is known to about this
	groundMost  = 12e6 // cells, past which they are made bigger
	groundFlat  = .035 // over the floor and still the floor: a rug, a plate
	groundBand  = .03  // how high one layer is over it
	groundRoom  = .3   // m2, the least floor an animal is stood on
	groundSunk  = .03  // a paw is in a hole when it goes down this far
	groundHole  = .12  // wider than this a hole is not a paw's trouble
	groundTile  = .5   // places nearer together than this are one
	groundOpen  = 80   // half cells of room at which nothing is in the way
	groundLeast = 3    // cells along an edge before it is said
	groundReach = .35  // a head goes this far past where its feet may be
)

// ground is a floor as a net of cells: how high its top is in each, and which
// layers over it have something in them.
type ground struct {
	animal     Animal
	low        maths.Vec
	level      float64
	pitch      float64
	wide, long int
	layers     int
	top        []float32
	full       []uint32 // a bit for each layer
}

// newGround is a floor with nothing on it yet, and nothing under it.
func newGround(floor WaysFloor, animal Animal) *ground {
	size := floor.Area.Max.Sub(floor.Area.Min)
	pitch := max(groundPitch, math.Sqrt(size.X*size.Z/groundMost))
	made := &ground{animal: animal, low: floor.Area.Min, level: floor.Level,
		pitch: pitch, wide: int(size.X/pitch) + 1, long: int(size.Z/pitch) + 1,
		layers: int(math.Ceil((animal.Ears+groundBand)/groundBand)) + 1}
	made.top = make([]float32, made.wide*made.long)
	made.full = make([]uint32, len(made.top))
	for i := range made.top {
		made.top[i] = float32(math.Inf(-1))
	}
	return made
}

// around is the space the net is about.
func (g *ground) around() maths.Box {
	return maths.NewBox(
		maths.V(g.low.X, g.level-waysDeep, g.low.Z),
		maths.V(g.low.X+float64(g.wide)*g.pitch,
			g.level+groundFlat+float64(g.layers)*groundBand,
			g.low.Z+float64(g.long)*g.pitch))
}

// lay lays a part on the net.
func (g *ground) lay(value any) {
	var faces [][3]maths.Vec
	var fields []Field
	switch part := value.(type) {
	case LookPart:
		faces, fields = part.Faces, part.Fields
	case SolidPart:
		faces, fields = part.Faces, part.Fields
	}
	around := g.around()
	for _, face := range faces {
		g.face(face, around, false)
	}
	for _, field := range fields {
		g.field(field, field.box(), around)
	}
}

// face marks every cell a triangle goes through, cutting it across its longest
// side until the pieces are no bigger than a cell. A piece that is known to be
// within the net is not asked again.
func (g *ground) face(face [3]maths.Vec, around maths.Box, within bool) {
	if !within {
		box := boxed([][3]maths.Vec{face})
		if apart(box, around) > 0 {
			return
		}
		within = holds(around, box.Min) && holds(around, box.Max)
	}
	longest, side := 0.0, 0
	for k := range face {
		along := face[(k+1)%len(face)].Sub(face[k])
		if long := along.Dot(along); long > longest {
			longest, side = long, k
		}
	}
	if longest < g.pitch*g.pitch {
		for _, corner := range face {
			g.mark(corner)
		}
		return
	}
	next := (side + 1) % len(face)
	cut := face[side].Add(face[next]).Scale(.5)
	first, second := face, face
	first[next], second[side] = cut, cut
	g.face(first, around, within)
	g.face(second, around, within)
}

// field marks every cell the skin of a field goes through, cutting its box in
// two until it is no bigger than a cell.
func (g *ground) field(field Field, box, around maths.Box) {
	if apart(box, around) > 0 {
		return
	}
	size, centre := box.Max.Sub(box.Min), middle(box)
	if math.Abs(field.distance(centre)) > size.Len()/2 {
		return
	}
	first, second := box, box
	switch longest := max(size.X, size.Y, size.Z); {
	case longest < g.pitch:
		g.mark(centre)
		return
	case longest == size.X:
		first.Max.X, second.Min.X = centre.X, centre.X
	case longest == size.Y:
		first.Max.Y, second.Min.Y = centre.Y, centre.Y
	default:
		first.Max.Z, second.Min.Z = centre.Z, centre.Z
	}
	g.field(field, first, around)
	g.field(field, second, around)
}

// mark puts one place of a skin on the net.
func (g *ground) mark(p maths.Vec) {
	i, k := int(math.Floor((p.X-g.low.X)/g.pitch)),
		int(math.Floor((p.Z-g.low.Z)/g.pitch))
	if i < 0 || k < 0 || i >= g.wide || k >= g.long {
		return
	}
	at, over := k*g.wide+i, p.Y-g.level
	if over <= groundFlat {
		g.top[at] = max(g.top[at], float32(over))
		return
	}
	if layer := int((over - groundFlat) / groundBand); layer < g.layers {
		g.full[at] |= 1 << layer
	}
}

// place is where a cell is, on the floor.
func (g *ground) place(at int) maths.Vec {
	return maths.V(g.low.X+(float64(at%g.wide)+.5)*g.pitch, g.level,
		g.low.Z+(float64(at/g.wide)+.5)*g.pitch)
}

// beside calls for each cell next to one, across an edge.
func (g *ground) beside(at int, call func(next int)) {
	i, k := at%g.wide, at/g.wide
	if i > 0 {
		call(at - 1)
	}
	if i < g.wide-1 {
		call(at + 1)
	}
	if k > 0 {
		call(at - g.wide)
	}
	if k < g.long-1 {
		call(at + g.wide)
	}
}

// patches are the pieces that some cells make, each as its cells.
func (g *ground) patches(in func(at int) bool) [][]int {
	seen := make([]bool, len(g.top))
	var made [][]int
	for at := range g.top {
		if seen[at] || !in(at) {
			continue
		}
		seen[at] = true
		patch := []int{at}
		for n := 0; n < len(patch); n++ {
			g.beside(patch[n], func(next int) {
				if !seen[next] && in(next) {
					seen[next] = true
					patch = append(patch, next)
				}
			})
		}
		made = append(made, patch)
	}
	return made
}

// faraway is further than anything on a net, squared.
const faraway = 1e12

// off is how far every cell is from the nearest one of some, in cells, by the
// lower envelope of parabolas: once along each row, once along each column.
func (g *ground) off(some func(at int) bool) []float32 {
	far := make([]float32, len(g.top))
	for at := range far {
		if !some(at) {
			far[at] = faraway
		}
	}
	line := newEnvelope(max(g.wide, g.long))
	for k := range g.long {
		line.run(far[k*g.wide:], 1, g.wide)
	}
	for i := range g.wide {
		line.run(far[i:], g.wide, g.long)
	}
	for at := range far {
		far[at] = float32(math.Sqrt(float64(far[at])))
	}
	return far
}

// envelope is the room the parabolas of one line are worked out in.
type envelope struct {
	was   []float64
	owner []int
	from  []float64
}

// newEnvelope has room for a line of so many.
func newEnvelope(count int) envelope {
	return envelope{was: make([]float64, count), owner: make([]int, count),
		from: make([]float64, count+1)}
}

// run takes one line of squares, a stride apart, to the least of each with the
// square of how far off it is.
func (line envelope) run(cells []float32, stride, count int) {
	last := 0
	for n := range count {
		line.was[n] = float64(cells[n*stride])
	}
	line.owner[0], line.from[0] = 0, math.Inf(-1)
	for n := 1; n < count; n++ {
		meets := line.meets(line.owner[last], n)
		for last > 0 && meets <= line.from[last] {
			last--
			meets = line.meets(line.owner[last], n)
		}
		last++
		line.owner[last], line.from[last] = n, meets
	}
	line.from[last+1] = math.Inf(1)
	for n, k := 0, 0; n < count; n++ {
		for line.from[k+1] < float64(n) {
			k++
		}
		along := float64(n - line.owner[k])
		cells[n*stride] = float32(min(faraway, along*along+
			line.was[line.owner[k]]))
	}
}

// meets is where the parabolas of two places on a line cross.
func (line envelope) meets(a, b int) float64 {
	return (line.was[b] + float64(b*b) - line.was[a] - float64(a*a)) /
		float64(2*(b-a))
}
