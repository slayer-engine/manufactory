package hung

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How a strand falls. All picked: it need only come to rest.
const (
	// links is metres between two places of a tape, falls the steps it falls
	// for, and evenings the times its links are put right in each.
	links    = .006
	falls    = 2400
	evenings = 60
	stepLong = 1. / 240
	gravity  = 9.81
	// overNeck is metres over the root of the neck it begins at.
	overNeck = .022
	// tapeThick is a tape's, in metres.
	tapeThick = .0011
)

// rubs is how a string comes to rest: calm is the share of its speed it keeps,
// holds the share of a slide that rubbing stops, and turns the least there may
// be across a bend in it, in metres, for beads that touch cannot fold flat.
type rubs struct{ calm, holds, turns float64 }

// A closed round of beads finds its own way down, and a chain that was put on
// with care stays about where it was put. Picked.
var (
	freely  = rubs{calm: .985, holds: .55}
	onCloth = rubs{calm: .95, holds: .93, turns: .019}
)

// bendBy is how many links a bend is measured across.
const bendBy = 5

// opened pushes apart any two places of a string that a fold has brought
// nearer than it can bend.
func opened(at []maths.Vec, least float64, held map[int]bool) {
	for i := range len(at) - bendBy {
		apart := at[i+bendBy].Sub(at[i])
		if far := apart.Len(); far < least && !held[i] && !held[i+bendBy] {
			off := apart.Scale((1 - least/far) / 2)
			at[i], at[i+bendBy] = at[i].Add(off), at[i+bendBy].Sub(off)
		}
	}
}

// strand is each of a strand's rounds, as beads or as tape.
func (made *hanger) strand(row *Strand) ([]Part, error) {
	taken, err := made.body.Take()
	if err != nil {
		return nil, err
	}
	var all []Part
	for _, times := range row.Long {
		long := times * taken["neck"]
		if row.Bead > 0 {
			beads := made.beads(row, long)
			all = append(all, Part{Name: "beads", Stuff: row.Stuff, Shape: solid.Together(beads)})
			continue
		}
		path := made.fallen(long, links, tapeThick)
		out := make([]maths.Vec, len(path))
		for i, at := range path {
			_, out[i] = made.over.At(at)
		}
		// the two ends are one place, at the nape
		path, out = append(path, path[0]), append(out, out[0])
		all = append(all, Part{Name: "tape", Stuff: row.Stuff, Shape: solid.Ribbon(path, out, row.Wide*millimetre, tapeThick)})
		if row.Card != nil {
			all = append(all, made.card(row.Card, path))
		}
	}
	return all, nil
}

// beads are one round of beads, smaller toward the nape.
func (made *hanger) beads(row *Strand, long float64) []*solid.Shape {
	// metres of thread between two
	const knot = .0004
	wide := func(share float64) float64 { // of the way round from the nape
		front := (1 - math.Cos(2*math.Pi*share)) / 2
		return row.Bead * millimetre * (row.Back + (1-row.Back)*front)
	}
	path := made.fallen(long, links/2, row.Bead*millimetre/2)
	whole, gone := 0.0, make([]float64, len(path)+1)
	for i := range path {
		whole += path[(i+1)%len(path)].Sub(path[i]).Len()
		gone[i+1] = whole
	}
	at := func(want float64) maths.Vec {
		i := 0
		for i < len(path)-1 && gone[i+1] < want {
			i++
		}
		share := (want - gone[i]) / (gone[i+1] - gone[i])
		return path[i].Add(path[(i+1)%len(path)].Sub(path[i]).Scale(share))
	}
	var all []*solid.Shape
	ways := [3]maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis}
	for next := wide(0) / 2; next < whole-wide(0)/2; {
		size := wide(next/whole) / 2
		all = append(all, solid.Ball(at(next), ways, [3]float64{size, size, size}))
		next += 2*size + knot
	}
	return all
}

// fallen is a loop so long, hung round the neck and let fall, from the nape
// round by the left. It is worked out in steps and comes out the same always.
func (made *hanger) fallen(long, step, thick float64) []maths.Vec {
	count := int(math.Round(long / step))
	each := long / float64(count)
	root := made.neck()
	round := long / (2 * math.Pi)
	at := make([]maths.Vec, count)
	for i := range at {
		sine, cosine := math.Sincos(2 * math.Pi * float64(i) / float64(count))
		// its back touches the nape, and its front stands ahead
		at[i] = root.Add(maths.V(round*sine, overNeck, round*(1-cosine)-made.napeDeep(root)))
	}
	return made.settled(at, each, thick, freely, nil)
}

// settled is a string let fall from where it is, its places each so far from
// the next. What is held stays; with nothing held it is closed, and its last
// place is as far from its first.
func (made *hanger) settled(at []maths.Vec, each, thick float64, rub rubs, held map[int]bool) []maths.Vec {
	was := slices.Clone(at)
	links := len(at) - 1
	if held == nil {
		links = len(at)
	}
	for range falls {
		for i := range at {
			by := at[i].Sub(was[i]).Scale(rub.calm).Sub(maths.V(0, gravity*stepLong*stepLong, 0))
			if !held[i] {
				was[i], at[i] = at[i], at[i].Add(by)
			}
		}
		for range evenings {
			if rub.turns > 0 {
				opened(at, rub.turns, held)
			}
			for i := range links {
				one, two := i, (i+1)%len(at)
				apart := at[two].Sub(at[one])
				off := apart.Scale((1 - each/apart.Len()) / 2)
				switch {
				case held[one]:
					at[two] = at[two].Sub(off.Scale(2))
				case held[two]:
					at[one] = at[one].Add(off.Scale(2))
				default:
					at[one], at[two] = at[one].Add(off), at[two].Sub(off)
				}
			}
		}
		for i := range at {
			if !held[i] {
				made.rest(&at[i], &was[i], thick, rub.holds)
			}
		}
	}
	return at
}

// rest keeps a place on the outside of whatever it lies on, and holds it a
// little there.
func (made *hanger) rest(at, was *maths.Vec, thick, holds float64) {
	far, out := made.over.At(*at)
	if far >= thick {
		return
	}
	*at = at.Add(out.Scale(thick - far))
	slid := at.Sub(*was)
	slid = slid.Sub(out.Scale(slid.Dot(out)))
	*at = at.Sub(slid.Scale(holds))
}

// napeDeep is how far the back of the neck is behind its middle.
func (made *hanger) napeDeep(root maths.Vec) float64 {
	const stride, most = .002, .12
	deep := 0.0
	for deep < most {
		if far, _ := made.over.At(root.Add(maths.V(0, overNeck, -deep))); far > 0 {
			break
		}
		deep += stride
	}
	return deep
}

// card hangs from the lowest place of a tape, flat against what is there.
func (made *hanger) card(row *Card, path []maths.Vec) Part {
	const drop, thick = .012, .0009
	low := path[0]
	for _, at := range path {
		if at.Y < low.Y {
			low = at
		}
	}
	wide, high := row.Wide*millimetre, row.High*millimetre
	var line, out []maths.Vec
	for k := range 5 {
		at := low.Sub(maths.V(0, drop+high*float64(k)/4, 0))
		if far, way := made.over.At(at); far < 2*thick+tapeThick {
			at = at.Add(way.Scale(2*thick + tapeThick - far))
		}
		line = append(line, at)
	}
	// a card is stiff: it lies along the line from its top to its foot
	first, last := line[0], line[4]
	_, way := made.over.At(first)
	for k := range line {
		line[k] = first.Add(last.Sub(first).Scale(float64(k) / 4))
		out = append(out, maths.V(0, 0, 1).Add(way.Scale(.3)))
	}
	return Part{Name: "card", Stuff: row.Stuff, Shape: solid.Ribbon(line, out, wide, thick)}
}
