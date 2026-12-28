package eyewear

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// Glasses are a pair on somebody.
type Glasses struct {
	Row   Row
	front *front
	// turn and at put the front's own space on the head.
	turn maths.Orientation
	at   maths.Vec
	arms [2][]maths.Vec
	// Sits is how they sit.
	Sits Sits
}

// Sits is how a pair sits on somebody, in millimetres but for Size. It is
// about the glasses, and says nothing of anybody's face.
type Sits struct {
	// Size is how much bigger than its file the pair was made.
	Size float64
	// Vertex is from the pupils to the backs of the lenses, and Clear the
	// least there is anywhere between the front and the skin.
	Vertex, Clear float64
	// Pads are how far each pad reaches in from the rim to the nose, the
	// left first. A pad that found no nose reaches -1.
	Pads [2]float64
	// Aside is how far out a pupil is from the middle of its lens, at the
	// most, and less than nought is in toward the nose. Over is how far the
	// lower one is above the lenses' middle.
	Aside, Over float64
	// Behind is how much of each arm there is to go down behind its ear.
	Behind [2]float64
	// Pressed is how far the arms are in the skin, at the most.
	Pressed float64
}

// How a pair is fitted, in metres where it is not said. All picked, by what
// opticians aim for.
const (
	usual      = .001 // metres to a millimetre of the file, for a usual head
	smallest   = .90  // the sizes a pair is made in, as shares of its file
	largest    = 1.12
	overTemple = .008  // how much wider a front is than the head behind it
	atTemple   = -.030 // where that is, behind the pupils
	pupilOver  = .003  // how far over a lens's middle a pupil is
	vertex     = .0120
	farthest   = .0230
	forward    = .0004
	skinGap    = .0006 // what is left between the front and the skin
	lashes     = .0030 // and between a lens's back and the lids
	padLow     = -.20  // of a lens's height: where the pads are
	padDeep    = .010
	padStep    = .0002
	// an arm is bent where the ear is, and its end cut to lie behind it
	leastBehind = .012
	mostBehind  = .030
)

// Fit puts a pair on somebody.
func Fit(row Row, face Face) (*Glasses, error) {
	head := face.Head()
	eyes := face.Pupils[0].Add(face.Pupils[1]).Scale(.5)
	made := &Glasses{Row: row, turn: maths.About(maths.XAxis, row.Tilt*math.Pi/180)}
	made.Sits.Size = 1
	var wide float64
	for _, sign := range signs {
		at, met := head.Meets(eyes.Add(maths.V(sign*sideFar, 0, atTemple)), maths.V(-sign, 0, 0))
		if !met {
			return nil, fmt.Errorf("%w: there is no head beside the eyes", ErrEyewear)
		}
		wide += math.Abs(at.X - eyes.X)
	}
	made.front = newFront(row, usual)
	made.Sits.Size = min(max((wide+overTemple)/(2*made.front.end), smallest), largest)
	made.front = newFront(row, usual*made.Sits.Size)
	made.at = maths.V(face.Bridge.X, eyes.Y-made.Sits.Size*pupilOver, 0)
	made.seat(head, eyes)
	made.rest(head)
	for k := range signs {
		made.reach(k, face.Ears[k], head)
	}
	made.measured(face)
	return made, nil
}

// placed is a place of the flat front, on the head.
func (made *Glasses) placed(flat maths.Vec) maths.Vec {
	return made.at.Add(made.turn.Out(made.front.bent(flat)))
}

// unplaced is a place on the head, on the flat front.
func (made *Glasses) unplaced(at maths.Vec) maths.Vec {
	return made.front.flattened(made.turn.In(at.Sub(made.at)))
}

// near is the skin the front could touch, taken once: a front comes no
// nearer than so far to the rest.
func (made *Glasses) near(head *solid.Skin, eyes maths.Vec) []maths.Vec {
	var all []maths.Vec
	for _, at := range head.Points() {
		if at.Z > eyes.Z-.035 && math.Abs(at.Y-eyes.Y) < .045 && math.Abs(at.X-eyes.X) < .085 {
			all = append(all, at)
		}
	}
	return all
}

// seat finds how far ahead the front goes: near enough to see through well,
// and clear of the brow, the cheeks, the nose and the lids.
func (made *Glasses) seat(head *solid.Skin, eyes maths.Vec) {
	skin := made.near(head, eyes)
	back := made.glassBack(maths.V(made.front.eye(), 0, 0))
	pupil := made.placed(maths.V(made.front.eye(), made.front.unit*3, back)).Z
	made.at.Z = eyes.Z + vertex - pupil
	most := made.at.Z + farthest - vertex
	for made.at.Z < most {
		if made.clear(skin) >= skinGap {
			return
		}
		made.at.Z += forward
	}
}

// clear is the least there is between the front and some skin. Skin nearer a
// lens than lashes are long counts as touching.
func (made *Glasses) clear(skin []maths.Vec) float64 {
	least := math.Inf(1)
	for _, at := range skin {
		flat := made.unplaced(at)
		least = min(least, made.front.column(flat.X, flat.Y)(flat.Z))
		aside := math.Abs(flat.X) - made.front.middle
		if made.front.open(aside, flat.Y) < 0 {
			least = min(least, made.glassBack(flat)-flat.Z-lashes+skinGap)
		}
	}
	return least
}

// rest puts a pad against each side of the nose.
func (made *Glasses) rest(head *solid.Skin) {
	one := made.front
	high := padLow * one.unit * one.row.Lens.High
	for k, sign := range signs {
		made.Sits.Pads[k] = -1
		edge := one.noseSide(high)
		best := math.Inf(1)
		for deep := one.unit; deep < padDeep; deep += .0005 {
			at, out, gap, met := made.met(head, sign, edge, high, -deep)
			// a pad that goes back less far is stiffer
			if !met || gap+.3*deep >= best {
				continue
			}
			best = gap + .3*deep
			made.Sits.Pads[k] = 1000 * math.Hypot(gap, deep)
			one.pads[k] = one.against(made.turn.In(at.Sub(made.at)), made.turn.In(out),
				one.bent(maths.V(sign*(edge+one.unit), high+one.unit, 0)))
		}
	}
}

// noseSide is how far from the middle the rim's edge toward the nose is, at a
// height.
func (one *front) noseSide(high float64) float64 {
	x := one.unit
	for x < one.eye() && one.open(x-one.middle, high) > one.width(x-one.middle, high) {
		x += padStep
	}
	return x
}

// met is where a line in from the rim comes to the side of the nose.
func (made *Glasses) met(head *solid.Skin, sign, edge, high, deep float64) (at, out maths.Vec, gap float64, met bool) {
	for x := edge; x > 0; x -= padStep {
		at = made.placed(maths.V(sign*x, high, deep))
		far, way := head.Off(at, .004)
		if far <= 0 {
			return at.Sub(way.Scale(far)), way, edge - x, true
		}
	}
	return at, out, 0, false
}

// against is a pad flat on the skin at a place. That, the way out there and
// the pad's root are all in the front's own space.
func (one *front) against(at, out, root maths.Vec) *pad {
	made := &pad{half: [3]float64{one.unit * 1.5, one.unit * 5.5, one.unit * 3.4}, root: root}
	if one.row.Rim.Wire {
		made.half = [3]float64{one.unit * 1.0, one.unit * 6.5, one.unit * 3.6}
	}
	up := maths.V(0, 1, 0)
	up = up.Sub(out.Scale(up.Dot(out))).Unit()
	made.middle = at.Add(out.Scale(made.half[0]))
	made.ways = [3]maths.Vec{out, up, out.Cross(up)}
	return made
}

// reach bends an arm from its hinge, over the ear and down behind it.
func (made *Glasses) reach(k int, ear maths.Vec, head *solid.Skin) {
	one, temple, sign := made.front, made.Row.Temple, signs[k]
	unit := one.unit
	hinge := made.placed(maths.V(sign*(one.end-unit*temple.Thick/2), unit*made.Row.Hinge,
		-unit*(made.Row.Rim.Deep/2+endBack)))
	half := func(share float64) solid.Section { return temple.section(unit, share) }
	bend := ear.Add(maths.V(0, half(.7).Up+skinGap/2, 0))
	along := bend.Sub(hinge).Len()
	behind := min(max(unit*temple.Long-along, leastBehind), mostBehind)
	made.Sits.Behind[k] = 1000 * (unit*temple.Long - along)
	down := maths.V(-sign*.16, -.80, -.55).Unit()
	const steps, turn = 64, .010 // how many places, and metres of the bend
	whole := along + behind
	path := make([]maths.Vec, steps+1)
	way := bend.Sub(hinge).Unit()
	for i := range path {
		gone := whole * float64(i) / steps
		// a line to the ear, eased into a line down behind it
		over := gone - along
		eased := 0.0
		switch {
		case over >= turn:
			eased = over
		case over > -turn:
			eased = (over + turn) * (over + turn) / (4 * turn)
		}
		path[i] = hinge.Add(way.Scale(gone - eased)).Add(down.Scale(eased))
	}
	made.arms[k] = path
	made.eased(path, head, half)
}

// Arms are the middles of the two arms from hinge to end, the left first.
func (made *Glasses) Arms() [2][]maths.Vec { return made.arms }

// section is half an arm's size across and up, a share of the way along it.
func (temple Temple) section(unit, share float64) solid.Section {
	high := temple.High + (temple.End-temple.High)*maths.Smooth(0, .85, share)
	return solid.Section{Side: unit * temple.Thick / 2, Up: unit * high / 2}
}

// eased moves an arm off the skin wherever it is in it, and evens it out, so
// that it lies along the head as a bent arm does.
func (made *Glasses) eased(path []maths.Vec, head *solid.Skin, half func(float64) solid.Section) {
	const rounds, fixed = 24, 2
	last := len(path) - 1
	pushed := func() {
		made.Sits.Pressed = 0
		for i := fixed; i <= last; i++ {
			cut := half(float64(i) / float64(last))
			far, out := head.Off(path[i], .012)
			along := path[min(i+1, last)].Sub(path[i-1]).Unit()
			side := maths.XAxis.Sub(along.Scale(along.X)).Unit()
			// how far the arm goes toward the skin from its own middle
			size := math.Abs(out.Dot(side))*cut.Side + math.Abs(out.Dot(side.Cross(along)))*cut.Up
			if deep := size + skinGap/2 - far; deep > 0 && out.Len() > 0 {
				path[i] = path[i].Add(out.Scale(deep))
			}
		}
	}
	for range rounds {
		pushed()
		before := path[0]
		for i := 1; i < last; i++ {
			was := path[i]
			if i >= fixed {
				path[i] = was.Scale(.5).Add(before.Add(path[i+1]).Scale(.25))
			}
			before = was
		}
	}
	pushed()
}

// measured is how the pair sits, once it is on.
func (made *Glasses) measured(face Face) {
	one, sits := made.front, &made.Sits
	eyes := face.Pupils[0].Add(face.Pupils[1]).Scale(.5)
	head := face.Head()
	pads := one.pads
	one.pads = [2]*pad{} // they are meant to touch
	sits.Clear = 1000 * made.clear(made.near(head, eyes))
	one.pads = pads
	sits.Over = math.Inf(1)
	for k, sign := range signs {
		flat := made.unplaced(face.Pupils[k])
		sits.Vertex = max(sits.Vertex, 1000*(made.glassBack(maths.V(flat.X, flat.Y, 0))-flat.Z))
		if off := sign*flat.X - one.eye(); !made.Row.Lens.Whole && math.Abs(off) > math.Abs(sits.Aside)/1000 {
			sits.Aside = 1000 * off
		}
		sits.Over = min(sits.Over, 1000*flat.Y)
		for i, at := range made.arms[k] {
			cut := made.Row.Temple.section(one.unit, float64(i)/float64(len(made.arms[k])-1))
			far, _ := head.Off(at, .012)
			sits.Pressed = max(sits.Pressed, 1000*(min(cut.Side, cut.Up)-far))
		}
	}
}
