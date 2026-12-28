package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A medallion rug is thick. Each knot is a tuft that stands by itself, all
// leaning one way. Where feet have been the pile is lower and paler and leans
// every way. At its long sides one sees how thick it is, over a wound cord; at
// its ends the pile stops short of a flat woven band, whose warp is knotted into
// tassels.

// How the pile is, in shares of a knot or of the pile's height.
const (
	pileRoot   = .55  // how high two tufts are one, of the pile
	pileUneven = .20  // how much longer one tuft is than another
	pileNap    = .30  // how far a tip leans, of a knot
	pileTurn   = 2.4  // radians that a trodden tuft may be turned
	pilePale   = 1.3  // shades paler that wholly worn wool is
	pileSplay  = .004 // metres that the edge's tufts lean out
)

// The cord, the woven band and the tassels, in metres.
const (
	cordThick  = .0045
	cordSides  = 6
	kilimHigh  = .0032
	kilimRib   = .0045 // from one rib of the band to the next
	tasselOf   = 4     // warps knotted into one
	tasselKnot = .28   // of its length, where the knot is
	tasselRibs = 5     // straight pieces along a warp
)

// rugPile is all the wool of one colour and shade.
type rugPile struct {
	points, normals []maths.Vec
	faces           [][3]int
}

// quad adds a flat piece with four corners.
func (pile *rugPile) quad(p, q, s, t maths.Vec) {
	first, up := len(pile.points), q.Sub(p).Cross(t.Sub(p)).Unit()
	pile.points = append(pile.points, p, q, s, t)
	pile.normals = append(pile.normals, up, up, up, up)
	pile.faces = append(pile.faces, [3]int{first, first + 1, first + 2},
		[3]int{first, first + 2, first + 3})
}

// rugLoom is a rug being tied.
type rugLoom struct {
	vehicleRug
	seed       uint64
	wide, long float64
	across, up int // knots
	lots       []rugPile
}

// loom is a loom set up for the part's rug.
func (spec vehiclePartSpec) loom() *rugLoom {
	r := *spec.Rug
	made := &rugLoom{vehicleRug: r, seed: spec.Seed, wide: spec.Size[0],
		long: spec.Size[2], across: int(spec.Size[0] / r.Knot),
		up: int(spec.Size[2] / r.Knot)}
	made.lots = make([]rugPile, len(r.Colours)*rugLots)
	return made
}

// at is the place of a corner between knots; half steps are knots' middles.
func (loom *rugLoom) at(i, j float64) (x, z float64) {
	return (i - float64(loom.across)/2) * loom.Knot,
		(j - float64(loom.up)/2) * loom.Knot
}

// gone is the share of the pile that has been trodden away at a place.
func (loom *rugLoom) gone(x, z float64) float64 {
	most := 0.0
	for _, one := range loom.Medallion.Worn {
		out := math.Hypot(x-one[0], z-one[1]) / one[2]
		out *= 1 + .25*noise.Fractal(loom.seed+21, x*5, 0, z*5, 2)
		most = max(most, one[3]*math.Exp(-out*out))
	}
	return most
}

// root is the place two tufts part, over a corner.
func (loom *rugLoom) root(i, j int) maths.Vec {
	x, z := loom.at(float64(i), float64(j))
	return maths.V(x, loom.lie(x, z, loom.seed)+
		loom.Pile*pileRoot*(1-loom.gone(x, z)), z)
}

// lot is the wool a knot is tied in: its colour, by the figure, and the shade
// of the dye it came out of, which wear makes paler.
func (loom *rugLoom) lot(x, z float64) *rugPile {
	dye := noise.Fractal(loom.seed+6, x*.8, 0, z*9, 3) +
		.35*noise.Fractal(loom.seed+5, x*160, 0, z*160, 1)
	shade := int(math.Round(1 + dye*1.6 + pilePale*loom.gone(x, z)))
	shade = min(max(shade, 0), rugLots-1)
	return &loom.lots[loom.figured(x, z, loom.wide, loom.long)*rugLots+shade]
}

// tuft ties the knot at a place: four sides that meet at its tip.
func (loom *rugLoom) tuft(i, j int) {
	x, z := loom.at(float64(i)+.5, float64(j)+.5)
	pile, gone := loom.lot(x, z), loom.gone(x, z)
	fine := noise.Fractal(loom.seed+5, x*160, 0, z*160, 1)
	turn := pileTurn * gone * 2 *
		noise.Fractal(loom.seed+22, x*22, 0, z*22, 2)
	sin, cos := math.Sincos(turn)
	nap := pileNap * loom.Knot
	high := loom.Pile * (1 - gone) * (1 + pileUneven*fine)
	tip := maths.V(x+nap*sin+.2*loom.Knot*fine,
		loom.lie(x, z, loom.seed)+high, z+nap*cos)
	rim := [4]maths.Vec{loom.root(i, j), loom.root(i, j+1),
		loom.root(i+1, j+1), loom.root(i+1, j)}
	first := len(pile.points)
	pile.points = append(pile.points, tip, rim[0], rim[1], rim[2], rim[3])
	pile.normals = append(pile.normals, maths.V(0, 1, 0))
	for _, at := range rim {
		out := at.Sub(tip).Add(maths.V(0, loom.Knot*.9, 0))
		pile.normals = append(pile.normals, out.Unit())
	}
	for k := range 4 {
		pile.faces = append(pile.faces,
			[3]int{first, first + 1 + k, first + 1 + (k+1)%4})
	}
}

// foot is under a place on the rug's edge, on the floor and leaning out.
func (loom *rugLoom) foot(at, out maths.Vec) maths.Vec {
	low := loom.lie(at.X, at.Z, loom.seed)
	return maths.V(at.X, low, at.Z).Add(out.Scale(pileSplay))
}

// sides are the four edges, each tuft's own colour down to the floor.
func (loom *rugLoom) sides() {
	edge := func(from, to maths.Vec, x, z float64, out maths.Vec) {
		loom.lot(x, z).quad(from, loom.foot(from, out), loom.foot(to, out), to)
	}
	aft, fore := maths.V(0, 0, 1), maths.V(0, 0, -1)
	for i := range loom.across {
		x, z := loom.at(float64(i)+.5, float64(loom.up)-.5)
		edge(loom.root(i, loom.up), loom.root(i+1, loom.up), x, z, aft)
		edge(loom.root(i+1, 0), loom.root(i, 0), x, -z, fore)
	}
	right, left := maths.V(1, 0, 0), maths.V(-1, 0, 0)
	for j := range loom.up {
		x, z := loom.at(float64(loom.across)-.5, float64(j)+.5)
		edge(loom.root(loom.across, j+1), loom.root(loom.across, j), x, z, right)
		edge(loom.root(0, j), loom.root(0, j+1), -x, z, left)
	}
}

// cords are the wound edges along the two long sides.
func (loom *rugLoom) cords() {
	pile := &loom.lots[rugStem*rugLots+1]
	ring := func(hand float64, j, k int) maths.Vec {
		x, z := loom.at(float64(loom.across), float64(j))
		sin, cos := math.Sincos(2 * math.Pi * float64(k) / cordSides)
		thick := cordThick * (1 + .10*float64(j%2)) // the turns of its yarn
		return maths.V(hand*(x+cordThick+thick*cos),
			loom.lie(hand*x, z, loom.seed)+cordThick*1.1+thick*sin, z)
	}
	for _, hand := range [2]float64{1, -1} {
		for j := range loom.up {
			for k := range cordSides {
				a, b := ring(hand, j, k), ring(hand, j, k+1)
				c, d := ring(hand, j+1, k+1), ring(hand, j+1, k)
				if hand > 0 {
					pile.quad(a, b, c, d)
				} else {
					pile.quad(d, c, b, a)
				}
			}
		}
	}
}

// ends are the woven bands, in ribs, and the tassels past them.
func (loom *rugLoom) ends() {
	pile := &loom.lots[rugLine*rugLots+1]
	x, z := loom.at(float64(loom.across), float64(loom.up))
	kilim := loom.Medallion.Kilim
	ribs := max(1, int(kilim/kilimRib))
	for _, end := range [2]float64{-1, 1} {
		at := func(side float64, half int) maths.Vec {
			high := kilimHigh * (.55 + .45*float64(half%2))
			return maths.V(side*x, high,
				end*(z+kilim*float64(half)/float64(2*ribs)))
		}
		for half := range 2 * ribs {
			a, b := at(-end, half), at(-end, half+1)
			c, d := at(end, half+1), at(end, half)
			pile.quad(a, b, c, d)
		}
		for i := range loom.across {
			loom.warp(pile, i, end, z+kilim)
		}
	}
}

// warp is one thread of the fringe, out from an end to its tassel's knot, and
// loose past it.
func (loom *rugLoom) warp(pile *rugPile, i int, end, from float64) {
	x, _ := loom.at(float64(i)+.5, 0)
	first := i / tasselOf * tasselOf
	gather, _ := loom.at(float64(first)+tasselOf/2., 0)
	stray := func(salt uint64) float64 {
		return noise.Fractal(loom.seed+salt, x*70, end, 0, 1)
	}
	long := loom.Fringe * (.88 + .24*stray(9))
	slant := loom.Knot * noise.Fractal(loom.seed+8, float64(first)*.31, end, 0, 2)
	at := func(t, side float64) maths.Vec {
		near := maths.Smooth(0, tasselKnot, t)
		loose := max(0, t-tasselKnot)
		here := x + (gather+(x-gather)*.16-x)*near +
			(x-gather)*loose*.9 + 3*slant*loose
		high := .0012 + .0022*math.Exp(-math.Pow((t-tasselKnot)/.07, 2))
		return maths.V(here+side*loom.Knot*.16, high, end*(from+long*t))
	}
	for k := range tasselRibs {
		t, u := float64(k)/tasselRibs, float64(k+1)/tasselRibs
		pile.quad(at(t, -end), at(u, -end), at(u, end), at(t, end))
	}
}

// medallionRug ties the whole of it, a mesh for each colour and shade.
func (spec vehiclePartSpec) medallionRug(b *showcaseBuild) error {
	loom := spec.loom()
	for j := range loom.up {
		for i := range loom.across {
			loom.tuft(i, j)
		}
	}
	loom.sides()
	loom.cords()
	if loom.Fringe > 0 {
		loom.ends()
	}
	for index, pile := range loom.lots {
		if len(pile.faces) == 0 {
			continue
		}
		piece, err := mesh.New(pile.points, pile.faces, pile.normals, true)
		if err != nil {
			return fmt.Errorf("rug: %w", err)
		}
		dyed := loom.Colours[index/rugLots]
		shade := .78 + .22*float64(index%rugLots)
		b.object.native = append(b.object.native, thing.Thing{Shape: piece,
			Motion: thing.Still(maths.Local()), Material: &thing.Material{
				Name: fmt.Sprintf("rug wool, %s, %d", spec.Name, index),
				Colour: maths.RGB(dyed[0]*shade, dyed[1]*shade,
					dyed[2]*shade), Satin: .95}})
	}
	return nil
}
