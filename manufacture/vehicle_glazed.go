package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/groom"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// vehicleGlazed is a length of a plated hull whose whole top is glass, from a
// sill on one side over to the same on the other. The hull's ends are left open,
// since what is glazed is meant to be looked along as well as out of.
type vehicleGlazed struct {
	// From and To are places along the hull, and Sill how many degrees above
	// level the glass begins on each side.
	From float64 `yaml:"from"`
	To   float64 `yaml:"to"`
	Sill float64 `yaml:"sill"`
	// Hoops are where a bar goes over it, and Bars the angles that bars run
	// along it at, nought to starboard and ninety up.
	Hoops []float64 `yaml:"hoops"`
	Bars  []float64 `yaml:"bars"`
	// Thick is the glass's thickness.
	Thick float64 `yaml:"thick"`
	// Crown is where the plate begins again over the glass, as places along
	// the hull and degrees above level, so that there is glass down each side
	// and plate over the top. Left out, the glass goes right over.
	Crown [][2]float64 `yaml:"crown,omitempty"`
	// Open is a hole in the top of the hull with no glass in it, as under a
	// sail. Its crown is then where the plate stops, and it has no sill.
	Open bool `yaml:"open,omitempty"`
}

var errGlazed = errors.New("glazed goes in a plated hull, from a place on it to one " +
	"a metre or more aft, with a sill of 0 to 80 degrees, glass of 0.01 to 0.2 " +
	"metres, and its hoops and bars within the glass; its crown, if it has one, " +
	"is places in order along the hull, each 5 degrees or more over the sill")

// crownLeast is the least glass there may be between a sill and a crown, in
// degrees round the hull.
const crownLeast = 5

// glass is every length of the hull that is glass or open: Glazed, and Panes.
func (spec vehiclePartSpec) glass() []vehicleGlazed {
	if spec.Glazed == nil {
		return spec.Panes
	}
	return append([]vehicleGlazed{*spec.Glazed}, spec.Panes...)
}

// top is how many degrees above level the glass stops at a place along the
// hull: straight up, where it goes right over.
func (g vehicleGlazed) top(z float64) float64 {
	if len(g.Crown) == 0 {
		return 90
	}
	last := g.Crown[0]
	for _, next := range g.Crown {
		if z <= next[0] && next[0] > last[0] {
			share := max(z-last[0], 0) / (next[0] - last[0])
			return last[1] + (next[1]-last[1])*share
		}
		last = next
	}
	return last[1]
}

// crowned says whether the crown is in order and leaves glass under it.
func (g vehicleGlazed) crowned() bool {
	for i, at := range g.Crown {
		if at[1] < g.Sill+crownLeast || at[1] > 90 ||
			i > 0 && at[0] <= g.Crown[i-1][0] {
			return false
		}
	}
	return !g.Open || len(g.Crown) > 0
}

// barred says whether every hoop and bar is on the glass.
func (g vehicleGlazed) barred() bool {
	for _, z := range g.Hoops {
		if z < g.From || z > g.To {
			return false
		}
	}
	for _, angle := range g.Bars {
		if angle <= g.Sill || angle >= 180-g.Sill {
			return false
		}
	}
	return len(g.Hoops) <= 64 && len(g.Bars) <= 64
}

// checkGlazed says whether a part can be glazed as it asks.
func (spec vehiclePartSpec) checkGlazed() error {
	for _, g := range spec.glass() {
		sound := g.Open || g.Thick >= .01 && g.Thick <= .2
		if spec.Shape != "plated-hull" || g.To-g.From < 1 || g.Sill < 0 ||
			g.Sill > 80 || !sound || !g.crowned() || !g.barred() ||
			g.From < spec.Sections[0][0] ||
			g.To > spec.Sections[len(spec.Sections)-1][0] {
			return fmt.Errorf("%q: %w", spec.Name, errGlazed)
		}
		for _, port := range spec.Ports {
			edge := port.Radius + portDoubler
			up := math.Sin(port.At[1]*maths.Degree) >
				math.Sin(g.foot(port.At[0])*maths.Degree)
			if up && port.At[0]+edge > g.From && port.At[0]-edge < g.To {
				return fmt.Errorf("port %q is where the hull is glass already",
					port.Name)
			}
		}
	}
	return nil
}

// foot is how many degrees above level the plate stops at a place along it.
func (g vehicleGlazed) foot(z float64) float64 {
	if g.Open {
		return g.top(z)
	}
	return g.Sill
}

// drawn is a place on the hull's grid moved to the glass's edge if that passes
// close by, so that the plate stops in a straight line. Plate further than two
// cells below the glass stays where it is.
func (g vehicleGlazed) drawn(z, angle, alongCell, roundCell float64) (float64, float64) {
	under := g.foot(z)*maths.Degree - math.Asin(math.Sin(angle))
	for _, edge := range []float64{g.From, g.To} {
		if math.Abs(z-edge) <= alongCell/2 && under <= 2*roundCell {
			z = edge
		}
	}
	var edges []float64
	if !g.Open {
		edges = append(edges, g.Sill*maths.Degree, math.Pi-g.Sill*maths.Degree)
	}
	if len(g.Crown) > 0 && z >= g.From && z <= g.To {
		top := g.top(z) * maths.Degree
		edges = append(edges, top, math.Pi-top)
	}
	for _, edge := range edges {
		if math.Abs(angle-edge) <= roundCell/2 {
			angle = edge
		}
	}
	return z, angle
}

// whole is how much of its hurts the plate keeps at a place: none at the glass,
// and all of them a few hands away.
func (g vehicleGlazed) whole(z, angle, radius float64) float64 {
	along := max(g.From-z, z-g.To, 0)
	round := max(math.Abs(math.Remainder(angle-math.Pi/2, fullTurn))-(math.Pi/2-g.foot(z)*maths.Degree), 0) * radius
	share := min(math.Hypot(along, round)/(2*portEase), 1)
	return share * share * (3 - 2*share)
}

// holds says whether a place on the plate, by how far along it is and how many
// degrees above level, is where the glass or the opening goes.
func (g vehicleGlazed) holds(z, level float64) bool {
	if z <= g.From || z >= g.To {
		return false
	}
	if g.Open {
		return level > g.top(z)
	}
	return level > g.Sill && (len(g.Crown) == 0 || level < g.top(z))
}

// opened takes the plate out from under the glass.
func (g vehicleGlazed) opened(body *groom.Body) {
	middle := func(face [3]int) maths.Vec {
		sum := body.Points[face[0]].Add(body.Points[face[1]]).Add(body.Points[face[2]])
		return sum.Scale(1. / 3)
	}
	kept := body.Faces[:0]
	for _, face := range body.Faces {
		at := middle(face)
		level := math.Atan2(at.Y, math.Abs(at.X))
		if g.holds(at.Z, level/maths.Degree) {
			continue
		}
		kept = append(kept, face)
	}
	body.Faces = kept
}

// The bars of a glazed hull, in metres; picked.
const (
	glazedCell = .12
	glazedBar  = .040
	glazedSill = .065
)

// glassSpan is how far round the hull one pane goes, in radians, at a place
// along it.
type glassSpan struct{ low, high func(z float64) float64 }

// spans are the panes of a length of glass: one that goes right over, or one
// down each side with the crown between them.
func (g vehicleGlazed) spans() []glassSpan {
	sill := g.Sill * maths.Degree
	still := func(angle float64) func(float64) float64 {
		return func(float64) float64 { return angle }
	}
	if len(g.Crown) == 0 {
		return []glassSpan{{still(sill), still(math.Pi - sill)}}
	}
	return []glassSpan{
		{still(sill), func(z float64) float64 { return g.top(z) * maths.Degree }},
		{func(z float64) float64 { return math.Pi - g.top(z)*maths.Degree },
			still(math.Pi - sill)},
	}
}

// glazing is the glass and its bars. An opening has neither.
func (b *showcaseBuild) glazing(role slot, rows [][]float64, g vehicleGlazed) {
	if g.Open {
		return
	}
	for _, over := range g.spans() {
		b.pane(role, rows, g, over)
	}
}

// pane is one span of the glass, with the bars that cross it and its frame.
func (b *showcaseBuild) pane(role slot, rows [][]float64, g vehicleGlazed, over glassSpan) {
	place := func(z, angle, in float64) maths.Vec {
		at, out := hullAt(rows, z, angle)
		return at.Sub(out.Scale(in))
	}
	wide := place(g.From, over.low(g.From), 0).Len()
	along := max(1, int(math.Ceil((g.To-g.From)/glazedCell)))
	round := 8
	for _, z := range []float64{g.From, (g.From + g.To) / 2, g.To} {
		round = max(round, int(math.Ceil((over.high(z)-over.low(z))*wide/glazedCell)))
	}
	var pile glassPile
	// sheet lays a grid of places, wound to face out of the glass
	sheet := func(n, m int, flip bool, at func(i, j int) maths.Vec) {
		first := len(pile.corners)
		for i := range n + 1 {
			for j := range m + 1 {
				pile.corners = append(pile.corners, at(i, j))
			}
		}
		for i := range n {
			for j := range m {
				a := first + i*(m+1) + j
				c := a + m + 1
				one, two := [3]int{a, a + 1, c}, [3]int{a + 1, c + 1, c}
				if flip {
					one, two = [3]int{a, c, a + 1}, [3]int{a + 1, c, c + 1}
				}
				pile.faces = append(pile.faces, one, two)
			}
		}
	}
	z := func(i int) float64 { return g.From + (g.To-g.From)*float64(i)/float64(along) }
	turned := func(z, share float64) float64 {
		return over.low(z) + (over.high(z)-over.low(z))*share
	}
	turn := func(z float64, j int) float64 { return turned(z, float64(j)/float64(round)) }
	deep := func(k int) float64 { return g.Thick * float64(k) }
	sheet(along, round, false, func(i, j int) maths.Vec { return place(z(i), turn(z(i), j), 0) })
	sheet(along, round, true, func(i, j int) maths.Vec { return place(z(i), turn(z(i), j), g.Thick) })
	sheet(1, round, false, func(k, j int) maths.Vec { return place(g.From, turn(g.From, j), g.Thick-deep(k)) })
	sheet(1, round, true, func(k, j int) maths.Vec { return place(g.To, turn(g.To, j), g.Thick-deep(k)) })
	sheet(along, 1, false, func(i, k int) maths.Vec { return place(z(i), over.low(z(i)), g.Thick-deep(k)) })
	sheet(along, 1, true, func(i, k int) maths.Vec { return place(z(i), over.high(z(i)), g.Thick-deep(k)) })
	pane, err := mesh.New(pile.corners, pile.faces, nil, true)
	if err != nil {
		b.trouble = fmt.Errorf("glazing: %w", err)
		return
	}
	b.object.native = append(b.object.native, thing.Thing{Shape: pane,
		Material: b.object.dressed[showcaseClearGlass], Motion: thing.Still(maths.Local())})
	hoop := func(at, radius float64, finish slot) {
		const steps = 60
		var line []maths.Vec
		for k := range steps + 1 {
			line = append(line, place(at, turned(at, float64(k)/steps), g.Thick/2))
		}
		b.beam(finish, radius, line...)
	}
	bar := func(angle func(z float64) float64, radius float64, finish slot) {
		var line []maths.Vec
		for k := range along/8 + 2 {
			at := g.From + (g.To-g.From)*float64(k)/float64(along/8+1)
			line = append(line, place(at, angle(at), g.Thick/2))
		}
		b.beam(finish, radius, line...)
	}
	for _, at := range g.Hoops {
		hoop(at, glazedBar, showcaseAgedBrass)
	}
	middle := (g.From + g.To) / 2
	for _, angle := range g.Bars {
		at := angle * maths.Degree
		if at > over.low(middle) && at < over.high(middle) {
			bar(func(float64) float64 { return at }, glazedBar*.7, showcaseAgedBrass)
		}
	}
	hoop(g.To, glazedSill, role)
	if len(g.Crown) > 0 {
		// glass down a side has plate at both its ends
		hoop(g.From, glazedSill, role)
	}
	bar(over.low, glazedSill, role)
	bar(over.high, glazedSill, role)
}
