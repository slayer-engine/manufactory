package citrus

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// flower is one flower or bud on its stalk. Open is nought in bud and one
// when its petals have rolled right back.
type flower struct {
	base, way maths.Vec
	stalk     float64
	open      float64
	size      float64
	turn      float64
}

// How a citrus flowers; picked, but for the petals, which are five, and the
// stamens, which a page gives as 20 to 40 more or less joined.
const (
	petals       = 5
	stamens      = 22
	clusterMost  = 4
	budShut      = .12 // open less than this and it is still a bud
	flowerStalk  = .010
	budLong      = .72 // of a petal's length
	budWide      = .21 // of a bud's length
	petalWide    = .40 // of its length
	petalThick   = .00028
	petalStands  = 24.0 // degrees from the flower's middle when it opens
	petalFalls   = 62.0 // and how much further it lies when it has
	petalRolls   = 95.0 // how far it curls back along its length
	stamenHigh   = .52  // of a petal's length
	stamenWide   = .15
	antherLong   = .0024
	antherWide   = .00055
	pistilHigh   = .58
	pistilWide   = .00055
	stigmaWide   = .0013
	flowersUnder = .55 // a flowering twig's end is over this much of the head
)

// bloom sets the flowers, in clusters of up to four where leaves are, near
// the ends of twigs with no fruit. Buds and open flowers stand together.
func (made *tree) bloom() {
	from, row := made.from, made.row.Flower
	open, buds := row.Open, row.Buds
	twigs := made.ends()
	for tries := 0; open+buds > 0 && tries < 40*len(twigs); tries++ {
		one := made.shoots[twigs[int(from.next()*float64(len(twigs)))]]
		tip, _ := one.tip()
		if one.load > 0 || made.row.out(tip, 0) < flowersUnder {
			continue
		}
		for range 1 + int(from.next()*clusterMost) {
			opens := from.next()*float64(open+buds) < float64(open)
			switch {
			case opens && open > 0:
				open--
			case buds > 0:
				buds, opens = buds-1, false
			default:
				return
			}
			made.flowers = append(made.flowers, made.blossom(one, opens))
		}
	}
}

// blossom is a flower or a bud near the end of a twig.
func (made *tree) blossom(one shoot, opens bool) flower {
	from := made.from
	at := frames(one.path)
	node := len(one.path) - 1 - int(from.next()*2.5)
	turn := from.between(0, 2*math.Pi)
	set := flower{base: one.path[node], turn: from.next(),
		stalk: flowerStalk * from.between(.6, 1.4),
		size:  from.between(.88, 1.1)}
	set.way = at[node].rim(turn, 1).Add(at[node].along.Scale(.8)).
		Add(maths.Up.Scale(.5)).Unit()
	if opens {
		set.open = from.between(.45, 1)
		return set
	}
	set.open = budShut * from.next()
	set.size *= from.between(.42, 1)
	return set
}

// petal is one of an open flower's petals: a strap that comes up from the
// flower's foot and rolls back.
func (one flower) petal(row Flower, which, number int) blade {
	turn := 2 * math.Pi * (float64(which)/petals + one.turn)
	at := framed(one.way, maths.V(.3, 1, .2))
	out := at.rim(turn, 1)
	lies := (petalStands + petalFalls*one.open) * maths.Degree
	along := one.way.Scale(math.Cos(lies)).Add(out.Scale(math.Sin(lies)))
	inward := one.way.Scale(math.Sin(lies)).Sub(out.Scale(math.Cos(lies)))
	foot := one.base.Add(one.way.Scale(one.stalk + .0012))
	return blade{number: number, base: foot.Add(out.Scale(.0009)),
		at:   framed(along, along.Cross(inward)),
		long: row.Petal * one.size, stalk: .0006, wing: .0012,
		half: strap, recurve: petalRolls * one.open * maths.Degree,
		fold: -.10, wave: .05, thick: petalThick}
}

// strap is half the width of a petal so far along it.
func strap(share float64) float64 {
	if share <= 0 || share >= 1 {
		return .10
	}
	return petalWide / 2 * math.Pow(math.Sin(math.Pi*
		math.Pow(.12+.88*share, .92)), .6)
}

// bud sews a shut flower: a long egg.
func (one flower) bud(made *skin, row Flower) {
	long := row.Petal * budLong * one.size
	at := framed(one.way, maths.V(.3, 1, .2))
	foot := one.base.Add(one.way.Scale(one.stalk))
	const rows, sides = 14, 14
	made.turned(rows, sides, func(rank, side int) int {
		share := float64(rank) / rows
		out := budWide * long * math.Pow(math.Sin(math.Pi*
			math.Pow(share, .80)), .75)
		if rank == 0 || rank == rows {
			out = 0
		}
		turn := 2 * math.Pi * float64(side) / sides
		// five shut petals show as five low ridges
		out *= 1 + .05*math.Cos(petals*turn)
		return made.put(foot.Add(one.way.Scale(share*long)).
			Add(at.rim(turn, out)), maths.V(0, share, 0))
	})
}

// middle sews what stands in an open flower: the white tube the stamens make,
// their yellow anthers, and the green stigma over them.
func (one flower) middle(white, yellow, green *skin, row Flower) {
	at := framed(one.way, maths.V(.3, 1, .2))
	foot := one.base.Add(one.way.Scale(one.stalk))
	long := row.Petal * one.size
	high, wide := stamenHigh*long, stamenWide*long
	for k := range stamens {
		turn := 2 * math.Pi * float64(k) / stamens
		top := high * (.90 + .10*math.Cos(2.6*float64(k)))
		low := foot.Add(at.rim(turn, wide*.62))
		end := foot.Add(one.way.Scale(top)).Add(at.rim(turn, wide))
		white.draw(tube{path: evenly(low, end, 4), sides: 6,
			girth: func(int, float64) float64 { return .00042 }})
		yellow.draw(tube{path: evenly(end,
			end.Add(one.way.Scale(antherLong)), 4), sides: 6,
			girth: func(step int, _ float64) float64 {
				return antherWide * (.5 + math.Sin(math.Pi*
					float64(step)/4))
			}})
	}
	top := foot.Add(one.way.Scale(pistilHigh * long))
	green.draw(tube{path: evenly(foot, top, 6), sides: 8,
		girth: func(step int, _ float64) float64 {
			if step >= 5 {
				return stigmaWide
			}
			return pistilWide + .0013*math.Exp(-float64(step))
		}})
}

// evenly is a straight path in so many steps.
func evenly(from, to maths.Vec, steps int) []maths.Vec {
	path := make([]maths.Vec, steps+1)
	for i := range path {
		path[i] = from.Add(to.Sub(from).Scale(float64(i) / float64(steps)))
	}
	return path
}
