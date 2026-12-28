package birds

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// A parrot's shut wing is one long pointed shape, flush with the body from
// the bend at the breast to a tip over the tail. It is one hide, and every
// feather that shows on it, flight feathers and all, is laid on that hide, so
// that nothing stands off it and nothing is seen between.
//
// The bones of the folded arm lie inside it. The flight feathers hung on them
// are not drawn on a shut wing; what is laid here stands for them.

// birdParrotShut is the shut wing's sections, from its tip to its bend, as
// birdShell's are: along the trunk in its length, down and out in its depth
// and half width. Picked from kea seen from the side and behind: the wing a
// little under two thirds of the bird, its top edge over the back, its tip
// short of the tail's.
var birdParrotShut = []birdShellPoint{
	{-.63, .13, .09, .02, .02},
	{-.46, .11, .19, .10, .05},
	{-.24, .11, .34, .20, .09},
	{0, .16, .54, .30, .15},
	{.15, .24, .72, .38, .18},
	{.28, .30, .82, .42, .19},
	{.40, .34, .82, .40, .18},
	{.50, .37, .74, .32, .15},
	{.57, .41, .60, .21, .11},
	{.62, .47, .42, .09, .06}, // turned in under the breast's feathers
	{.63, .49, .26, .03, .03},
}

const (
	birdShutRings = 80
	birdShutLean  = .46 // how far the top edge leans in over the back
)

// shutHide is one shut wing's hide, and the ring at a place along the trunk.
func (body *birdBody) shutHide(frame skeleton.Frame, sign float64) (birdHide, func(float64) float64) {
	last := len(birdParrotShut) - 1
	rows, places := make([][]maths.Vec, birdShutRings), make([]float64, birdShutRings)
	for i := range rows {
		place := float64(i) / (birdShutRings - 1) * float64(last)
		j := min(int(place), last-1)
		p, a := birdParrotShut[max(j-1, 0)], birdParrotShut[j]
		b, q := birdParrotShut[j+1], birdParrotShut[min(j+2, last)]
		ease := func(of func(birdShellPoint) float64) float64 {
			return birdCurve(of(p), of(a), of(b), of(q), place-float64(j))
		}
		places[i] = ease(func(s birdShellPoint) float64 { return s.along })
		down := ease(func(s birdShellPoint) float64 { return s.down })
		out := ease(func(s birdShellPoint) float64 { return s.out })
		high := math.Max(.01, ease(func(s birdShellPoint) float64 { return s.high }))
		thick := math.Max(.01, ease(func(s birdShellPoint) float64 { return s.thick }))
		rows[i] = make([]maths.Vec, birdShellSides)
		for k := range rows[i] {
			angle := 2 * math.Pi * float64(k) / birdShellSides
			up, off := math.Sin(angle), math.Cos(angle)
			lean := birdShutLean * math.Max(0, up) * math.Max(0, up) * math.Min(1, high/.30)
			rows[i][k] = frame.Apply(body.at(places[i], down-high*up,
				sign*(out+thick*off-lean)))
		}
	}
	ring := func(along float64) float64 {
		for i := 1; i < len(places); i++ {
			if along <= places[i] {
				return float64(i-1) + (along-places[i-1])/(places[i]-places[i-1])
			}
		}
		return birdShutRings - 1
	}
	return newBirdHide(rows).wound(), ring
}

// birdShutRow is a row of long feathers laid side by side down a shut wing:
// how many, the columns the first and the last lie at, where their roots are
// along the trunk, where the first's and the last's tips are, their half
// width in metres, and how high they lie over the hide.
type birdShutRow struct {
	group                string
	count                int
	top, low             float64
	root, tipTop, tipLow float64
	half, rise           float64
	spread               float64 // how the tips are spaced; one is evenly
}

// shutRows are the long feathers of a shut wing, the lowest-lying first. The
// primaries step out one behind another to the tip, the secondaries lie over
// them, and the greater coverts over those. Picked, but for the lengths: a
// kea's tertials end between its third and fourth primaries.
func (body *birdBody) shutRows() []birdShutRow {
	size := body.measures.length / .48
	return []birdShutRow{
		{birdPrimary, 10, 15, -9, .06, -.34, -.65, .0105 * size, .0004, 1},
		{birdSecondary, 13, 18, -10, .20, -.10, -.43, .0135 * size, .0014, .8},
		{birdGreater, 16, 19, -11, .30, .10, -.10, .0100 * size, .0026, 1},
	}
}

// shutCoat lays both shut wings, or the left alone when the right is open.
func (dress *birdDresser) shutCoat(frames []skeleton.Frame) {
	body := dress.body
	m := body.measures
	trunk, _ := body.bones.Find("synsacrum")
	covert := body.species.pick("covert", 0)
	wing := body.colour("wing")
	for n, side := range birdSides {
		if dress.opened && side.sign > 0 {
			continue
		}
		hide, ring := body.shutHide(frames[trunk], side.sign)
		dress.under = append(dress.under, birdUnder{hide, body.colour("rim").Scale(1.5)})
		for r, row := range body.shutRows() {
			for i := range row.count {
				share := float64(i) / float64(row.count-1)
				tip := row.tipTop + (row.tipLow-row.tipTop)*math.Pow(share, row.spread)
				at := row.top + (row.low-row.top)*share
				long := (row.root - tip) * m.trunk
				one := func(use int) float64 { return dress.chance(800+10*n+r, i, use) - .5 }
				coat := dress.parrotFlight(birdFeather{group: row.group, sign: 1, share: share},
					long, row.half)
				// a bright stripe runs along the lower edge of the wing alone,
				// on the outer webs that lie outermost there
				stripe := birdWay(0, 1, (share-.52)/.3)
				coat.mark.toward = -1
				switch row.group {
				case birdPrimary:
					coat.mark.outerWeb = .30 * stripe
				case birdSecondary:
					coat.mark.outerWeb *= stripe
					coat.vane = coat.vane.Scale(1.25 - .25*share).Scale(1 - .7*stripe).
						Add(body.colour("webs").Scale(.7 * stripe))
				case birdGreater:
					stripe = birdWay(0, 1, (share-.62)/.2)
					coat.vane = coat.vane.Scale(1 - .8*stripe).
						Add(body.colour("webs").Scale(.8 * stripe))
				}
				quill := birdQuill{ring: ring(row.root) + 1.5*one(1), side: at,
					long: long * (1 + .03*one(2)), half: row.half * (1 + .1*one(3)),
					stand: .012, rise: row.rise * (1 + .3*one(4)), lean: .015 * one(5),
					ruffling: .10 * one(6), flat: birdParrotFlat, number: dress.numbered(coat)}
				dress.sheet.laid(hide, func() { dress.sheet.lay(hide, quill) })
			}
		}
		const small = .21 // where along the trunk the small coverts begin
		dress.coverWound(hide, birdCoat{from: ring(small), to: birdShutRings - .2,
			row: 300 + 100*n, stand: birdParrotStand, flat: birdParrotFlat, rise: .0034,
			slim: birdParrotBroad,
			long: func(at, _ float64) float64 {
				// one straight step after another, not all of it at the bend
				return covert * (1 - .62*(at-ring(small))/(birdShutRings-ring(small)))
			},
			colour: func(at, side float64) maths.Light {
				// dark at the bend, low down, where the wrist lies on the breast
				bend := birdWay(0, 1, (at/birdShutRings-.62)/.2) *
					birdWay(0, 1, (.1-math.Sin(2*math.Pi*side/birdShellSides))/.7)
				one := wing.Scale(1 - .6*bend).Add(body.colour("ear").Scale(.6 * bend))
				return one.Scale(1 + dress.varied(at+float64(200*n), side))
			},
			fringe: func(_, _ float64) maths.Light { return wing },
			mark: func(at, _ float64) *birdVaneMark {
				return body.marked(1 - .45*at/birdShutRings)
			}})
	}
}

// tailCoat covers the root of a parrot's tail, above and below, where the
// back's feathers run out on to it: red and olive over it, olive under.
func (dress *birdDresser) tailCoat(frames []skeleton.Frame) {
	const rings, sides = 30, 40
	body := dress.body
	m := body.measures
	trunk, _ := body.bones.Find("synsacrum")
	rows := make([][]maths.Vec, rings)
	for i := range rows {
		t := float64(i) / (rings - 1) // nought at the tail's end of it
		along := -.10 + .34*t
		wide := .022 + .014*t
		high := .0100 + .0135*t*t // over the tail feathers, not among them
		drop := -birdParrotTailDrop*m.trunk*math.Max(0, -along) - .012*t*t - .020*math.Pow(t, 8)
		rows[i] = make([]maths.Vec, sides)
		for k := range rows[i] {
			angle := 2 * math.Pi * float64(k) / sides
			rows[i][k] = frames[trunk].Apply(maths.V(along*m.trunk,
				drop+high*math.Sin(angle), wide*math.Cos(angle)*m.length/.48))
		}
	}
	hide := newBirdHide(rows)
	dress.under = append(dress.under, birdUnder{hide, body.colour("rim").Scale(1.5)})
	contour := m.contour * m.length
	colour := func(ring, side float64) maths.Light {
		up := birdWay(0, 1, (math.Sin(2*math.Pi*side/sides)+.1)/.5)
		red := .35 + .45*birdWay(0, 1, ring/rings)
		over := body.colour("rump").Scale(red).Add(body.colour("back").Scale(1 - red))
		return body.colour("belly").Scale(1 - up).Add(over.Scale(up))
	}
	dress.cover(hide, birdCoat{from: 1, to: rings - 1, row: 950,
		stand: birdParrotStand, flat: birdParrotFlat, rise: .0005,
		long:   func(_, _ float64) float64 { return .85 * contour },
		colour: colour, fringe: colour,
		mark: func(_, _ float64) *birdVaneMark { return body.marked(.7) }})
}

// birdParrotArmed are the small coverts armCoat stands for.
var birdParrotArmed = []string{birdMedian, birdLesser, birdAlula}

// hiddenWhenShut is whether a parrot's feather hung on the bones is one that
// something laid on a hide stands for.
func (dress *birdDresser) hiddenWhenShut(feather birdFeather) bool {
	switch {
	case feather.group == birdUpperCovert || feather.group == birdUnderCovert:
		return true
	case dress.opened && feather.sign > 0 && slices.Contains(birdParrotArmed, feather.group):
		return true // the opened arm's own coat is laid over these
	case birdOnWing(feather.group) || feather.group == birdScapular:
		return !dress.opened || feather.sign < 0
	}
	return false
}
