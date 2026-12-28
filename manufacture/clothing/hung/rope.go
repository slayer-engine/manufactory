package hung

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How a coil is laid up, and the clip it hangs from. All picked.
const (
	ropeStep   = .0045 // metres along it
	strandsIn  = 3
	layLong    = 7.   // of its thickness, from a strand round to itself
	coilWide   = .058 // half the coil's breadth
	bindTurns  = 4
	clipLong   = .098
	clipWide   = .056
	clipThick  = .0050 // half of its bar
	hipAhead   = .30   // how far ahead of the side it hangs, in radians
	underWaist = .012
)

// rope is a coil at one hip, bound at its neck, and the clip that holds it.
func (made *hanger) rope(row *Rope) ([]Part, error) {
	taken, err := made.body.Take()
	if err != nil {
		return nil, err
	}
	sign := 1.0
	if row.Hand == measure.Right {
		sign = -1
	}
	sine, cosine := math.Sincos(hipAhead)
	out := maths.V(sign*cosine, 0, sine)
	aside := maths.YAxis.Cross(out)
	from := maths.V(made.body.Bones[measure.Trunk].From.X, taken["waist-height"]-underWaist, made.body.Bones[measure.Trunk].From.Z)
	anchor := made.outside(from, out)
	thick := row.Thick * millimetre / 2
	top := anchor.Add(out.Scale(clipThick)).Sub(maths.V(0, .78*clipLong, 0))
	var path []maths.Vec
	long, turns := row.Long*millimetre/2, float64(row.Turns)
	count := int(turns * 2 * math.Pi * math.Hypot(coilWide, long) / math.Sqrt2 / ropeStep)
	for k := range count + 1 {
		share := float64(k) / float64(count)
		s, c := math.Sincos(2 * math.Pi * turns * share)
		loop := math.Floor(turns * share)
		// no two loops of a coil are of one size
		size := 1 + .07*math.Sin(2.4*loop) + .03*math.Sin(4*math.Pi*share)
		at := top.Add(aside.Scale(coilWide * size * s * (1 - .45*(1+c)/2))).Sub(maths.V(0, long*size*(1-c), 0)).
			Add(out.Scale(2 * thick * (.5 + turns*share*.62)))
		path = append(path, made.clear(at, out, thick))
	}
	all := []Part{{Name: "rope", Stuff: row.Stuff, Shape: laidUp(path, thick)}}
	binding := bound(top, out, aside, thick, turns)
	for k, at := range binding {
		binding[k] = made.clear(at, out, thick)
	}
	all = append(all, Part{Name: "binding", Stuff: row.Stuff, Shape: laidUp(binding, thick)})
	// a clip does not bend: it stands off by what its deepest place wants
	hooked := clip(row.Clip, anchor, out, aside)
	off := 0.0
	for _, part := range hooked {
		for _, at := range part.Shape.Points {
			off = max(off, made.clear(at, out, 0).Sub(at).Dot(out))
		}
	}
	for _, part := range hooked {
		for i, at := range part.Shape.Points {
			part.Shape.Points[i] = at.Add(out.Scale(off))
		}
	}
	return append(all, hooked...), nil
}

// outside is where a line from inside somebody comes out of all they wear.
func (made *hanger) outside(from, way maths.Vec) maths.Vec {
	const stride, most = .002, .45
	gone := most
	for ; gone > 0; gone -= stride {
		if far, _ := made.over.At(from.Add(way.Scale(gone))); far < 0 {
			break
		}
	}
	return from.Add(way.Scale(gone + stride))
}

// clear is a place moved out until it is off whatever is there.
func (made *hanger) clear(at, out maths.Vec, thick float64) maths.Vec {
	const tries = 200
	for range tries {
		far, _ := made.over.At(at)
		if far >= thick {
			break
		}
		at = at.Add(out.Scale(max(thick-far, .0005)))
	}
	return at
}

// bound is the rope's own end wound round the coil under its top.
func bound(top, out, aside maths.Vec, thick, turns float64) []maths.Vec {
	const steps = 40
	wide, deep := coilWide*.62, thick*(1.5+turns*.75)
	var path []maths.Vec
	for k := range bindTurns*steps + 1 {
		share := float64(k) / steps
		s, c := math.Sincos(2 * math.Pi * share)
		path = append(path, top.Sub(maths.V(0, .034+2.05*thick*share, 0)).
			Add(aside.Scale(wide*s)).Add(out.Scale(thick*(1+turns*.62)+deep*c)))
	}
	return path
}

// laidUp is a rope of three strands twisted along a path.
func laidUp(path []maths.Vec, thick float64) *solid.Shape {
	last := len(path) - 1
	side := maths.V(.31, .52, .79)
	var sides, ups []maths.Vec
	gone := make([]float64, len(path))
	for k := range path {
		along := path[min(k+1, last)].Sub(path[max(k-1, 0)]).Unit()
		side = side.Sub(along.Scale(side.Dot(along))).Unit()
		sides, ups = append(sides, side), append(ups, along.Cross(side))
		if k > 0 {
			gone[k] = gone[k-1] + path[k].Sub(path[k-1]).Len()
		}
	}
	var all []*solid.Shape
	for strand := range strandsIn {
		var line []maths.Vec
		for k, at := range path {
			s, c := math.Sincos(2 * math.Pi * (gone[k]/(layLong*thick) + float64(strand)/strandsIn))
			line = append(line, at.Add(sides[k].Scale(.5*thick*c)).Add(ups[k].Scale(.5*thick*s)))
		}
		all = append(all, solid.Sweep(line, maths.V(.31, .52, .79), func(float64) solid.Section {
			return solid.Section{Side: .54 * thick, Up: .54 * thick}
		}, 0))
	}
	return solid.Together(all)
}

// clip is a carabiner: a bent bar, and the gate that closes it.
func clip(stuff Stuff, top, out, aside maths.Vec) []Part {
	place := func(x, y float64) maths.Vec {
		return top.Add(aside.Scale(x * clipWide / 2)).Sub(maths.V(0, (y-.10)*clipLong, 0)).Add(out.Scale(clipThick * 1.4))
	}
	bar := solid.Curved([]maths.Vec{place(.80, .20), place(.66, .05), place(.10, 0), place(-.66, .06), place(-.92, .26),
		place(-.92, .55), place(-.90, .82), place(-.52, .97), place(.10, 1), place(.66, .94), place(.78, .80)}, 8)
	gate := []maths.Vec{place(.80, .185), place(.79, .5), place(.78, .815)}
	round := func(size float64) func(float64) solid.Section {
		return func(float64) solid.Section { return solid.Section{Side: size, Up: size} }
	}
	return []Part{{Name: "clip", Stuff: stuff, Shape: solid.Sweep(bar, out, round(clipThick), 0)},
		{Name: "gate", Stuff: stuff, Shape: solid.Sweep(gate, out, round(.72*clipThick), 0)}}
}
