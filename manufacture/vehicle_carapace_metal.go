package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// carapace draws the shell in the part's own finish, its lining, and the metal
// laid on it.
func (spec vehiclePartSpec) carapace(b *showcaseBuild, role slot, hand float64) error {
	made := spec.arched(hand)
	if err := b.skinned(made.slab(0, -made.Thick, 0), b.object.dressed[role]); err != nil {
		return fmt.Errorf("carapace: %w", err)
	}
	low := -made.Thick - liningGap
	lining := made.slab(low, low-liningThick, liningIn)
	if err := b.skinned(lining, b.object.dressed[vehicleMaterials[made.Lining]]); err != nil {
		return fmt.Errorf("carapace lining: %w", err)
	}
	var metal shell
	made.bead(&metal)
	made.studs(&metal)
	for _, line := range made.Inlay {
		made.inlay(&metal, line)
	}
	if len(metal.skin) == 0 {
		return nil
	}
	if err := b.skinned(metal, b.object.dressed[vehicleMaterials[made.Metal]]); err != nil {
		return fmt.Errorf("carapace metal: %w", err)
	}
	return nil
}

// bead is the bar round the rim: down the front, along the outer edge, and back
// up the end, and one along the inner edge.
func (made arch) bead(into *shell) {
	if made.Bead == 0 {
		return
	}
	const steps = 90
	inner := func(t float64) (along, across float64) { return t, 0 }
	outer := func(t float64) (along, across float64) {
		switch {
		case t < .2:
			return 0, t / .2
		case t > .8:
			return 1, (1 - t) / .2
		}
		return (t - .2) / .6, 1
	}
	for _, edge := range []func(float64) (float64, float64){inner, outer} {
		var line, up []maths.Vec
		for i := range steps + 1 {
			along, across := edge(float64(i) / steps)
			at := made.place(along, across, -made.Thick/2)
			if i > 0 && at.Sub(line[len(line)-1]).Len() < 1e-4 {
				continue
			}
			line = append(line, at)
			up = append(up, made.out(along, across))
		}
		into.pipe(line, up, pipeSides, func(float64) (float64, float64) {
			return made.Bead, made.Bead + made.Thick/2
		})
	}
}

// studs stand in the hollows, evenly spaced by length.
func (made arch) studs(into *shell) {
	if made.Stud == 0 {
		return
	}
	many := int(made.long / made.Apart)
	for rib := 1; rib <= made.Ribs; rib++ {
		across := float64(rib) / float64(made.Ribs+1)
		for k := range many {
			along := .05 + .90*(float64(k)+.5*float64(rib%2))/float64(many)
			into.stud(made.place(along, across, -.2*made.Stud), made.out(along, across), made.Stud)
		}
	}
}

// stud adds a low round-headed stud.
func (made *shell) stud(at, out maths.Vec, radius float64) {
	const rows, sides = 4, 12
	side := out.Cross(maths.ZAxis)
	if side.Len() < 1e-3 {
		side = out.Cross(maths.XAxis)
	}
	side = side.Unit()
	over := out.Cross(side)
	place := func(row, i int) (p, n maths.Vec) {
		up, wide := math.Sincos(math.Pi / 2 * float64(row) / rows)
		s, c := math.Sincos(fullTurn * float64(i%sides) / sides)
		flat := side.Scale(c * wide).Add(over.Scale(s * wide))
		if row == rows {
			flat = maths.Vec{}
		}
		return at.Add(flat.Scale(radius)).Add(out.Scale(up * radius * .7)),
			flat.Scale(.7).Add(out.Scale(up)).Unit()
	}
	base := at
	for i := range sides {
		for row := range rows {
			a, na := place(row, i)
			b, nb := place(row, i+1)
			c, nc := place(row+1, i+1)
			d, nd := place(row+1, i)
			made.quad([4]maths.Vec{a, b, c, d}, [4]maths.Vec{na, nb, nc, nd})
		}
		a, _ := place(0, i)
		b, _ := place(0, i+1)
		made.flat(base, b, a, base)
	}
}

// inlay lays a line of metal through its places, with a scroll at each end.
func (made arch) inlay(into *shell, line carapaceLine) {
	wide := made.breadth(line.Points[0][0])
	// a line is drawn in metres, so that a scroll is round
	var flat [][3]float64
	for _, p := range line.Points {
		flat = append(flat, [3]float64{p[0] * made.long, p[1] * wide, 0})
	}
	var path []maths.Vec
	middle := runOf(flat).at
	for i := range middle {
		if i%6 == 0 {
			path = append(path, middle[i])
		}
	}
	path = append(scrolled(path, line.Curl[0], line.Round, true), path...)
	path = append(path, scrolled(path, line.Curl[1], line.Round, false)...)
	var laid, up []maths.Vec
	for _, p := range path {
		along, across := min(max(p.X/made.long, 0), 1), min(max(p.Y/wide, .004), 1)
		at := made.place(along, across, line.Wide*(carapaceLift-.5))
		if len(laid) > 0 && at.Sub(laid[len(laid)-1]).Len() < 1e-4 {
			continue
		}
		laid, up = append(laid, at), append(up, made.out(along, across))
	}
	into.pipe(laid, up, leadSides, func(t float64) (float64, float64) {
		half := line.Wide / 2 * (1 - carapaceTaper*math.Pow(math.Abs(2*t-1), 3))
		return half, half
	})
}

// breadth is how far it is over the dome from edge to edge, in metres.
func (made arch) breadth(along float64) float64 {
	far := 0.0
	for j := range 24 {
		far += made.smooth(along, float64(j+1)/24).Sub(made.smooth(along, float64(j)/24)).Len()
	}
	return far
}

// scrolled is the scroll at one end of a flat line, from where it leaves the
// line in to its heart, or from its heart out if it comes first.
func scrolled(path []maths.Vec, turns, radius float64, first bool) []maths.Vec {
	if turns == 0 || radius == 0 || len(path) < 2 {
		return nil
	}
	from, before := path[len(path)-1], path[len(path)-2]
	if first {
		from, before = path[0], path[1]
	}
	way := math.Atan2(from.Y-before.Y, from.X-before.X)
	hand := math.Copysign(1, turns)
	steps := int(math.Abs(turns) * 28)
	var made []maths.Vec
	at, heading := from, way
	for i := range steps {
		share := float64(i) / float64(steps)
		round := radius * math.Pow(scrollShrink, share)
		step := fullTurn / 28
		at = at.Add(maths.V(math.Cos(heading), math.Sin(heading), 0).Scale(round * step))
		heading += hand * step
		made = append(made, at)
	}
	if first {
		for i, j := 0, len(made)-1; i < j; i, j = i+1, j-1 {
			made[i], made[j] = made[j], made[i]
		}
	}
	return made
}
