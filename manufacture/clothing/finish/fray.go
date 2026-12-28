package finish

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// How a cut edge comes undone. The threads across it have fallen out, and the
// ones that ran to it hang on by themselves. All picked.
const (
	frayApart  = .0007  // metres from a thread to the next, where a row says no other
	frayRoot   = .0016  // how far inside the cloth each begins
	frayDeep   = .0060  // and how far in the way it hangs is measured from
	frayWide   = .00021 // half a thread's thickness
	frayTip    = .45    // of that, left at its end
	frayShort  = .30    // the share of its length that the shortest keeps
	fraySteps  = 7      // places along one
	frayDroop  = .55    // how far the cloth's way turns to straight down, by its end
	frayCurl   = .13    // how far aside it wanders, for its length
	frayBunch  = 6      // threads that cling to each other at their ends
	frayClings = .55    // the share of the way that each goes to its bunch
	frayBlue   = .36    // the share of threads in the cloth's own colour
)

// strand is one loose thread: where it leaves the cloth, and by which ways.
type strand struct{ at, away, out maths.Vec }

// fray hangs loose threads from some raw edges, some in the colour of the
// cloth's face and the rest in that of its back.
func (made *finisher) fray(one pattern.Trim) error {
	if one.Long <= 0 {
		return fmt.Errorf("%w: a fray wants how long it is", ErrFinish)
	}
	apart := one.Apart
	if apart <= 0 {
		apart = frayApart
	}
	for n, whole := range one.Fray {
		ends := made.sheet.Cut.Ends(whole)
		if len(ends) == 0 {
			return fmt.Errorf("%w: a fray along %q, and there is no such edge", ErrFinish, whole)
		}
		if made.isHemmed(whole) {
			return fmt.Errorf("%w: %q is hemmed, and a turned edge does not fray", ErrFinish, whole)
		}
		for _, hand := range []int{pattern.Both, pattern.Left, pattern.Right} {
			end, ok := ends[hand]
			if !ok {
				continue
			}
			chance := rand.New(rand.NewPCG(made.look.Seed+uint64(n), uint64(end.Panel)))
			face, back := &skin{}, &skin{}
			hang(face, back, made.strands(end, apart), one.Long, chance)
			if err := made.frayed(end.Panel, face, back); err != nil {
				return err
			}
		}
	}
	return nil
}

// isHemmed is whether an edge is turned under.
func (made *finisher) isHemmed(whole string) bool {
	return slices.ContainsFunc(made.sheet.Cut.Garment.Trim, func(one pattern.Trim) bool {
		return slices.Contains(one.Hem, whole)
	})
}

// strands are where threads leave an edge, so far from one to the next. One
// that would begin off the cloth, at a corner, is left out.
func (made *finisher) strands(end pattern.End, apart float64) []strand {
	surface := made.maps[end.Panel]
	near := inset(made.line(end), surface.rim, frayRoot)
	deep := inset(made.line(end), surface.rim, frayDeep)
	half := made.sheet.Cloths[end.Panel].Thick / 2
	var all []strand
	gone, next := 0.0, apart/2
	for k := range len(near) - 1 {
		long := math.Hypot(near[k+1][0]-near[k][0], near[k+1][1]-near[k][1])
		for ; next < gone+long; next += apart {
			share := (next - gone) / long
			root, first := surface.find(between(near[k], near[k+1], share))
			in, second := surface.find(between(deep[k], deep[k+1], share))
			if first && second {
				all = append(all, strand{at: root.at.Sub(root.out.Scale(half)), away: root.at.Sub(in.at).Unit(), out: root.out})
			}
		}
		gone += long
	}
	return all
}

// between is a flat place a share of the way from one to another.
func between(from, to pattern.Flat, share float64) pattern.Flat {
	return pattern.Flat{from[0] + share*(to[0]-from[0]), from[1] + share*(to[1]-from[1])}
}

// hang draws the threads, each in one of two skins. They are of any length up
// to the whole, and each bunch draws together toward its ends.
func hang(face, back *skin, all []strand, long float64, chance *rand.Rand) {
	for n, one := range all {
		bunch := all[min(n/frayBunch*frayBunch+frayBunch/2, len(all)-1)]
		pull := bunch.at.Sub(one.at).Scale(frayClings)
		far := long * (frayShort + (1-frayShort)*math.Sqrt(chance.Float64()))
		aside := one.away.Cross(one.out)
		turns, begins, leans := .4+.8*chance.Float64(), chance.Float64(), 2*chance.Float64()-1
		path := make([]maths.Vec, fraySteps)
		for k := range path {
			share := float64(k) / (fraySteps - 1)
			fell := frayDroop * share * share / 2 // of the way it goes, straight down
			sine, cosine := math.Sincos(2 * math.Pi * (turns*share + begins))
			wander := frayCurl * far * share
			path[k] = one.at.Add(one.away.Scale(far * (share - fell))).Sub(maths.V(0, far*fell, 0)).
				Add(pull.Scale(share * share)).
				Add(aside.Scale(wander * (.6*sine + leans))).Add(one.out.Scale(.5 * wander * cosine))
		}
		into := back
		if chance.Float64() < frayBlue {
			into = face
		}
		into.thread(path)
	}
}

// thread is a thin round thing along some places, thinner at its end.
func (one *skin) thread(path []maths.Vec) {
	const sides = 4
	last := len(path) - 1
	way := func(k int) maths.Vec { return path[min(k+1, last)].Sub(path[max(k-1, 0)]).Unit() }
	side, rest := way(0).Cross(maths.V(.31, .62, .72)).Unit(), maths.Vec{}
	first := one.add(path[0], rest, way(0).Neg())
	for k, at := range path {
		along := way(k)
		side = side.Sub(along.Scale(side.Dot(along))).Unit()
		up, wide := along.Cross(side), frayWide*(1-(1-frayTip)*float64(k)/float64(last))
		for _, out := range [sides]maths.Vec{side, up, side.Neg(), up.Neg()} {
			one.add(at.Add(out.Scale(wide)), rest, out)
		}
	}
	tip := one.add(path[last].Add(way(last).Scale(frayWide)), rest, way(last))
	for turn := range sides {
		a, b := first+1+turn, first+1+(turn+1)%sides
		one.faces = append(one.faces, [3]int{first, b, a})
		for k := range last {
			c, d := a+k*sides, b+k*sides
			one.faces = append(one.faces, [3]int{c, d, d + sides}, [3]int{c, d + sides, c + sides})
		}
		one.faces = append(one.faces, [3]int{a + last*sides, b + last*sides, tip})
	}
}

// frayed puts a piece's loose threads with the rest of the garment.
func (made *finisher) frayed(panel int, face, back *skin) error {
	cloth := made.face(made.sheet.Cloths[panel])
	for _, one := range []struct {
		skin   *skin
		colour textiles.Colour
	}{{face, cloth.Colour}, {back, cloth.Back}} {
		if len(one.skin.faces) == 0 {
			continue
		}
		done, err := one.skin.thing(&thing.Material{Name: made.sheet.Cut.Garment.Name + " fray", Colour: light(one.colour),
			Gloss: .03, Index: 1.5, Satin: .85})
		if err != nil {
			return err
		}
		made.made = append(made.made, done)
	}
	return nil
}
