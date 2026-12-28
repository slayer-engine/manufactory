package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Cut glass is a thick vessel with facets ground into it. The facets are the
// shape itself, each a flat of its own that bends light its own way, and no
// texture. A band is cut in diamonds, each a pyramid of four flats, or in
// flutes, which are upright flats. What is not cut is round and polished.

// vehicleCut is how a piece is blown and then cut.
type vehicleCut struct {
	// Count is how many diamonds or flutes go round it.
	Count int `yaml:"count"`
	// Outside is [radius, height] from the edge of the foot up to the lip.
	Outside [][2]float64 `yaml:"outside"`
	// Inside goes from the lip down to the middle of the floor, whose radius is
	// nought. Left out, the piece is solid, as a stopper is.
	Inside [][2]float64 `yaml:"inside,omitempty"`
	// Bands are where it is cut, from the bottom up.
	Bands []vehicleCutBand `yaml:"bands"`
	// Star is how deep a star is cut under the foot. Nought is a plain foot.
	Star float64 `yaml:"star,omitempty"`
	// Pour is what is in it.
	Pour *vehiclePour `yaml:"pour,omitempty"`
}

// vehicleCutBand is one cut band.
type vehicleCutBand struct {
	From float64 `yaml:"from"`
	To   float64 `yaml:"to"`
	// Rows is how many rows of diamonds; nought makes flutes.
	Rows int `yaml:"rows,omitempty"`
	// Deep is how far a diamond's corners lie under its point.
	Deep float64 `yaml:"deep,omitempty"`
}

// vehiclePour is a drink.
type vehiclePour struct {
	To float64 `yaml:"to"`
	// Takes is how much of red, green and blue a metre of it takes away.
	Takes [3]float64 `yaml:"takes"`
}

// The optics of the glass and the drink, and how finely the round is cut. Lead
// crystal bends light by about 1.56 and rye, two fifths spirit, by about 1.36:
// textbook figures, recalled. What a metre of crystal takes is picked by eye.
const (
	cutIndex     = 1.56
	cutPourIndex = 1.361 // no other drink's, or a tracer takes them for one
	cutRank      = 4     // the glass outranks what is in it
	cutOver      = .0004 // the drink runs this far into the glass
	cutStep      = .003  // from one ring to the next where it is round, metres
	cutCrease    = 32.0  // degrees: a sharper turn than this stays an edge
	cutFoot      = .90   // of the foot's radius, how far out its star goes
	cutPoint     = .30   // and how far in from there its hollows end
)

// cutTakes is what a metre of lead crystal takes of red, green and blue.
var cutTakes = maths.RGB(1.2, 1.0, 1.5)

// How a strip between two rings is cut.
const (
	stripRound = iota
	stripFlute
	stripDiamond
)

// cutRing is a ring of the piece, and how the strip after it is cut.
type cutRing struct {
	radius, y float64
	odd, even float64 // how far its odd and its even corners are cut in
	strip     int
}

// checkCut refuses a piece that could not be blown or cut.
func (spec vehiclePartSpec) checkCut() (maths.Box, error) {
	c := spec.Cut
	if c == nil || c.Count < 6 || c.Count > 96 || len(c.Outside) < 2 {
		return maths.Box{}, fmt.Errorf("cut glass wants its cut: a count of 6 to 96, " +
			"and an outside of two places or more, [radius, height]")
	}
	wide := 0.0
	for i, p := range c.Outside {
		if !vehicleValues(p[:], 10) || !(p[0] > 0) || (i > 0 && !(p[1] > c.Outside[i-1][1])) {
			return maths.Box{}, fmt.Errorf("outside place %d is over nought in radius and "+
				"higher than the last", i+1)
		}
		wide = max(wide, p[0])
	}
	low, high := c.Outside[0][1], c.Outside[len(c.Outside)-1][1]
	if err := c.checkBands(low, high); err != nil {
		return maths.Box{}, err
	}
	if err := c.checkInside(low, high); err != nil {
		return maths.Box{}, err
	}
	return maths.NewBox(maths.V(-wide, low, -wide), maths.V(wide, high, wide)), nil
}

// checkBands refuses bands that lie over each other or cut through the wall.
func (c vehicleCut) checkBands(low, high float64) error {
	last := low
	for i, band := range c.Bands {
		if band.From < last || !(band.To > band.From) || band.To > high ||
			band.Rows < 0 || band.Rows > 40 || (band.Rows > 0) != (band.Deep > 0) {
			return fmt.Errorf("band %d goes up from the last one within the outside, and "+
				"is flutes, or up to 40 rows of diamonds with a depth", i+1)
		}
		last = band.To
	}
	if !(c.Star >= 0 && c.Star <= .05) {
		return fmt.Errorf("a star is cut up to 0.05 deep")
	}
	return nil
}

// checkInside refuses a hollow that is not in the glass, or a drink that is not
// in the hollow.
func (c vehicleCut) checkInside(low, high float64) error {
	if len(c.Inside) == 0 {
		if c.Pour != nil {
			return fmt.Errorf("a solid piece holds no drink: give it an inside")
		}
		return nil
	}
	end := len(c.Inside) - 1
	for i, p := range c.Inside {
		if !vehicleValues(p[:], 10) || p[0] < 0 || (p[0] == 0) != (i == end) ||
			!(p[1] > low+c.Star) || (i > 0 && p[1] > c.Inside[i-1][1]) || p[1] > high+.01 {
			return fmt.Errorf("inside place %d goes down from the lip, and only the last, "+
				"on the floor, has no radius", i+1)
		}
	}
	if p := c.Pour; p != nil && !(p.To > c.Inside[end][1] && p.To < c.Inside[0][1]) {
		return fmt.Errorf("the drink comes up to somewhere between the floor and the lip")
	}
	return nil
}

// cutRadius is a line's radius at a height, by a smooth run through its places
// that never goes past one of them.
func cutRadius(line [][2]float64, y float64) float64 {
	last := len(line) - 1
	k := 0
	for k < last-1 && y > line[k+1][1] {
		k++
	}
	slope := func(i int) float64 {
		return (line[i+1][0] - line[i][0]) / (line[i+1][1] - line[i][1])
	}
	lean := func(i int) float64 {
		if i == 0 || i == last {
			return slope(min(i, last-1))
		}
		a, b := slope(i-1), slope(i)
		if a*b <= 0 {
			return 0
		}
		return 2 * a * b / (a + b)
	}
	step := line[k+1][1] - line[k][1]
	t := min(max((y-line[k][1])/step, 0), 1)
	return line[k][0]*(1+2*t)*(1-t)*(1-t) + line[k+1][0]*t*t*(3-2*t) +
		step*(lean(k)*t*(1-t)*(1-t)-lean(k+1)*t*t*(1-t))
}

// climb is the rings of the outside, from the foot to the lip.
func (c vehicleCut) climb() []cutRing {
	low, high := c.Outside[0][1], c.Outside[len(c.Outside)-1][1]
	var rings []cutRing
	round := func(from, to float64) {
		steps := max(1, int(math.Ceil((to-from)/cutStep)))
		for i := range steps {
			y := from + (to-from)*float64(i)/float64(steps)
			rings = append(rings, cutRing{radius: cutRadius(c.Outside, y), y: y})
		}
	}
	at := low
	for _, band := range c.Bands {
		if band.From > at {
			round(at, band.From)
		}
		rings = append(rings, c.cut(band)...)
		at = band.To
	}
	if at < high {
		round(at, high)
	}
	return append(rings, cutRing{radius: cutRadius(c.Outside, high), y: high})
}

// cut is the rings of one band, all but its last, which the next strip begins.
func (c vehicleCut) cut(band vehicleCutBand) []cutRing {
	var rings []cutRing
	if band.Rows == 0 {
		steps := max(1, int(math.Ceil((band.To-band.From)/(2*cutStep))))
		for i := range steps {
			y := band.From + (band.To-band.From)*float64(i)/float64(steps)
			r := cutRadius(c.Outside, y)
			rings = append(rings, cutRing{radius: r, y: y, strip: stripFlute,
				odd: r * (1 - math.Cos(math.Pi/float64(c.Count)))})
		}
		return rings
	}
	for i := range 2 * band.Rows {
		y := band.From + (band.To-band.From)*float64(i)/float64(2*band.Rows)
		one := cutRing{radius: cutRadius(c.Outside, y), y: y, strip: stripDiamond, even: band.Deep}
		if i%2 == 1 {
			one.odd, one.even = one.even, one.odd
		}
		rings = append(rings, one)
	}
	return rings
}

// whole is every ring, from the middle of the foot, out, up, over the lip and
// down inside to the floor.
func (c vehicleCut) whole() []cutRing {
	foot := c.Outside[0]
	rings := []cutRing{{y: foot[1] + c.Star, strip: stripFlute}}
	if c.Star > 0 {
		rings = append(rings, cutRing{radius: foot[0] * cutFoot, y: foot[1],
			even: foot[0] * cutPoint})
	}
	rings = append(rings, c.climb()...)
	if len(c.Inside) == 0 {
		return append(rings, cutRing{y: c.Outside[len(c.Outside)-1][1]})
	}
	for _, p := range c.Inside {
		rings = append(rings, cutRing{radius: p[0], y: p[1]})
	}
	return rings
}

// places are a ring's corners.
func (ring cutRing) places(count int) []maths.Vec {
	made := make([]maths.Vec, 2*count)
	for k := range made {
		r := ring.radius - ring.even
		if k%2 == 1 {
			r = ring.radius - ring.odd
		}
		s, c := math.Sincos(math.Pi * float64(k) / float64(count))
		made[k] = maths.V(r*c, ring.y, r*s)
	}
	return made
}

// stripWay is which way the strip after a ring faces, as [out, up]. It is nought
// if the strip has no width.
func stripWay(rings []cutRing, i int) [2]float64 {
	if i < 0 || i >= len(rings)-1 {
		return [2]float64{}
	}
	r, y := rings[i+1].radius-rings[i].radius, rings[i+1].y-rings[i].y
	long := math.Hypot(r, y)
	if long == 0 {
		return [2]float64{}
	}
	return [2]float64{y / long, -r / long}
}

// sharedWay is the way out where two strips meet: the mean of the two, or the
// first's own at an edge.
func sharedWay(own, beside [2]float64) [2]float64 {
	if own[0]*beside[0]+own[1]*beside[1] < math.Cos(cutCrease*maths.Degree) {
		return own
	}
	x, y := own[0]+beside[0], own[1]+beside[1]
	long := math.Hypot(x, y)
	return [2]float64{x / long, y / long}
}

// ground is the piece's skin, facet by facet.
func (c vehicleCut) ground() shell {
	rings := c.whole()
	var made shell
	for i := range len(rings) - 1 {
		low, high := rings[i].places(c.Count), rings[i+1].places(c.Count)
		own := stripWay(rings, i)
		under := sharedWay(own, stripWay(rings, i-1))
		over := sharedWay(own, stripWay(rings, i+1))
		uneven := rings[i].odd != rings[i].even || rings[i+1].odd != rings[i+1].even
		for k := range low {
			next := (k + 1) % len(low)
			corners := [4]maths.Vec{low[k], high[k], high[next], low[next]}
			var normals [4]maths.Vec
			if !uneven && rings[i].strip == stripRound {
				normals = c.outward(k, under, over)
			}
			// a diamond's flats meet along lines from low corner to low corner
			low0 := (k%2 == 0) == (rings[i].even > rings[i].odd)
			if rings[i].strip == stripDiamond && !low0 {
				corners = [4]maths.Vec{high[k], high[next], low[next], low[k]}
			}
			made.quad(corners, normals)
		}
	}
	return made
}

// outward is the ways out at the four corners of a round strip's quad.
func (c vehicleCut) outward(k int, under, over [2]float64) [4]maths.Vec {
	way := func(k int, of [2]float64) maths.Vec {
		s, co := math.Sincos(math.Pi * float64(k) / float64(c.Count))
		return maths.V(of[0]*co, of[1], of[0]*s)
	}
	return [4]maths.Vec{way(k, under), way(k, over), way(k+1, over), way(k+1, under)}
}

// drink is the skin of what is poured, from its floor to its top.
func (c vehicleCut) drink() shell {
	rings := []cutRing{{y: c.Inside[len(c.Inside)-1][1] - cutOver}}
	for i := len(c.Inside) - 2; i >= 0; i-- {
		p, below := c.Inside[i], c.Inside[i+1]
		if p[1] < c.Pour.To {
			rings = append(rings, cutRing{radius: p[0] + cutOver, y: p[1] - cutOver})
			continue
		}
		share := (c.Pour.To - below[1]) / (p[1] - below[1])
		rings = append(rings, cutRing{radius: below[0] + (p[0]-below[0])*share + cutOver, y: c.Pour.To})
		break
	}
	rings = append(rings, cutRing{y: c.Pour.To})
	var made shell
	for i := range len(rings) - 1 {
		low, high := rings[i].places(c.Count), rings[i+1].places(c.Count)
		own := stripWay(rings, i)
		under := sharedWay(own, stripWay(rings, i-1))
		over := sharedWay(own, stripWay(rings, i+1))
		for k := range low {
			next := (k + 1) % len(low)
			made.quad([4]maths.Vec{low[k], high[k], high[next], low[next]}, c.outward(k, under, over))
		}
	}
	return made
}

// clearLook is a clear thing that a lamp's light goes through, in its colour.
func clearLook(name string, index float64, rank int, takes maths.Light) (*thing.Material, error) {
	medium, err := thing.NewClearMedium(name, takes, 1)
	if err != nil {
		return nil, err
	}
	return &thing.Material{Name: name, Colour: maths.Grey(1), Gloss: 1, Index: index,
		Through: 1, Pane: true, Rank: rank, ClearMedium: medium}, nil
}

// cutGlass draws the piece and what is in it.
func (spec vehiclePartSpec) cutGlass(b *showcaseBuild) error {
	look, err := clearLook("cut crystal", cutIndex, cutRank, cutTakes)
	if err != nil {
		return err
	}
	if err := b.skinned(spec.Cut.ground(), look); err != nil || spec.Cut.Pour == nil {
		return err
	}
	takes := spec.Cut.Pour.Takes
	drink, err := clearLook(fmt.Sprintf("a drink that takes %v", takes), cutPourIndex, 1,
		maths.RGB(takes[0], takes[1], takes[2]))
	if err != nil {
		return err
	}
	return b.skinned(spec.Cut.drink(), drink)
}
