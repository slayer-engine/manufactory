package hung

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/drape"
	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Chain is what glasses hang by: pearls on a string from the end of one arm,
// down beside the face, round behind the neck and up to the other. Sizes are
// millimetres.
type Chain struct {
	Pearl Pearl `yaml:"pearl"`
	// Long is the whole string.
	Long float64 `yaml:"long"`
	// Hearts are among the pearls on each side, or there are none.
	Hearts *Hearts `yaml:"hearts"`
	// Ring goes round each arm, and Clasp, when there is one, joins it to
	// the string.
	Ring  Stuff  `yaml:"ring"`
	Clasp *Stuff `yaml:"clasp"`
}

// Pearl is a bead of so many millimetres. It is opaque, with its lustre in
// how it is finished: a renderer's card draws no ball inside a clear one.
type Pearl struct {
	Stuff `yaml:",inline"`
	Wide  float64 `yaml:"wide"`
}

// Hearts are so many on each side, each on the string from its cleft to its
// point: the first so far from the ring, and the rest so far apart.
type Hearts struct {
	Stuff `yaml:",inline"`
	Each  int     `yaml:"each"`
	First float64 `yaml:"first"`
	Apart float64 `yaml:"apart"`
	Wide  float64 `yaml:"wide"`
}

// End is where a chain is held: a place near the end of a glasses' arm, the
// way the arm goes there, and half its thickness.
type End struct {
	At, Way maths.Vec
	Thick   float64
}

// How a chain is made up, in metres where it is not said. All picked.
const (
	threadThick = .00032  // half of it
	ringWire    = .00055  // half of a ring's wire
	ringRoom    = .0004   // between a ring and the arm in it
	heartTurn   = 1.05    // radians a heart may turn on the string, either way
	heartGrain  = .00022  // the side of the cells a heart is found in
	chainLink   = .005    // from one place on a falling string to the next
	pearlGap    = .00022  // of string between two beads, at the least
	pearlOdd    = .025    // how much one pearl's size is off another's
	golden      = .618034 // steps by this share of the whole never repeat
)

// bead is one thing on the string: how far along it its middle is, how long
// it is on the string, and whether it is a heart.
type bead struct {
	at, long float64
	heart    bool
}

// ChainParts hangs a chain from the two ends of somebody's glasses.
func ChainParts(row *Chain, body *measure.Body, over *drape.Over, ends [2]End) []Part {
	made := &hanger{body: body, over: over}
	rings, tops := row.ringed(ends)
	return append(rings, row.strung(made.swags(row, tops), made.threaded)...)
}

// ringed is the rings round the two arms, and where the string is tied to
// each.
func (row *Chain) ringed(ends [2]End) ([]Part, [2]maths.Vec) {
	var tops [2]maths.Vec
	var rings []Part
	for k, end := range ends {
		shape, low := ringRound(end)
		tops[k] = low
		rings = append(rings, Part{Name: "ring", Stuff: row.Ring, Shape: shape})
	}
	return rings, tops
}

// strung is a string and everything on it but the rings. How a heart lies is
// told by where it is, the way the string goes there, half its height on the
// string, and its number.
func (row *Chain) strung(path []maths.Vec, lies func(at, way maths.Vec, half float64, number int) maths.Subspace) []Part {
	along := newRun(path)
	pearls := Part{Name: "pearl", Stuff: row.Pearl.Stuff}
	var hearts Part
	if row.Hearts != nil {
		hearts = Part{Name: "heart", Stuff: row.Hearts.Stuff, Shape: heart(row.Hearts.Wide * millimetre)}
	}
	for n, one := range row.beads(along.whole) {
		at, way := along.at(one.at)
		if one.heart {
			hearts.Each = append(hearts.Each, lies(at, way, one.long/2, n))
			continue
		}
		size := one.long / 2 * (1 - pearlOdd*math.Mod(float64(n)*golden, 1))
		pearls.Each = append(pearls.Each, maths.NewSubspace(at, maths.Orientation{}, size))
	}
	thread := Part{Name: "thread", Stuff: Stuff{Colour: [3]float64{.55, .50, .42}, Satin: .8},
		Shape: solid.Sweep(path, maths.V(.31, .52, .79), evenly(threadThick), 0)}
	all := []Part{pearls, thread}
	if len(hearts.Each) > 0 {
		all = append(all, hearts)
	}
	return append(all, claspsOf(row, along)...)
}

// evenly is one round section all the way along.
func evenly(half float64) func(float64) solid.Section {
	return func(float64) solid.Section { return solid.Section{Side: half, Up: half} }
}

// ringRound is a ring round an arm, and its lowest place, that a string is
// tied to.
func ringRound(end End) (*solid.Shape, maths.Vec) {
	const steps, past = 36, .1 // its ends go past each other
	radius := end.Thick + ringRoom + ringWire
	way := end.Way.Unit()
	down := maths.YAxis.Neg()
	down = down.Sub(way.Scale(down.Dot(way))).Unit()
	side := way.Cross(down)
	var path []maths.Vec
	for k := range steps + 1 {
		sine, cosine := math.Sincos((2*math.Pi + past) * float64(k) / steps)
		path = append(path, end.At.Add(down.Scale(-radius*cosine)).Add(side.Scale(radius*sine)))
	}
	return solid.Sweep(path, way, evenly(ringWire), 0), end.At.Add(down.Scale(radius + ringWire))
}

// swags is the string once it has fallen: held at its two ends and at the
// nape, and laid over the front of each shoulder to begin with.
func (made *hanger) swags(row *Chain, tops [2]maths.Vec) []maths.Vec {
	const aside, collar, ahead, beside, steps = .050, .035, .012, .060, 24
	root := made.neck()
	thick := row.Pearl.Wide * millimetre / 2
	nape := root.Add(maths.V(0, overNeck, -made.napeDeep(root)-thick))
	half := func(top maths.Vec, sign, under float64) []maths.Vec {
		// the front of the chest, and the top of the shoulder close in to
		// the neck, wherever they are on this wearer
		front := made.out(root.Add(maths.V(sign*aside, -collar, 0)), maths.ZAxis)
		ridge := maths.V(front.X, root.Y, front.Z+(nape.Z-front.Z)*.55)
		ridge.X = root.X + sign*beside
		ridge = made.out(ridge, maths.YAxis).Add(maths.V(0, thick, 0))
		front = front.Add(maths.V(0, collar-under, ahead))
		return solid.Curved([]maths.Vec{top, top.Scale(.45).Add(front.Scale(.55)).Add(maths.V(sign*.01, 0, .02)), front,
			ridge, nape}, steps)
	}
	laid := func(under float64) *run {
		line, right := half(tops[0], 1, under), half(tops[1], -1, under)
		for k := len(right) - 2; k >= 0; k-- {
			line = append(line, right[k])
		}
		return newRun(line)
	}
	// it is put on with all its slack in front: any behind would slide down
	// the back and take the rest with it
	const tries, lowest = 24, .4
	from, to := -overNeck, lowest
	for range tries {
		if middle := (from + to) / 2; laid(middle).whole < row.Long*millimetre {
			from = middle
		} else {
			to = middle
		}
	}
	along := laid(from)
	count := 2 * int(math.Round(row.Long*millimetre/chainLink/2)) // so that one place is its middle
	at := make([]maths.Vec, count+1)
	for k := range at {
		at[k], _ = along.at(along.whole * float64(k) / float64(count))
	}
	// it begins on the wearer: let begin in them, it would be thrown out
	for k := range at {
		for range tries {
			far, out := made.over.At(at[k])
			if far >= thick {
				break
			}
			at[k] = at[k].Add(out.Scale(thick - far))
		}
	}
	at[0], at[count/2], at[count] = tops[0], nape, tops[1]
	held := map[int]bool{0: true, count / 2: true, count: true}
	return made.settled(at, row.Long*millimetre/float64(count), thick, onCloth, held)
}

// out is where a line from inside somebody comes out of them.
func (made *hanger) out(at, way maths.Vec) maths.Vec {
	const stride, most = .002, 100
	for range most {
		if far, _ := made.over.At(at); far > 0 {
			break
		}
		at = at.Add(way.Scale(stride))
	}
	return at
}

// run is a line and how far along it each place is.
type run struct {
	path  []maths.Vec
	gone  []float64
	whole float64
}

// newRun measures a line.
func newRun(path []maths.Vec) *run {
	made := &run{path: path, gone: make([]float64, len(path))}
	for k := 1; k < len(path); k++ {
		made.gone[k] = made.gone[k-1] + path[k].Sub(path[k-1]).Len()
	}
	made.whole = made.gone[len(path)-1]
	return made
}

// at is the place so far along a line, and the way it goes there.
func (one *run) at(want float64) (at, way maths.Vec) {
	k := 1
	for k < len(one.path)-1 && one.gone[k] < want {
		k++
	}
	step := one.path[k].Sub(one.path[k-1])
	share := (want - one.gone[k-1]) / max(one.gone[k]-one.gone[k-1], 1e-9)
	return one.path[k-1].Add(step.Scale(min(max(share, 0), 1))), step.Unit()
}

// beads is what is on a string so long: from each end the same, with a pearl
// in the middle, and what is left over shared out between them all.
func (row *Chain) beads(whole float64) []bead {
	const first = .0022 // of bare string at a ring
	wide := row.Pearl.Wide * millimetre
	var half []bead
	hearts, cursor := 0, first
	for {
		one := bead{long: wide}
		if row.Hearts != nil && hearts < row.Hearts.Each &&
			cursor+wide > (row.Hearts.First+float64(hearts)*row.Hearts.Apart-row.Hearts.Wide/2)*millimetre {
			one = bead{long: row.Hearts.Wide * millimetre * heartHigh, heart: true}
		}
		if cursor+one.long+wide/2 > whole/2 {
			break
		}
		if one.heart {
			hearts++
		}
		one.at = cursor + one.long/2
		cursor += one.long + pearlGap
		half = append(half, one)
	}
	spare := (whole/2 - wide/2 - cursor) / float64(len(half)+1)
	var all []bead
	for k := range half {
		half[k].at += spare * float64(k+1)
		all = append(all, half[k])
	}
	all = append(all, bead{at: whole / 2, long: wide})
	for k := len(half) - 1; k >= 0; k-- {
		all = append(all, bead{at: whole - half[k].at, long: half[k].long, heart: half[k].heart})
	}
	return all
}

// threaded is where a heart hangs: its cleft up the string, its face out from
// the wearer, turned a little one way or the other as it happens to lie.
func (made *hanger) threaded(at, way maths.Vec, half float64, number int) maths.Subspace {
	if way.Y < 0 {
		way = way.Neg()
	}
	off := at.Sub(made.neck())
	face := maths.V(off.X*.5, 0, 1)
	face = face.Sub(way.Scale(face.Dot(way))).Unit()
	side := way.Cross(face)
	sine, cosine := math.Sincos(heartTurn * (2*math.Mod(float64(number)*golden+.37, 1) - 1))
	turned := maths.Orientation{X: side.Scale(cosine).Sub(face.Scale(sine)), Y: way, Z: face.Scale(cosine).Add(side.Scale(sine))}
	// a heart is wider than the string was thick when it fell
	if far, out := made.over.At(at); far < half*.8 {
		at = at.Add(out.Scale(half*.8 - far))
	}
	return maths.NewSubspace(at, turned, 1)
}

// heartHigh is how high a heart is for its width.
const heartHigh = .93

// heart is a plump heart so wide about its own middle, its cleft up y and its
// face along z. The surface is Taubin's of 1993, a sextic, swelled a little,
// with the cube root of both its sides taken so that it slopes everywhere.
func heart(wide float64) *solid.Shape {
	const reach, plump = 1.45, 1.18 // of its own units, a box round it and how much thicker it is
	unit := wide / 2 / 1.139        // the sextic's own half width
	field := func(x, y float64) solid.Column {
		return func(z float64) float64 {
			a, b, c := x/unit, y/unit, z/unit/plump
			return unit / 2 * (a*a + 9./4*c*c + b*b - 1 - b*math.Cbrt(a*a+9./80*c*c))
		}
	}
	size := maths.V(reach, reach, reach).Scale(unit)
	points, faces := solid.Contour(field, maths.Box{Min: size.Neg(), Max: size}, heartGrain)
	on, out := solid.Polished(func(at maths.Vec) float64 { return field(at.X, at.Y)(at.Z) }, points, heartGrain/4)
	return &solid.Shape{Points: on, Out: out, Faces: faces}
}

// claspsOf are the small barrels that join a string to its rings.
func claspsOf(row *Chain, along *run) []Part {
	const long, half = .0060, .0013
	if row.Clasp == nil {
		return nil
	}
	var all []Part
	for _, from := range [2]float64{0, along.whole - long} {
		var path []maths.Vec
		const steps = 8
		for k := range steps + 1 {
			at, _ := along.at(from + long*float64(k)/steps)
			path = append(path, at)
		}
		all = append(all, Part{Name: "clasp", Stuff: *row.Clasp, Shape: solid.Sweep(path, maths.V(.31, .52, .79),
			func(share float64) solid.Section {
				size := half * (.55 + .45*math.Sin(math.Pi*share))
				return solid.Section{Side: size, Up: size}
			}, 0)})
	}
	return all
}

// Chained is a chain of the wardrobe on somebody's glasses, to draw.
func Chained(name string, body *measure.Body, over *drape.Over, ends [2]End) ([]thing.Thing, error) {
	row, err := Named(name)
	if err != nil {
		return nil, err
	}
	if row.Chain == nil {
		return nil, fmt.Errorf("%w: %s is no chain for glasses", ErrHung, name)
	}
	return drawn(name, ChainParts(row.Chain, body, over, ends))
}
