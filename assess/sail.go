package assess

import (
	"context"
	"fmt"
	"math"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeSailThrough is a sail that something goes through: a stay, a shroud,
// a spar, or another sail.
const CodeSailThrough = "sail-through"

// CodeSailFull is a spinnaker too flat or too full to be flying.
const CodeSailFull = "sail-full"

// ClothPart says that a solid is a sail. Edge is the line round it, where
// it may rightly touch what holds it.
type ClothPart struct {
	Edge []maths.Vec
	// Flown is the sort of a spinnaker, symmetric or asymmetric, and Full how
	// deep that is across, as a share of its width. Another sail has neither.
	Flown string
	Full  float64
}

// The limits of the sail checks.
const (
	// sailHeld is how near its edge a sail may be gone through, in metres: it
	// is laced, hanked or shackled on there.
	sailHeld = .4
	// clothFine is how small a face is cut up when it is held against a
	// solid with no triangles, in metres. A thin rod is over twice this.
	clothFine = .004
)

// flying is how full a spinnaker of a sort is: the least, the most, and what
// to write when it is neither.
type flying struct{ least, most, good float64 }

// flyings are by sort, picked by eye from photographs, 2026-12-23.
var flyings = map[string]flying{
	"symmetric":  {.22, .40, .30},
	"asymmetric": {.16, .34, .25},
}

// SailCriterion asks of every sail whether anything goes through it, and of
// a spinnaker whether it is full enough to fly.
func SailCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.sail",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			parts := solidsOf(subject)
			var found []sassess.Finding
			for i, one := range parts {
				if one.part.Cloth == nil {
					continue
				}
				found = append(found, one.ballooned()...)
				for j, other := range parts {
					if j == i || j < i && other.part.Cloth != nil {
						continue // a pair of sails is asked about once
					}
					if places := one.pierced(other); len(places) > 0 {
						found = append(found, one.torn(other, places))
					}
				}
			}
			return found, nil
		})
}

// ballooned is the finding for a spinnaker that is not as full as one that
// flies.
func (one *solid) ballooned() []sassess.Finding {
	cloth := one.part.Cloth
	limit, flown := flyings[cloth.Flown]
	if !flown || cloth.Full >= limit.least && cloth.Full <= limit.most {
		return nil
	}
	name, wrong, bound := plain(one.ref.Path), "flat: it would fall in on "+
		"itself", limit.least
	if cloth.Full > limit.most {
		wrong, bound = "full: it is a bag, and spills its wind", limit.most
	}
	return []sassess.Finding{{Code: CodeSailFull,
		Severity: sassess.SeverityWarning, PartPath: one.ref.Path,
		Region: regionOf(one.box),
		Measurement: sassess.Measurement{Quantity: "depth over width",
			Unit: "share", Measured: cloth.Full, Limit: bound,
			Minimum: cloth.Full < limit.least},
		Message: fmt.Sprintf("%s is %.2f as deep as it is wide, which is too "+
			"%s", name, cloth.Full, wrong),
		Hint: fmt.Sprintf("a %s spinnaker flies at %g to %g. Under flown, "+
			"write:\nfull: %.2f", cloth.Flown, limit.least, limit.most,
			limit.good)}}
}

// pierced is where another solid goes through the cloth, away from its edge.
func (one *solid) pierced(other *solid) []maths.Vec {
	if apart(one.box, other.box) > 0 {
		return nil
	}
	var places []maths.Vec
	keep := func(at maths.Vec) {
		if one.part.Cloth.away(at) {
			places = append(places, at)
		}
	}
	for _, face := range other.part.Faces {
		if apart(boxed([][3]maths.Vec{face}), one.box) > 0 {
			continue
		}
		for i, from := range face {
			way := face[(i+1)%len(face)].Sub(from)
			if far := one.skin.first(from, way); far < 1 {
				keep(from.Add(way.Scale(far)))
			}
		}
	}
	for _, field := range other.part.Fields {
		room := field.box()
		for _, face := range one.part.Faces {
			if apart(boxed([][3]maths.Vec{face}), room) > 0 {
				continue
			}
			if at, met := field.cut(face); met {
				keep(at)
			}
		}
	}
	return places
}

// away is whether a place is further from the edge than what holds it may be.
func (cloth ClothPart) away(at maths.Vec) bool {
	for i := 1; i < len(cloth.Edge); i++ {
		from, way := cloth.Edge[i-1], cloth.Edge[i].Sub(cloth.Edge[i-1])
		on := 0.0
		if long := way.Dot(way); long > 0 {
			on = min(max(at.Sub(from).Dot(way)/long, 0), 1)
		}
		if at.Sub(from.Add(way.Scale(on))).Len() < sailHeld {
			return false
		}
	}
	return true
}

// cut is a place on a face that is inside the solid. The face is cut in four
// and in four again wherever the solid may still reach it, so that a rod
// thinner than the face is found.
func (field Field) cut(face [3]maths.Vec) (maths.Vec, bool) {
	middle := face[0].Add(face[1]).Add(face[2]).Scale(1. / 3)
	reach := 0.0
	for _, corner := range face {
		reach = max(reach, corner.Sub(middle).Len())
	}
	off := field.distance(middle)
	if off < -touching {
		return middle, true
	}
	if off > reach || reach < clothFine {
		return maths.Vec{}, false
	}
	var sides [3]maths.Vec
	for i, corner := range face {
		sides[i] = corner.Add(face[(i+1)%len(face)]).Scale(.5)
	}
	for _, part := range [][3]maths.Vec{sides,
		{face[0], sides[0], sides[2]}, {face[1], sides[1], sides[0]},
		{face[2], sides[2], sides[1]}} {
		if at, met := field.cut(part); met {
			return at, true
		}
	}
	return maths.Vec{}, false
}

// torn says that something goes through a sail, from where to where, and
// which way to move the sail.
func (one *solid) torn(other *solid, places []maths.Vec) sassess.Finding {
	name, by := plain(one.ref.Path), plain(other.ref.Path)
	box := maths.NewBox(places[0], places[0])
	for _, at := range places {
		box = joined(box, maths.NewBox(at, at))
	}
	low, high := places[0], places[0]
	for _, at := range places {
		if at.Y < low.Y {
			low = at
		}
		if at.Y > high.Y {
			high = at
		}
	}
	hint := "A jib once stood through its own shrouds, with its clew 40 cm " +
		"too near the mast, and every other check passed it. Carry the clew " +
		"further to leeward or further forward until the whole after edge is " +
		"clear, or ease a boom less and give its sail less twist and draft"
	if one.part.Cloth.Flown != "" {
		hint = "A spinnaker flies clear of everything but its pole end and " +
			"its sheet. Carry its tack and its clew further forward, or its " +
			"clew further to leeward; its middle blows ahead by full times its " +
			"width, so more area or a fuller sail also carries it clear of a " +
			"stay behind it"
	}
	return sassess.Finding{Code: CodeSailThrough,
		Severity: sassess.SeverityWarning, PartPath: one.ref.Path,
		Region: regionOf(box),
		Measurement: sassess.Measurement{Quantity: "goes through over",
			Unit: "m", Measured: math.Max(high.Sub(low).Len(), clothFine),
			Limit: 0},
		Message: fmt.Sprintf("%s goes through %s, from [%.2f, %.2f, %.2f] up "+
			"to [%.2f, %.2f, %.2f]", by, name, low.X, low.Y, low.Z, high.X,
			high.Y, high.Z),
		Hint: hint}
}
