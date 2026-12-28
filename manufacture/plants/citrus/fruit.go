package citrus

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// fruit is one fruit on its stalk.
type fruit struct {
	// stalk is the path from the twig to the fruit's top, and way the way
	// the fruit points from there.
	stalk []maths.Vec
	way   maths.Vec
	long  float64
	// wide is half its width, neck how much its shoulders are drawn up to the
	// stalk, tip how far its nipple stands and bent how far to one side.
	wide, neck, tip, bent float64
	// ripe is nought when green and one when ripe.
	ripe float64
	seed uint64
}

// top is where the fruit hangs from its stalk.
func (one fruit) top() maths.Vec { return one.stalk[len(one.stalk)-1] }

// middle is the middle of the fruit.
func (one fruit) middle() maths.Vec {
	return one.top().Add(one.way.Scale(one.long / 2))
}

// holds says whether a place is inside the fruit, or so near as to touch it.
func (one fruit) holds(place maths.Vec, near float64) bool {
	from := place.Sub(one.middle())
	along := from.Dot(one.way)
	across := from.Sub(one.way.Scale(along)).Len()
	return math.Hypot(along/(one.long/2+near), across/(one.wide+near)) < 1
}

// How fruit hangs; picked.
const (
	stalkSteps   = 7
	stalkThick   = .0011 // the stalk's radius
	hangs        = .50   // how far a stalk turns down at each step
	fruitApart   = .004  // from one fruit to anything else
	overSoil     = .10   // the lowest a fruit may hang
	fruitletSize = .30   // of a ripe one
	greenSize    = .78
	// bigLemon is the load of one: a ripe one's length by the square of half
	// its width, in cubic metres.
	bigLemon = 6.5e-5
	mostLoad = 1.2
	lowFirst = .5 // how much rather a fruit hangs in the lower head
)

// wanted is a fruit the row asks for: how big a share of full size it is and
// how ripe.
type wanted struct{ size, ripe float64 }

// crop is every fruit the row asks for, the biggest first, as those are the
// hardest to find room for.
func (made *tree) crop() []wanted {
	from, row := made.from, made.row.Fruit
	var all []wanted
	add := func(count int, size, ripe, spread float64) {
		for range count {
			all = append(all, wanted{size * from.between(.90, 1.08),
				min(max(ripe+spread*from.swing(), 0), 1)})
		}
	}
	add(row.Ripe, 1, .97, .05)
	add(row.Turning, .96, .55, .20)
	add(row.Green, greenSize, .04, .06)
	add(row.Fruitlets, fruitletSize, 0, 0)
	return all
}

// bear hangs the fruit from twigs that have room for them, and bends those
// twigs under them. A fruit no twig has room for is not there.
func (made *tree) bear() {
	twigs := made.ends()
	order := make([]float64, len(made.shoots))
	for _, twig := range twigs {
		tip, _ := made.shoots[twig].tip()
		order[twig] = made.from.next() +
			lowFirst*max(0, tip.Y-made.row.crown().Y)
	}
	slices.SortFunc(twigs, func(a, b int) int {
		return cmp.Compare(order[a], order[b])
	})
	taken := map[int]bool{}
	for _, one := range made.crop() {
		for _, twig := range twigs {
			if !taken[twig] && made.hang(twig, one) {
				taken[twig] = true
				break
			}
		}
	}
}

// fresh is a fruit of the size and age asked, like no other.
func (made *tree) fresh(twig int, one wanted) fruit {
	from, row := made.from, made.row.Fruit
	hung := fruit{long: from.between(row.Length[0], row.Length[1]) * one.size,
		ripe: one.ripe, seed: noise.Mix(from.seed + uint64(twig)*7919)}
	hung.wide = hung.long * row.Width / 2 * from.between(.93, 1.08)
	hung.neck = from.between(.02, .11)
	hung.tip = row.Nipple * from.between(.55, 1.35)
	hung.bent = from.between(-.35, .35)
	return hung
}

// hang tries a fruit on a twig, and says whether there was room.
func (made *tree) hang(twig int, one wanted) bool {
	from := made.from
	hung := made.fresh(twig, one)
	tried := made.shoots[twig]
	tried.load = min(hung.long*hung.wide*hung.wide/bigLemon, mostLoad)
	tried.path = slices.Clone(tried.path)
	tried.sag()
	at, way := tried.tip()
	hung.stalk = []maths.Vec{at}
	step := made.row.Fruit.Stalk * from.between(.75, 1.3) *
		math.Sqrt(one.size) / stalkSteps
	for range stalkSteps {
		way = way.Add(maths.V(.08*from.swing(), -hangs,
			.08*from.swing())).Unit()
		at = at.Add(way.Scale(step))
		hung.stalk = append(hung.stalk, at)
	}
	hung.way = way
	if !made.roomFor(hung, twig) {
		return false
	}
	made.shoots[twig] = tried
	made.fruits = append(made.fruits, hung)
	return true
}

// roomFor says whether a fruit would hang clear of the soil, the other fruit
// and all the wood but its own twig.
func (made *tree) roomFor(hung fruit, twig int) bool {
	middle := hung.middle()
	if middle.Y-hung.long/2 < overSoil {
		return false
	}
	for _, other := range made.fruits {
		apart := other.middle().Sub(middle).Len()
		if apart < (hung.long+other.long)/2+fruitApart {
			return false
		}
	}
	for i, one := range made.shoots {
		if i != twig && slices.ContainsFunc(one.path,
			func(place maths.Vec) bool {
				return hung.holds(place, fruitApart)
			}) {
			return false
		}
	}
	return true
}

// throughFruit says whether a leaf would pass through a fruit.
func (made *tree) throughFruit(one leaf) bool {
	for _, hung := range made.fruits {
		for _, share := range []float64{.1, .35, .6, .85, 1.1} {
			at := one.base.Add(one.along.Scale(one.long * share))
			if hung.holds(at, fruitApart) {
				return true
			}
		}
	}
	return false
}

// The grid of a fruit, and how rough its rind is.
const (
	fruitRows  = 92
	fruitSides = 88
	rindLumps  = .00042 // metres, broad and low
	rindLump   = 105    // lumps to a metre
	rindPits   = .00016 // the oil glands' dimples
	rindPit    = 330    // of them to a metre
	ribbing    = .006   // a share of its width: the segments under the rind
	fullLength = .08    // metres, the lemon these are the measures of
	leastRim   = .0004
	nippleWide = .30 // of the fruit's width
	nippleFrom = 2.6 // nipples' lengths back from the point
)

// reach is how far a fruit goes out from its axis, a share of the way from
// its stalk to its point: an oval, drawn up a little to the stalk, with a
// nipple on its end.
func (one fruit) reach(share float64) float64 {
	body, round := 1-one.tip, 0.0
	if share < body {
		across := 2*share/body - 1
		round = math.Pow(max(0, 1-across*across), .52)
		round *= 1 - one.neck*math.Exp(-math.Pow(share/.10, 2))
	}
	if from := 1 - nippleFrom*one.tip; one.tip > 0 && share > from {
		up := (share - from) / (1 - from)
		round = math.Max(round,
			nippleWide*math.Sqrt(max(0, 1-math.Pow(up, 3.2))))
	}
	return round
}

// swerve is how far the fruit's axis has gone to one side.
func (one fruit) swerve(share float64) float64 {
	return one.bent * one.wide * share * share * .30
}

// rind is a place on the fruit's skin, in its own space: its stalk's end is
// nought and it points along y.
func (one fruit) rind(share, turn float64) maths.Vec {
	sin, cos := math.Sincos(turn)
	out := max(one.wide*one.reach(share), leastRim)
	ends := math.Sin(math.Pi * share)
	out *= 1 + ribbing*math.Cos(10*turn)*ends
	at := maths.V(out*cos, share*one.long, out*sin)
	size := one.long / fullLength
	broad := at.Scale(rindLump / size)
	lumps := noise.Fractal(one.seed, broad.X, broad.Y, broad.Z, 2)
	pits := noise.Gradient(one.seed+1, at.X*rindPit, at.Y*rindPit,
		at.Z*rindPit)
	out += (rindLumps*lumps + rindPits*min(pits, 0)) * size * ends
	return maths.V(out*cos+one.swerve(share), at.Y, out*sin)
}

// draw sews the fruit into a skin. Its flat place is the fruit stood on its
// stalk's end, a metre further along x for each fruit, so that the paint
// knows which it is.
func (one fruit) draw(made *skin, number int) {
	at := framed(one.way, maths.V(1, .13, .31))
	aside := maths.V(float64(number), 0, 0)
	sewn := func(flat maths.Vec) int {
		return made.put(one.top().Add(at.along.Scale(flat.Y)).
			Add(at.side.Scale(flat.X)).Add(at.over.Scale(flat.Z)),
			flat.Add(aside))
	}
	made.turned(fruitRows, fruitSides, func(row, side int) int {
		// rows are closer where the ends curve in
		share := .5 - .5*math.Cos(math.Pi*float64(row)/fruitRows)
		switch row {
		case 0:
			return sewn(maths.Vec{})
		case fruitRows:
			return sewn(maths.V(one.swerve(1), one.long, 0))
		}
		return sewn(one.rind(share, 2*math.Pi*float64(side)/fruitSides))
	})
}

// turned sews a round closed thing from its two poles and the rings between.
// put gives the corner of a row and a side; the first row and the last are
// poles, and are asked for once.
func (made *skin) turned(rows, sides int, put func(row, side int) int) {
	first := put(0, 0)
	var before []int
	for row := 1; row < rows; row++ {
		ring := make([]int, 0, sides+1)
		for side := range sides {
			ring = append(ring, put(row, side))
		}
		ring = around(ring)
		if row == 1 {
			made.fan(ring, first, false)
		} else {
			made.strip(before, ring, true)
		}
		before = ring
	}
	made.fan(before, put(rows, 0), true)
}

// The green button a stalk ends in, where the flower's cup was; picked.
const (
	buttonWide = .0046
	buttonRows = 6
	buttonSide = 20
	buttonHigh = .0022
	buttonTuck = .0030 // how far its edge comes down on the shoulder
	buttonStar = .24   // how far its five points stand out
)

// button sews the green five-pointed cup over the fruit's top.
func (one fruit) button(made *skin) {
	at := framed(one.way, maths.V(1, .13, .31))
	size := math.Sqrt(one.long / fullLength)
	made.turned(buttonRows, buttonSide, func(row, side int) int {
		share := float64(row) / (buttonRows - 1)
		down, out := buttonTuck*share*share-buttonHigh, buttonWide*share
		if row == buttonRows {
			down, out = buttonHigh, 0
		}
		turn := 2 * math.Pi * float64(side) / buttonSide
		out *= 1 + buttonStar*share*math.Cos(5*turn)
		return made.put(one.top().Add(at.rim(turn, out*size)).
			Add(at.along.Scale(down*size)), maths.Vec{})
	})
}
