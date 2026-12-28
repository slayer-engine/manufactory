package citrus

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// dice gives one number after another from a seed.
type dice struct {
	seed  uint64
	drawn int64
}

// next is a number from nought to one.
func (from *dice) next() float64 {
	from.drawn++
	return noise.Hash(from.seed, from.drawn)
}

// swing is a number from less one to one.
func (from *dice) swing() float64 { return 2*from.next() - 1 }

// between is a number from low to high.
func (from *dice) between(low, high float64) float64 {
	return low + (high-low)*from.next()
}

// somewhere is a short way in no particular direction.
func (from *dice) somewhere() maths.Vec {
	return maths.V(from.swing(), from.swing(), from.swing())
}

// The growth of wood, in metres; picked.
const (
	woodStep   = .012 // from one place on a shoot to the next
	underSoil  = .05  // how far down the trunk goes
	wander     = .16  // how much a shoot changes its mind at each step
	seeksLight = .060 // how much it turns up and out at each step
	limbRise   = .045 // and a limb turns up
	lastShare  = .55  // of a shoot, from its tip, that bears laterals
	leastShoot = 3    // steps: a shorter shoot is a bud that failed
	crowdMost  = 3    // twigs that near are a crowd
)

// shoot is one season's length of wood and what grew from it.
type shoot struct {
	path  []maths.Vec
	girth []float64
	order int
	// from is the shoot it grew from, and node its place there. The trunk
	// grew from none.
	from, node int
	// last says nothing grew from its end; it is a twig.
	last bool
	// load is the weight that hangs from its tip, as a share of a big
	// ripe fruit's.
	load float64
}

// tree is what is grown, before any of it has a skin.
type tree struct {
	row     Profile
	from    *dice
	shoots  []shoot
	leaves  []leaf
	thorns  []thorn
	fruits  []fruit
	flowers []flower
}

// Grow is the tree of a row and a seed.
func grow(row Profile, seed uint64) (*tree, error) {
	if err := row.Check(); err != nil {
		return nil, err
	}
	made := &tree{row: row, from: &dice{seed: noise.Mix(seed + 71)}}
	made.stem()
	made.limbs()
	made.bear()
	made.thicken()
	made.leaf()
	made.bloom()
	made.drop()
	return made, nil
}

// stem grows the trunk, from under the soil to the fork.
func (made *tree) stem() {
	from, trunk := made.from, made.row.Trunk
	turn := from.between(0, 2*math.Pi)
	lean := math.Tan(trunk.Lean * maths.Degree)
	way := maths.V(lean*math.Cos(turn), 1, lean*math.Sin(turn)).Unit()
	bow := from.between(.004, .010)
	steps := int(math.Ceil((trunk.Clear + underSoil) / woodStep))
	var path []maths.Vec
	for i := range steps + 1 {
		up := -underSoil + float64(i)*(trunk.Clear+underSoil)/float64(steps)
		sway := bow * math.Sin(math.Pi*up/trunk.Clear*1.3)
		path = append(path, way.Scale(up/way.Y).
			Add(maths.V(-sway*math.Sin(turn), 0, sway*math.Cos(turn))))
	}
	made.shoots = append(made.shoots, shoot{path: path, from: -1})
}

// limbs grows the head: a few limbs from the top of the trunk, one a little
// under the next, and everything that grows from them.
func (made *tree) limbs() {
	from, head := made.from, made.row.Head
	top := len(made.shoots[0].path) - 1
	turn := from.between(0, 2*math.Pi)
	for i := range head.Limbs {
		around := turn + 2*math.Pi*float64(i)/float64(head.Limbs) +
			.35*from.swing()
		lean := (head.Spread + 9*from.swing()) * maths.Degree
		if i == 0 {
			lean *= .35 // one goes on nearly as the trunk did
		}
		sin, cos := math.Sincos(lean)
		way := maths.V(sin*math.Cos(around), cos, sin*math.Sin(around))
		made.branch(0, top-i, way, head.Limb*from.between(.85, 1.15), 1)
	}
}

// branch grows a shoot from a place on another, and then its own.
func (made *tree) branch(parent, node int, way maths.Vec, long float64,
	order int) {
	head := made.row.Head
	start := made.shoots[parent].path[node]
	path := made.run(start, way, long, order)
	if len(path) <= leastShoot {
		return
	}
	last := order >= head.Orders
	if order >= head.Orders-1 && made.crowded(path[len(path)-1], parent) {
		return
	}
	here := len(made.shoots)
	made.shoots = append(made.shoots, shoot{path: path, order: order,
		from: parent, node: node, last: last})
	if last {
		return
	}
	made.fork(here, long, order)
}

// fork grows what comes from a shoot: one or two from its end and one or two
// from its sides, each turned round from the one before.
func (made *tree) fork(here int, long float64, order int) {
	from, head := made.from, made.row.Head
	path := made.shoots[here].path
	end := len(path) - 1
	count := 2 + int(from.next()*1.9)
	turn := from.between(0, 2*math.Pi)
	before := len(made.shoots)
	for i := range count {
		back := 0
		if i > 0 {
			back = int(lastShare * float64(end) * float64(i) /
				float64(count) * from.between(.7, 1.3))
		}
		node := max(end-back, 1)
		along := path[node].Sub(path[node-1]).Unit()
		side := maths.Upright(along)
		sin, cos := math.Sincos(turn + float64(i)*137.5*maths.Degree)
		lean := (head.Fork + 12*from.swing()) * maths.Degree
		if i == 0 {
			lean *= .4
		}
		way := along.Scale(math.Cos(lean)).
			Add(side.X.Scale(cos * math.Sin(lean))).
			Add(side.Z.Scale(sin * math.Sin(lean)))
		made.branch(here, node, way, long*head.Contraction*
			from.between(.75, 1.2), order+1)
	}
	made.shoots[here].last = len(made.shoots) == before
}

// run is the path of a shoot: a walk that seeks the light. A shoot of the
// clipped head stops where the shears went; the last ones run on past.
func (made *tree) run(start, way maths.Vec, long float64,
	order int) []maths.Vec {
	from, head := made.from, made.row.Head
	past := 0.0
	if order >= head.Orders-1 {
		past = head.GrownOut * from.between(.25, 1)
	}
	path := []maths.Vec{start}
	drift := from.somewhere().Scale(.5)
	for range int(math.Round(long / woodStep)) {
		here := path[len(path)-1]
		out := here.Sub(made.row.crown())
		out.Y = 0
		seek := maths.Up.Scale(limbRise)
		if order > 1 && out.Len() > 1e-6 {
			seek = maths.Up.Add(out.Unit()).Scale(seeksLight / 2)
		}
		drift = drift.Scale(.7).Add(from.somewhere().Scale(.5))
		way = way.Add(seek).Add(drift.Scale(wander * .5)).Unit()
		next := here.Add(way.Scale(woodStep))
		if order > 1 && made.row.out(next, past) > 1 {
			break
		}
		path = append(path, next)
	}
	return path
}

// crowded says whether a twig's end has too many other twigs about it.
func (made *tree) crowded(tip maths.Vec, parent int) bool {
	near := 0
	for i, other := range made.shoots {
		if i == parent || other.order < made.row.Head.Orders-1 {
			continue
		}
		end := other.path[len(other.path)-1]
		if end.Sub(tip).Len() < made.row.Head.Crowding {
			near++
		}
	}
	return near >= crowdMost
}

// The girth of wood: what a node adds, as leaves hang from it too.
const (
	leafPipes   = .22 // of a twig's own pipe, for each step along it
	girthPasses = 4   // of smoothing, so a fork is no step in a limb
)

// thicken gives every shoot its girth, from the tips down: what comes in at a
// fork is carried by what is under it. The whole is then drawn out so that
// the trunk is as thick as the row says and the finest twig stays as fine.
func (made *tree) thicken() {
	head := made.row.Head
	borne := make([]map[int]float64, len(made.shoots))
	for i := len(made.shoots) - 1; i >= 0; i-- {
		one := &made.shoots[i]
		one.girth = make([]float64, len(one.path))
		pipes := math.Pow(head.Twig, head.Pipe)
		sum := pipes
		for node := len(one.path) - 1; node >= 0; node-- {
			sum += borne[i][node] + leafPipes*pipes
			one.girth[node] = math.Pow(sum, 1/head.Pipe)
		}
		if one.from >= 0 {
			if borne[one.from] == nil {
				borne[one.from] = map[int]float64{}
			}
			borne[one.from][one.node] += sum
		}
	}
	root := made.shoots[0].girth[0]
	draw := math.Log(made.row.Trunk.Girth/head.Twig) /
		math.Log(root/head.Twig)
	for i := range made.shoots {
		smoothed(made.shoots[i].girth, head.Twig, draw)
	}
}

// smoothed draws out a shoot's girths by a power and evens out their steps.
func smoothed(girth []float64, twig, draw float64) {
	for i, thick := range girth {
		girth[i] = twig * math.Pow(thick/twig, draw)
	}
	for range girthPasses {
		before := girth[0]
		for i := 1; i < len(girth)-1; i++ {
			here := girth[i]
			girth[i] = (before + 2*here + girth[i+1]) / 4
			before = here
		}
	}
}

// ends are every shoot nothing grows from, by its number.
func (made *tree) ends() []int {
	var found []int
	for i, one := range made.shoots {
		if one.last && one.order > 1 {
			found = append(found, i)
		}
	}
	return found
}

// tip is a shoot's end and the way it points there.
func (one shoot) tip() (at, way maths.Vec) {
	end := len(one.path) - 1
	return one.path[end], one.path[end].Sub(one.path[end-1]).Unit()
}

// The bending of a twig under a fruit; picked so that a big ripe lemon turns
// its twig over and a fruitlet hardly moves it.
const mostSag = 95.0

// sag bends a twig down under its load, more at each step as the wood thins.
func (one *shoot) sag() {
	steps := len(one.path) - 1
	old := one.path
	path := []maths.Vec{old[0]}
	turned := maths.Identity
	for i := 1; i <= steps; i++ {
		way := turned.Out(old[i].Sub(old[i-1]))
		over := way.Cross(maths.Up.Neg())
		if over.Len() > 1e-9 {
			share := 2 * float64(i) / float64(steps*(steps+1))
			most := math.Acos(max(-1, min(1, -way.Unit().Y)))
			angle := min(mostSag*maths.Degree*one.load*share, most)
			bend := maths.Rotation(over.Unit(), angle)
			turned = bend.Then(turned)
			way = bend.Out(way)
		}
		path = append(path, path[i-1].Add(way))
	}
	one.path = path
}
