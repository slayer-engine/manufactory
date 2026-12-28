package finish

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// How a band is drawn round an edge.
const (
	bandAcross = 5      // steps from its sewn side to its fold
	bandStep   = .0035  // metres to each step along it
	bandSmooth = 10     // times its line is evened, so that it lies as rib does
	bandIn     = .0008  // metres in from the raw edge its fold is found by
	bandPlump  = .0009  // metres its middle stands over its sides
	bandOver   = .00006 // metres it lies off the cloth where it is sewn
)

// rib puts a band round some edges: a strip of its own cloth folded over the
// raw edge, so that it stands on both sides of it.
func (made *finisher) rib(one pattern.Trim) error {
	for _, whole := range one.Rib {
		ends := made.sheet.Cut.Ends(whole)
		if len(ends) == 0 {
			return fmt.Errorf("%w: a band on %q, and there is no such edge", ErrFinish, whole)
		}
		left, right := ends[pattern.Left], ends[pattern.Right]
		if len(ends) == 2 && left.Panel == right.Panel {
			// a piece cut on a fold has both halves of the edge, and one band
			if line := met(made.line(left), made.line(right)); line != nil {
				if err := made.band(one, left.Panel, line, whole); err != nil {
					return err
				}
				continue
			}
		}
		for _, hand := range []int{pattern.Both, pattern.Left, pattern.Right} {
			end, ok := ends[hand]
			if !ok {
				continue
			}
			if err := made.band(one, end.Panel, made.line(end), whole); err != nil {
				return err
			}
		}
	}
	return nil
}

// met is two lines as one, where an end of each is at the same place, and
// nothing where none is.
func met(one, two []pattern.Flat) []pattern.Flat {
	const same = 1e-6 // metres
	back := func(line []pattern.Flat) []pattern.Flat {
		turned := slices.Clone(line)
		slices.Reverse(turned)
		return turned
	}
	for _, first := range [][]pattern.Flat{one, back(one)} {
		for _, second := range [][]pattern.Flat{two, back(two)} {
			end, start := first[len(first)-1], second[0]
			if math.Hypot(end[0]-start[0], end[1]-start[1]) < same {
				return append(slices.Clone(first), second[1:]...)
			}
		}
	}
	return nil
}

// band is a strip along one line on a panel.
func (made *finisher) band(one pattern.Trim, panel int, along []pattern.Flat, whole string) error {
	cloth := made.sheet.Cloths[panel]
	if one.Cloth != "" {
		var err error
		if cloth, err = made.named(one.Cloth); err != nil {
			return err
		}
	}
	line, chartHere := evened(along, bandStep), made.maps[panel]
	folds := chartHere.row(inset(line, chartHere.rim, bandIn))
	feet := chartHere.row(inset(line, chartHere.rim, one.Wide))
	strip := &chart{}
	var put []maths.Vec
	for k, edge := range folds {
		foot := feet[k]
		fold := edge.at.Add(edge.at.Sub(foot.at).Unit().Scale(one.Proud))
		for m := range bandAcross + 1 {
			share := float64(m) / bandAcross
			out := foot.out.Scale(1 - share).Add(edge.out.Scale(share)).Unit()
			lift := bandOver + bandPlump*4*share*(1-share)
			put = append(put, foot.at.Add(fold.Sub(foot.at).Scale(share)).Add(out.Scale(lift)))
			strip.flat = append(strip.flat, pattern.Flat{float64(k) * bandStep, share * one.Wide})
		}
	}
	strip.grid(len(folds)-1, bandAcross)
	// it goes over the edge, pressed as flat as one more thickness of it
	thick := cloth.Thick + made.sheet.Cloths[panel].Thick
	strip.lay(put, thick, folds[len(folds)/2].out)
	done, err := strip.slab(thick).thing(made.material(cloth, made.sheet.Cut.Garment.Name+" band "+whole, nil, nil))
	made.made = append(made.made, done)
	return err
}

// row is where a line of flat places is now, evened but for its two ends. A
// place just past the piece is taken as the nearest on it.
func (one *chart) row(line []pattern.Flat) []spot {
	row := make([]spot, len(line))
	for k, at := range line {
		here, ok := one.find(at)
		if !ok {
			here = one.nearest(at)
		}
		row[k] = here
	}
	for range bandSmooth {
		before := row[0].at
		for k := 1; k < len(row)-1; k++ {
			was := row[k].at
			row[k].at = was.Scale(.5).Add(before.Add(row[k+1].at).Scale(.25))
			row[k].out = row[k-1].out.Add(row[k].out).Add(row[k+1].out).Unit()
			before = was
		}
	}
	return row
}

// nearest is the point of the cloth nearest a flat place off its edge.
func (one *chart) nearest(at pattern.Flat) spot {
	best := 0
	far := func(k int) float64 { return pattern.ToLine([]pattern.Flat{one.flat[k], one.flat[k]}, at, false) }
	for k := range one.flat {
		if far(k) < far(best) {
			best = k
		}
	}
	return spot{at: one.at[best], out: one.out[best]}
}
