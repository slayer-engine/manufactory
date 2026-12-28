package drape

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/measure"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// How pieces are laid before they are sewn, in metres. All picked: the body
// is thin when the cloth goes round it, so near enough is enough.
const (
	laidOut   = .11  // how far ahead or behind a flat piece stands
	laidEase  = .045 // how soon it comes round to its side seams
	apartLegs = .004 // the least a leg's cloth stays on its own side
	capRise   = .020 // how far over the joint a sleeve's head begins
	strapLift = .035 // how far over the shoulder a strap passes
)

// layer puts the pieces of one cut garment round one wearer.
type layer struct {
	cut   *pattern.Cut
	body  *measure.Body
	waist float64
	// turned are each panel's runs of edge that go round to the other side
	// of the wearer.
	turned [][][]pattern.Flat
}

// lay is every panel's points round the posed wearer, and the panels'
// triangles turned to face out.
func lay(cut *pattern.Cut, body *measure.Body) ([][]maths.Vec, error) {
	made := &layer{cut: cut, body: body, waist: cut.Names["waist-height"], turned: turnedEdges(cut)}
	laid := make([][]maths.Vec, len(cut.Panels))
	for i := range cut.Panels {
		put, err := made.panel(i)
		if err != nil {
			return nil, fmt.Errorf("%s, piece %s: %w", cut.Garment.Name, cut.Panels[i].Name, err)
		}
		laid[i] = put
	}
	return laid, nil
}

// turnedEdges finds, for each panel, the edges sewn to a piece on another
// side of the wearer.
func turnedEdges(cut *pattern.Cut) [][][]pattern.Flat {
	made := make([][][]pattern.Flat, len(cut.Panels))
	add := func(end pattern.End) {
		panel := cut.Panels[end.Panel]
		var line []pattern.Flat
		for _, id := range panel.Edges[end.Edge] {
			line = append(line, panel.Points[id])
		}
		made[end.Panel] = append(made[end.Panel], line)
	}
	for _, seam := range cut.Seams {
		one, two := cut.Panels[seam.One.Panel].Lay, cut.Panels[seam.Two.Panel].Lay
		if one.Side != two.Side && one.On != pattern.Strap && two.On != pattern.Strap {
			add(seam.One)
			add(seam.Two)
		}
	}
	return made
}

// facing turns triangles so they face away from the heart of what they are
// laid on.
func facing(faces [][3]int, at []maths.Vec, heart func(maths.Vec) maths.Vec) [][3]int {
	out := 0.0
	for _, face := range faces {
		a, b, c := at[face[0]], at[face[1]], at[face[2]]
		middle := a.Add(b).Add(c).Scale(1. / 3)
		out += b.Sub(a).Cross(c.Sub(a)).Dot(middle.Sub(heart(middle)))
	}
	if out >= 0 {
		return faces
	}
	made := make([][3]int, len(faces))
	for i, face := range faces {
		made[i] = [3]int{face[0], face[2], face[1]}
	}
	return made
}

// panel lays one panel, and turns its triangles to face out.
func (made *layer) panel(index int) ([]maths.Vec, error) {
	panel := made.cut.Panels[index]
	hand := float64(panel.Hand)
	if panel.Hand == pattern.Both {
		hand = 1
	}
	side := measure.Left
	if hand < 0 {
		side = measure.Right
	}
	axis := made.body.Bones[measure.Trunk].From
	spine := func(at maths.Vec) maths.Vec { return maths.V(axis.X, at.Y, axis.Z) }
	place, heart := made.flat(index, hand, axis), spine
	bones := []string{measure.Trunk}
	limb := func(upper, lower string) {
		run := newLimb(panel, made.body.Bones[measure.Side(side, upper)], made.body.Bones[measure.Side(side, lower)], hand)
		bones = []string{measure.Side(side, upper), measure.Side(side, lower)}
		place, heart = run.place, run.heart
	}
	switch lay := panel.Lay; {
	case lay.On == pattern.Strap:
		place = made.strap(panel, hand, axis)
		heart = func(at maths.Vec) maths.Vec { return maths.V(at.X, made.waist+.6*made.cut.Names["neck-up"], axis.Z) }
	case lay.On == pattern.OnArm:
		limb(measure.UpperArm, measure.Forearm)
	case lay.On == pattern.OnLeg && lay.Side == "":
		limb(measure.Thigh, measure.Shin)
	case lay.On == pattern.OnLeg:
		bones = append(bones, measure.Side(side, measure.Thigh), measure.Side(side, measure.Shin))
	case lay.On == pattern.OnTrunk && lay.Side == "":
		place = made.round(panel, axis, 0)
	case lay.On == pattern.OnNeck:
		place = made.necked(panel, hand, axis)
	case lay.On == pattern.OnHead:
		bone, ok := made.body.Bones[measure.Head]
		if !ok {
			return nil, fmt.Errorf("%w: it goes on a head, and there is none", ErrDrape)
		}
		axis = bone.From
		place, bones = made.round(panel, axis, bone.From.Y-made.waist), []string{measure.Head}
	case lay.On != pattern.OnTrunk:
		return nil, fmt.Errorf("%w: nothing to lay it on is called %q", ErrDrape, lay.On)
	}
	put := make([]maths.Vec, len(panel.Points))
	for i, at := range panel.Points {
		put[i] = place(at)
	}
	// which way is out is seen at rest, before the pose
	made.cut.Panels[index].Faces = facing(panel.Faces, put, heart)
	for i, at := range put {
		put[i] = made.body.Carried(at, bones...)
	}
	return put, nil
}

// flat lays a piece ahead of the wearer or behind, coming round at the edges
// that are sewn to the other side.
func (made *layer) flat(index int, hand float64, axis maths.Vec) func(pattern.Flat) maths.Vec {
	panel := made.cut.Panels[index]
	ahead := 1.0
	if panel.Lay.Side == pattern.Back {
		ahead = -1
	}
	return func(at pattern.Flat) maths.Vec {
		away := math.Inf(1)
		for _, line := range made.turned[index] {
			away = min(away, pattern.ToLine(line, at, false))
		}
		x := at[0]
		if panel.Lay.On == pattern.OnLeg {
			low, high := across(panel, at[1])
			if least := max(low, apartLegs); high > least+apartLegs {
				x = least + (x-low)/max(high-low, 1e-9)*(high-least)
			}
		}
		deep := (laidOut + panel.Lay.Off) * (1 - math.Exp(-away/laidEase))
		return maths.V(axis.X+hand*x, made.waist+panel.Lay.At+at[1], axis.Z+ahead*deep)
	}
}

// across is how far a panel goes from side to side at a height on it.
func across(panel pattern.Panel, height float64) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for k := range panel.Rim {
		a, b := panel.Points[k], panel.Points[(k+1)%panel.Rim]
		if (a[1]-height)*(b[1]-height) > 0 {
			continue
		}
		for _, one := range [2]pattern.Flat{a, b} {
			at := one[0]
			if a[1] != b[1] {
				at = a[0] + (height-a[1])/(b[1]-a[1])*(b[0]-a[0])
			}
			low, high = min(low, at), max(high, at)
		}
	}
	return low, high
}

// round lays a piece as a ring, x nought ahead.
func (made *layer) round(panel pattern.Panel, axis maths.Vec, up float64) func(pattern.Flat) maths.Vec {
	return func(at pattern.Flat) maths.Vec {
		low, high := across(panel, at[1])
		half := max((high-low)/2, 1e-3)
		sine, cosine := math.Sincos(math.Pi * (at[0] - (low+high)/2) / half)
		radius := half/math.Pi + panel.Lay.Off
		return maths.V(axis.X+radius*sine, made.waist+up+panel.Lay.At+at[1], axis.Z+radius*cosine)
	}
}

// How a scarf is laid, in metres and turns of a circle. All picked.
const (
	neckRoom  = .030 // between the neck and its inner edge
	neckLift  = .050 // how far over the root of the neck that edge begins
	neckRound = .33  // of a turn, from the nape to where it starts down
	neckLeans = .60  // how far out for each metre across it, and the rest down
	neckAhead = .12  // how far ahead of the neck its ends hang
)

// necked lays a strip round the back of the neck and down in front.
func (made *layer) necked(panel pattern.Panel, hand float64, axis maths.Vec) func(pattern.Flat) maths.Vec {
	radius := made.cut.Names["neck"]/(2*math.Pi) + neckRoom + panel.Lay.Off
	high := made.waist + made.cut.Names["nape-up"] + neckLift + panel.Lay.At
	falls := math.Sqrt(1 - neckLeans*neckLeans)
	return func(at pattern.Flat) maths.Vec {
		angle := min(at[0]/radius, 2*math.Pi*neckRound)
		sine, cosine := math.Sincos(angle)
		down := at[0] - angle*radius
		// it comes forward as it starts down, as far as it is to hang
		ahead := neckAhead * (1 - math.Exp(-down/neckAhead))
		out := maths.V(hand*sine, 0, -cosine)
		across := out.Scale(neckLeans * at[1]).Sub(maths.V(0, falls*at[1], 0))
		if down > 0 { // and turns to lie flat on the chest
			flat := maths.V(hand*at[1], 0, 0)
			across = across.Add(flat.Sub(across).Scale(1 - math.Exp(-down/neckAhead)))
		}
		return maths.V(axis.X, high-down, axis.Z+ahead).Add(out.Scale(radius)).Add(across)
	}
}

// strap lays a strip over a shoulder, its foot behind and its head in front.
func (made *layer) strap(panel pattern.Panel, hand float64, axis maths.Vec) func(pattern.Flat) maths.Vec {
	low, high := math.Inf(1), math.Inf(-1)
	for _, at := range panel.Points {
		low, high = min(low, at[1]), max(high, at[1])
	}
	from, to := panel.Lay.From, panel.Lay.To
	top := made.body.TopAt((math.Abs(from[0])+to[0])/2) + strapLift + panel.Lay.Off
	deep := laidOut + panel.Lay.Off + .01
	first := maths.V(hand*from[0], made.waist+from[1], axis.Z-deep)
	last := maths.V(hand*to[0], made.waist+to[1], axis.Z+deep)
	// the handles that take a cubic's middle to the top of the shoulder
	peak := (4*top - (first.Y+last.Y)/2) / 3
	one, two := maths.V(first.X, peak, first.Z), maths.V(last.X, peak, last.Z)
	return func(at pattern.Flat) maths.Vec {
		t := (at[1] - low) / (high - low)
		left := 1 - t
		mid := first.Scale(left * left * left).Add(one.Scale(3 * t * left * left)).
			Add(two.Scale(3 * t * t * left)).Add(last.Scale(t * t * t))
		return mid.Add(maths.V(hand*at[0], 0, 0))
	}
}

// limbs is a piece laid round an arm or a leg at rest.
type limbs struct {
	upper, lower measure.Bone
	hand         float64
	top, half    float64
}

// newLimb measures a piece for the limb it goes round.
func newLimb(panel pattern.Panel, upper, lower measure.Bone, hand float64) limbs {
	made := limbs{upper: upper, lower: lower, hand: hand, top: math.Inf(-1)}
	for _, at := range panel.Points {
		made.top = max(made.top, at[1])
		made.half = max(made.half, math.Abs(at[0]))
	}
	made.top += panel.Lay.At
	return made
}

// run is the middle of the limb a way down it, and which way it goes there.
func (limb limbs) run(down float64) (at, along maths.Vec) {
	upper := limb.upper.To.Sub(limb.upper.From)
	if long := upper.Len(); down > long {
		along = limb.lower.To.Sub(limb.lower.From).Unit()
		return limb.lower.From.Add(along.Scale(down - long)), along
	}
	along = upper.Unit()
	return limb.upper.From.Add(along.Scale(down)), along
}

// place is round the limb: x nought is outermost, and x goes round by the
// front.
func (limb limbs) place(at pattern.Flat) maths.Vec {
	middle, along := limb.run(limb.top - at[1] - capRise)
	aside := maths.V(limb.hand, 0, 0)
	aside = aside.Sub(along.Scale(aside.Dot(along))).Unit()
	sine, cosine := math.Sincos(math.Pi * at[0] / limb.half)
	radius := limb.half / math.Pi
	return middle.Add(aside.Scale(radius * cosine)).Add(maths.V(0, 0, radius*sine))
}

// heart is the middle of the limb nearest a place.
func (limb limbs) heart(at maths.Vec) maths.Vec {
	_, along := limb.run(0)
	down := at.Sub(limb.upper.From).Dot(along)
	middle, _ := limb.run(down)
	return middle
}
