package citrus

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The ages of a leaf, which say its colour and how far it has grown.
const (
	leafFlush  = iota // a day or two out: small, bronze and limp
	leafYoung         // this season's: light green
	leafGrown         // dark and glossy
	leafFallen        // yellow, on the soil
)

// leaf is one leaf: where its stalk leaves the twig, which way it goes, and
// which way its upper face looks.
type leaf struct {
	base          maths.Vec
	along, facing maths.Vec
	long, wide    float64
	recurve, fold float64
	wave          float64
	age           int
	// tone is how much lighter or darker than its fellows it is.
	tone float64
}

// thorn is one thorn.
type thorn struct {
	base, way maths.Vec
	long      float64
}

// Where leaves are, and what is left of them; picked.
const (
	keptLast    = .96  // of the leaves on a twig nothing grows from
	keptBefore  = .72  // on the wood before it
	keptOld     = .16  // and on the wood before that
	bareFoot    = .014 // metres of a shoot with no leaf
	flushShare  = .035 // of twigs are pushing new growth
	youngShare  = .24  // of twigs have this season's leaves
	leafOutward = .80  // how much a leaf leaves its twig sideways
	leafOnward  = .62  // and how much it goes on with it
	leafSky     = .85  // how much its face looks at the sky
	leafCrown   = .50  // and how much out of the head
	leafLoose   = .30  // and how much it does as it likes
	leafWeight  = .20  // how far its own weight brings it down
	leafSpring  = .0045
	// leafThick is half a leaf's thickness, in metres.
	leafThick = .00016
)

// kept is the share of a shoot's leaves that are still on it.
func (made *tree) kept(one shoot) float64 {
	orders := made.row.Head.Orders
	switch {
	case one.last:
		return keptLast
	case one.order >= orders-1:
		return keptBefore
	case one.order == orders-2:
		return keptOld
	}
	return 0
}

// leaf sets the leaves on their twigs, each a turn round from the last.
func (made *tree) leaf() {
	from := made.from
	for _, one := range made.shoots[1:] {
		kept, age := made.kept(one), leafGrown
		if one.last {
			age = from.season()
		}
		at := frames(one.path)
		turn := from.between(0, 2*math.Pi)
		far := bareFoot
		for {
			place, node, on := along(one.path, far)
			if !on {
				break
			}
			turn += (made.row.Leaf.Turn + 14*from.swing()) * maths.Degree
			if from.next() < kept {
				made.sprout(one, place, at[node], node, turn, age)
			}
			far += made.row.Leaf.Internode * from.between(.7, 1.3)
		}
	}
}

// season is how old the leaves of a twig are.
func (from *dice) season() int {
	switch pick := from.next(); {
	case pick < flushShare:
		return leafFlush
	case pick < flushShare+youngShare:
		return leafYoung
	}
	return leafGrown
}

// along is the place so far along a path, the step it is in, and whether the
// path goes on so far.
func along(path []maths.Vec, far float64) (maths.Vec, int, bool) {
	for i := 1; i < len(path); i++ {
		run := path[i].Sub(path[i-1])
		long := run.Len()
		if far <= long {
			return path[i-1].Add(run.Scale(far / long)), i, true
		}
		far -= long
	}
	return maths.Vec{}, 0, false
}

// sprout sets one leaf in its axil, and perhaps a thorn beside it. A leaf
// with a fruit where it would be is not there.
func (made *tree) sprout(one shoot, place maths.Vec, at frame, node int,
	turn float64, age int) {
	from, row := made.from, made.row
	out := at.rim(turn, 1)
	way := out.Scale(leafOutward).Add(at.along.Scale(leafOnward)).
		Add(from.somewhere().Scale(.16))
	way = way.Unit().Sub(maths.Up.Scale(leafWeight * from.next())).Unit()
	grown := leaf{along: way, facing: made.lit(place, way), age: age,
		base: place.Add(out.Scale(one.girth[node] * .5)),
		tone: from.swing()}
	grown.size(row.Leaf, from)
	if made.throughFruit(grown) {
		return
	}
	made.leaves = append(made.leaves, grown)
	if one.order >= row.Head.Orders-1 && age != leafFlush &&
		from.next() < row.Thorn.Share {
		made.thorns = append(made.thorns, thorn{base: place,
			way:  out.Add(at.along.Scale(.45)).Unit(),
			long: row.Thorn.Length * from.between(.6, 1.35)})
	}
}

// size gives a leaf its own length, width and carriage. A new one is small.
func (one *leaf) size(row Leaf, from *dice) {
	one.long = from.between(row.Length[0], row.Length[1])
	switch one.age {
	case leafFlush:
		one.long *= from.between(.30, .55)
	case leafYoung:
		one.long *= from.between(.72, 1)
	}
	one.wide = one.long * row.Width * from.between(.86, 1.14)
	one.recurve = row.Recurve * maths.Degree * from.between(.3, 1.7)
	one.fold = row.Fold * maths.Degree * from.between(.3, 1.7)
	one.wave = .10 * from.next()
	if one.age == leafFlush {
		one.recurve *= 1.6
		one.fold *= 1.8
	}
}

// lit is the way a leaf turns its face: to the sky and out of the head, as
// much as its own direction lets it.
func (made *tree) lit(place, way maths.Vec) maths.Vec {
	out := place.Sub(made.row.crown())
	if out.Len() > 1e-9 {
		out = out.Unit()
	}
	want := maths.Up.Scale(leafSky).Add(out.Scale(leafCrown)).
		Add(made.from.somewhere().Scale(leafLoose))
	face := want.Sub(way.Scale(want.Dot(way)))
	if face.Len() < 1e-6 {
		return maths.Upright(way).X
	}
	return face.Unit()
}

// outline is half the width of a leaf's blade so far along it: long and oval,
// widest a little before its middle, its edge in low teeth.
func (one leaf) outline(teeth float64) func(share float64) float64 {
	return func(share float64) float64 {
		if share <= 0 || share >= 1 {
			return 0
		}
		oval := math.Pow(math.Sin(math.Pi*math.Pow(share, .86)), .82)
		row := math.Round(share * bladeRows)
		notch := teeth / one.long * (2*math.Mod(row, 2) - 1)
		return (one.wide/one.long/2 + notch) * oval
	}
}

// blade is the leaf's shape.
func (one leaf) blade(row Leaf, number int) blade {
	return blade{number: number, base: one.base, long: one.long,
		at:    framed(one.along, one.along.Cross(one.facing)),
		stalk: row.Stalk * one.long / row.Length[1], wing: row.Wing,
		half: one.outline(row.Teeth), recurve: one.recurve, fold: one.fold,
		wave: one.wave, thick: leafThick}
}

// drop lays the fallen leaves on the soil, faces up, a little curled.
func (made *tree) drop() {
	from, row := made.from, made.row
	for range row.Fallen {
		turn, out := from.between(0, 2*math.Pi), from.between(.13, .21)
		lies := leaf{base: maths.V(out*math.Cos(turn), leafSpring,
			out*math.Sin(turn)), age: leafFallen, tone: from.swing()}
		facing := from.between(0, 2*math.Pi)
		lies.along = maths.V(math.Cos(facing), .10, math.Sin(facing)).Unit()
		lies.facing = maths.Up
		lies.size(row.Leaf, from)
		lies.recurve = 12 * maths.Degree
		lies.fold *= .7
		made.leaves = append(made.leaves, lies)
	}
}
