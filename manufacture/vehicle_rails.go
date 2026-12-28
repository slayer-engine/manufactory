package manufacture

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
)

// How a body made of rails is cut.
const (
	railQuarter = 48   // places round a quarter: under two degrees each
	railLeast   = 2    // the fewest places between two rails
	railNear    = .003 // metres: rings nearer than this are one ring
	railsLeast  = 4    // the middle of the top, two more and the belly
	railsMost   = 32
	railLong    = 64 // the most points in one rail
)

// vehicleRail is a line running the length of a body on its starboard
// side: the crown of a wing, a belt, a sill. The first rail is the middle
// of the top and the last the middle of the belly, and the skin runs
// through all of them in the order they are written.
type vehicleRail struct {
	Name string `yaml:"name"`
	// Edge keeps an edge all along the rail. Without it the skin is
	// round there.
	Edge bool `yaml:"edge"`
	// Points are [along, out, up], in metres, from nose to tail.
	Points [][3]float64 `yaml:"points"`
}

// checkRails refuses rails that no skin can run through.
func (spec vehiclePartSpec) checkRails() error {
	if spec.Shape != "body" || spec.Panels != nil || len(spec.Sections) != 0 ||
		len(spec.Crease)+len(spec.CrossSection)+len(spec.Ends) != 0 {
		return errors.New("rails make a body by themselves: leave out " +
			"sections, cross-section, crease, ends and panels")
	}
	if len(spec.Rails) < railsLeast || len(spec.Rails) > railsMost {
		return fmt.Errorf("a body has %d to %d rails, the middle of the top "+
			"first and the middle of the belly last", railsLeast, railsMost)
	}
	nose, tail := math.NaN(), math.NaN()
	for i, rail := range spec.Rails {
		last := len(rail.Points) - 1
		if last < 1 || last >= railLong {
			return fmt.Errorf("rail %q has 2 to %d points", rail.Name,
				railLong)
		}
		for k, p := range rail.Points {
			middle := i == 0 || i == len(spec.Rails)-1
			switch {
			case !vehicleValues(p[:], 10000) || p[1] < 0:
				return fmt.Errorf("rail %q point %d is [along, out, up] with "+
					"out not under nought", rail.Name, k+1)
			case middle && p[1] != 0:
				return fmt.Errorf("rail %q is the middle: out is nought",
					rail.Name)
			case k > 0 && p[0]-rail.Points[k-1][0] < railNear:
				return fmt.Errorf("rail %q point %d is not aft of the one "+
					"before", rail.Name, k+1)
			}
		}
		if i == 0 {
			nose, tail = rail.Points[0][0], rail.Points[last][0]
		}
		if rail.Points[0][0] != nose || rail.Points[last][0] != tail {
			return fmt.Errorf("rail %q runs from %g to %g, and the first rail "+
				"from %g to %g: all start and end together", rail.Name,
				rail.Points[0][0], rail.Points[last][0], nose, tail)
		}
	}
	return nil
}

// railCurves are the rails as curves along the body, out and up.
func railCurves(rails []vehicleRail) []geometry.Curve {
	curves := make([]geometry.Curve, len(rails))
	for i, rail := range rails {
		at := make([]float64, len(rail.Points))
		rows := make([][]float64, len(rail.Points))
		for k, p := range rail.Points {
			at[k], rows[k] = p[0], []float64{p[1], p[2]}
		}
		curves[i] = geometry.NewCurve(at, rows,
			geometry.Shaping{Lengths: []int{0, 1}, Dome: true,
				Even: true})
	}
	return curves
}

// railRings are the places along the body that rings go: every rail's own
// samples, and close to either side of an edge that crosses the body, so
// that it is shaded as an edge where it is one and nowhere else.
func railRings(curves []geometry.Curve) []float64 {
	var all []float64
	for _, curve := range curves {
		for _, one := range curve.Samples(smoothStep, []int{0, 1}) {
			all = append(all, one.Param)
			if one.Crease {
				all = append(all, one.Param-railNear, one.Param+railNear)
			}
		}
	}
	slices.Sort(all)
	// The first and last samples are the ends; what an edge put past them
	// is not on the body.
	nose, tail := curves[0].At(math.Inf(-1)).Param, curves[0].At(math.Inf(1)).Param
	kept := []float64{nose}
	for _, z := range all {
		if z-kept[len(kept)-1] >= railNear*(1-1e-9) && tail-z >= railNear {
			kept = append(kept, z)
		}
	}
	return append(kept, tail)
}

// railWaist is which rail is widest, by its mean over the body: where one
// quarter of a ring ends and the next begins.
func railWaist(rails []vehicleRail) int {
	best, most := 1, 0.0
	for i := 1; i+1 < len(rails); i++ {
		sum := 0.0
		for _, p := range rails[i].Points {
			sum += p[1]
		}
		if mean := sum / float64(len(rails[i].Points)); mean > most {
			best, most = i, mean
		}
	}
	return best
}

// railTurn is how far the skin turns at a rail, in radians, by the straight
// lines to the rails beside it. An edge turns all at once and needs no places.
func railTurn(rails []vehicleRail, row [][2]float64, i int) float64 {
	if i == 0 || i == len(row)-1 || rails[i].Edge {
		return 0
	}
	way := func(a, b [2]float64) maths.Vec {
		return maths.V(b[0]-a[0], b[1]-a[1], 0).Unit()
	}
	in, out := way(row[i-1], row[i]), way(row[i], row[i+1])
	return math.Acos(min(1, max(-1, in.Dot(out))))
}

// railSteps shares a quarter's places among its spans, by a mean of how long
// each is and how far the skin turns in it, so that a tight roll is as smooth
// as a door. No span has fewer than the least.
func railSteps(rails []vehicleRail, rows [][][2]float64, from, to int) []int {
	const seen = .02 // radians, so that a flat quarter has a whole to share
	long := make([]float64, to-from)
	for _, row := range rows {
		far, turn := make([]float64, len(long)), make([]float64, len(long))
		length, turned := viewNear, seen
		for i := range long {
			a, b := row[from+i], row[from+i+1]
			far[i] = math.Hypot(b[0]-a[0], b[1]-a[1])
			turn[i] = (railTurn(rails, row, from+i) +
				railTurn(rails, row, from+i+1)) / 2
			length, turned = length+far[i], turned+turn[i]
		}
		for i := range long {
			long[i] += far[i]/length + turn[i]/turned
		}
	}
	whole := 0.0
	for _, one := range long {
		whole += one
	}
	steps := make([]int, len(long))
	left := railQuarter
	for i := range long {
		steps[i] = max(railLeast, int(railQuarter*long[i]/whole))
		left -= steps[i]
	}
	for left != 0 { // the widest steps take what is over, or give what is short
		pick, by := 0, left/max(left, -left)
		for i := range steps {
			if by > 0 && long[i]/float64(steps[i]) >
				long[pick]/float64(steps[pick]) ||
				by < 0 && steps[i] > steps[pick] {
				pick = i
			}
		}
		steps[pick] += by
		left -= by
	}
	return steps
}

// railSheet is the skin through a body's rails.
func railSheet(rails []vehicleRail) sheet {
	curves := railCurves(rails)
	places := railRings(curves)
	rows := make([][][2]float64, len(places))
	for k, z := range places {
		for _, curve := range curves {
			v := curve.At(z).Values
			rows[k] = append(rows[k], [2]float64{v[0], v[1]})
		}
	}
	waist, last := railWaist(rails), len(rails)-1
	steps := append(railSteps(rails, rows, 0, waist),
		railSteps(rails, rows, waist, last)...)
	rings := make([][]maths.Vec, len(places))
	at := make([]float64, len(places))
	for k, z := range places {
		half := railHalf(rails, rows[k], steps)
		at[k] = float64(k)
		// from the starboard waist up over the deck, down to port and back
		// under: the half line read backward, mirrored, and backward again
		put := func(p [2]float64, hand float64) {
			rings[k] = append(rings[k], maths.V(hand*p[0], p[1], z))
		}
		for i := railQuarter; i > 0; i-- {
			put(half[i], 1)
		}
		for i := range 2 * railQuarter {
			put(half[i], -1)
		}
		for i := 2 * railQuarter; i > railQuarter; i-- {
			put(half[i], 1)
		}
	}
	return newSheet(rings, at, make([]bool, len(places)))
}

// railHalf is one half of a ring, from the middle of the top to the middle
// of the belly: a cubic with even curvature through each run of rails
// between two edges, so many places to each span.
func railHalf(rails []vehicleRail, row [][2]float64, steps []int) [][2]float64 {
	const least = 1e-6 // metres, between rails that have run together
	along := make([]float64, len(row))
	for i := 1; i < len(row); i++ {
		along[i] = along[i-1] + max(least,
			math.Hypot(row[i][0]-row[i-1][0], row[i][1]-row[i-1][1]))
	}
	last := len(row) - 1
	half := [][2]float64{row[0]}
	from := 0
	for to := 1; to <= last; to++ {
		if to != last && !rails[to].Edge {
			continue
		}
		var bends [2][]float64
		for axis := range bends {
			values := make([]float64, 0, to-from+1)
			for i := from; i <= to; i++ {
				values = append(values, row[i][axis])
			}
			// at the middle, up is level and out goes straight on, since the
			// other side is the mirror of this one
			level := func(end int) bool {
				return axis == 1 && (end == 0 || end == last) && !rails[end].Edge
			}
			bends[axis] = geometry.EvenBends(along[from:to+1], values,
				level(from), level(to))
		}
		for i := from; i < to; i++ {
			for step := 1; step <= steps[i]; step++ {
				share := float64(step) / float64(steps[i])
				var p [2]float64
				for axis := range p {
					p[axis] = bentAt(along[i+1]-along[i], row[i][axis],
						row[i+1][axis], bends[axis][i-from],
						bends[axis][i-from+1], share)
				}
				p[0] = max(0, p[0])
				half = append(half, p)
			}
		}
		from = to
	}
	return half
}

// bentAt is that cubic a share of the way over one span.
func bentAt(wide, low, high, bendLow, bendHigh, share float64) float64 {
	rest := 1 - share
	return rest*low + share*high + wide*wide/6*
		((rest*rest*rest-rest)*bendLow+(share*share*share-share)*bendHigh)
}

// railSections are a body's sections as its rails give them, one at each
// place any rail has a point: half width, keel and deck.
func railSections(rails []vehicleRail) [][]float64 {
	made := railSheet(rails)
	var rows [][]float64
	last := math.Inf(-1)
	for _, ring := range made.rings {
		z := ring[0].Z
		knot := slices.ContainsFunc(rails, func(rail vehicleRail) bool {
			return slices.ContainsFunc(rail.Points, func(p [3]float64) bool {
				return math.Abs(p[0]-z) < railNear
			})
		})
		if !knot || z-last < railNear {
			continue
		}
		last = z
		box := maths.NewBox(ring[0], ring[0])
		for _, p := range ring {
			box = enclosing(box, maths.NewBox(p, p))
		}
		rows = append(rows, []float64{z, box.Max.X, box.Min.Y, box.Max.Y})
	}
	return rows
}

// railBounds is the box of a body's skin.
func railBounds(made sheet) maths.Box {
	box := maths.NewBox(made.rings[0][0], made.rings[0][0])
	for _, ring := range made.rings {
		for _, p := range ring {
			box = enclosing(box, maths.NewBox(p, p))
		}
	}
	return box
}
