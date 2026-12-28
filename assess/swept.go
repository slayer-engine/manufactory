package assess

import (
	"context"
	"fmt"
	"math"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeSweptThrough is a part that a clip carries through another, as a wing
// through its own case.
const CodeSweptThrough = "swept-through"

// SweptPart is the Value of a part for the sweep check: the solid where it
// stands at the start, and where the clip carries it.
type SweptPart struct {
	SolidPart
	// Spaces are how far it has been carried at each moment from where it
	// stands. A part that stays has none.
	Spaces []maths.Subspace
	// Joints are what carries it, the nearest to the body first. Parts whose
	// last joint is one go together, and are not asked about one another.
	Joints []SweptJoint
	// Hinge is the line it turns about, or nil for a joint that slides.
	Hinge *HingeLine
}

// SweptJoint is a joint, and where it is at each moment.
type SweptJoint struct {
	Name, Unit string
	Values     []float64
}

// last is the name of the joint nearest the part.
func (part SweptPart) last() string {
	if len(part.Joints) == 0 {
		return ""
	}
	return part.Joints[len(part.Joints)-1].Name
}

// at says where the joints are at a moment.
func (part SweptPart) at(moment int) string {
	said := make([]string, len(part.Joints))
	for i, joint := range part.Joints {
		said[i] = fmt.Sprintf("%s at %.3g %s", joint.Name,
			joint.Values[moment], joint.Unit)
	}
	return strings.Join(said, " and ")
}

// HingeLine is the line a joint turns about, where it is at the start.
type HingeLine struct{ At, Along maths.Vec }

// distance is how far a point is from the line.
func (hinge *HingeLine) distance(point maths.Vec) float64 {
	out := point.Sub(hinge.At)
	return out.Sub(hinge.Along.Scale(out.Dot(hinge.Along))).Len()
}

// The limits of the sweep check, picked on the guide's example, 2026-12-23.
const (
	// hingeShare is how near its hinge a part may go through another, as a
	// share of how far it reaches, and socketShare the same for what the
	// hinge is set in: a wing's root is sunk in the body.
	hingeShare  = .10
	socketShare = .35
	// leastStruck is how many of the ninety six places on a part go through
	// another before it is said: one may only graze it.
	leastStruck = 2
	// touching is how far into a solid a place goes before it is in it, in
	// metres, so that what rests on it does not count.
	touching = .0005
	// struckSteps is how many steps a place's path is looked along.
	struckSteps = 64
)

// SweptCriterion asks of a clip whether it carries any part through another.
// The moments are when the parts' spaces are, in seconds.
func SweptCriterion(moments []float64) (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.swept",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			return sweptThrough(moments, sweptOf(subject)), nil
		})
}

// swept is one part made ready: its solid, how far it reaches from its
// hinge, and the box round it at every moment.
type swept struct {
	*solid
	SweptPart
	reach float64
	all   maths.Box
}

// sweptOf readies the parts of a subject that say how they are swept.
func sweptOf(subject sassess.Subject) []*swept {
	var made []*swept
	for _, ref := range subject.Parts() {
		part, ok := ref.Value.(SweptPart)
		if !ok || len(part.Faces) == 0 && len(part.Fields) == 0 {
			continue
		}
		one := &swept{solid: readied(ref, part.SolidPart), SweptPart: part}
		one.all = one.box
		if part.Hinge != nil {
			for _, p := range one.samples {
				one.reach = max(one.reach, part.Hinge.distance(p))
			}
		}
		for i := range part.Spaces {
			for _, p := range one.samples {
				at := one.carried(i, p)
				one.all = joined(one.all, maths.NewBox(at, at))
			}
		}
		made = append(made, one)
	}
	return made
}

// carried is where a place on the part is at a moment.
func (one *swept) carried(moment int, p maths.Vec) maths.Vec {
	if len(one.Spaces) == 0 {
		return p
	}
	return one.Spaces[moment].Out(p)
}

// seen is a place at a moment as the part, going along, sees it.
func (one *swept) seen(moment int, p maths.Vec) maths.Vec {
	if len(one.Spaces) == 0 {
		return p
	}
	return one.Spaces[moment].In(p)
}

// hub is how near the part's hinge it may go through another: further for
// the one that the hinge is set in.
func (one *swept) hub(other *swept) float64 {
	if one.Hinge == nil {
		return 0
	}
	near, at := hingeShare*one.reach, one.Hinge.At
	set := other.walled(at) || other.skin.point(at, near) < near
	for _, field := range other.solid.part.Fields {
		set = set || field.distance(at) < near
	}
	if set {
		return socketShare * one.reach
	}
	return near
}

// atHub is whether a place, as the part sees it, is so near its hinge.
func (one *swept) atHub(p maths.Vec, hub float64) bool {
	return one.Hinge != nil && one.Hinge.distance(p) < hub
}

// strike is a part going through another: how many of its places do, the
// first moment one has, and where that is.
type strike struct {
	places, moment int
	at             maths.Vec
}

// strikes follows the part's places from moment to moment, and counts those
// whose way goes through the other's skin.
func (one *swept) strikes(other *swept, moments int) strike {
	found := strike{moment: moments}
	own, its := one.hub(other), other.hub(one)
	for _, p := range one.samples {
		if one.atHub(p, own) {
			continue
		}
		last := other.seen(0, one.carried(0, p))
		for i := 1; i < moments; i++ {
			now := other.seen(i, one.carried(i, p))
			if !other.atHub(now, its) && other.struck(last, now) {
				found.places++
				if i < found.moment {
					found.moment, found.at = i, one.carried(i, p)
				}
				break
			}
			last = now
		}
	}
	return found
}

// struck is whether a short straight way goes through the solid's skin.
func (one *solid) struck(from, to maths.Vec) bool {
	way := maths.NewBox(from, from)
	if apart(joined(way, maths.NewBox(to, to)), one.box) > 0 {
		return false
	}
	if one.skin.struck(from, to.Sub(from)) {
		return true
	}
	for _, field := range one.part.Fields {
		if field.struck(from, to) {
			return true
		}
	}
	return false
}

// struck is whether a way from a point meets the skin before its end.
func (node *tree) struck(from, way maths.Vec) bool {
	if node == nil {
		return false
	}
	to := from.Add(way)
	if apart(node.box, joined(maths.NewBox(from, from),
		maths.NewBox(to, to))) > 0 {
		return false
	}
	for _, face := range node.open().faces {
		if far, _, met := meet(from, way, face); met && far <= 1 {
			return true
		}
	}
	for _, kid := range node.kids {
		if kid.struck(from, way) {
			return true
		}
	}
	return false
}

// struck is whether a way goes into the solid, or out of it, going along it
// by how far the solid is.
func (field Field) struck(from, to maths.Vec) bool {
	way := to.Sub(from)
	long := way.Len()
	if long == 0 {
		return false
	}
	if field.distance(from) < -touching {
		return field.distance(to) > touching
	}
	far := 0.0
	for range struckSteps {
		off := field.distance(from.Add(way.Scale(far / long)))
		if off < -touching {
			return true
		}
		if far += max(off, touching); far > long {
			return false
		}
	}
	return false
}

// sweptThrough is each two parts that a clip carries through one another.
func sweptThrough(moments []float64, parts []*swept) []sassess.Finding {
	var found copies
	for i, one := range parts {
		for _, other := range parts[i+1:] {
			if one.last() == other.last() || apart(one.all, other.all) > 0 {
				continue
			}
			into, hit := one, other
			most := one.strikes(other, len(moments))
			if back := other.strikes(one, len(moments)); back.places >
				most.places {
				into, hit, most = other, one, back
			}
			if most.places >= leastStruck {
				found.add(into.solid, hit.solid,
					into.told(hit, most, moments))
			}
		}
	}
	return found.told()
}

// told says that a part goes through another, when, where, and how far the
// joints that do it may go.
func (one *swept) told(other *swept, hit strike,
	moments []float64) sassess.Finding {
	then, clear := one.at(hit.moment), one.at(hit.moment-1)
	if len(one.Spaces) == 0 {
		then, clear = other.at(hit.moment), other.at(hit.moment-1)
	}
	share := float64(hit.places) / float64(len(one.samples))
	return sassess.Finding{Code: CodeSweptThrough,
		Severity: sassess.SeverityWarning, PartPath: one.ref.Path,
		Region: regionOf(other.box),
		Measurement: sassess.Measurement{Quantity: "swept-through",
			Unit: "share", Measured: share, Limit: 0},
		Message: fmt.Sprintf("the clip carries %s through %s: first at "+
			"%.2f s, near [%.2f, %.2f, %.2f], with %s, and %.0f%% of it in "+
			"all", one.ref.Path, other.ref.Path, moments[hit.moment], hit.at.X,
			hit.at.Y, hit.at.Z, then, math.Ceil(100*share)),
		Hint: fmt.Sprintf("it was still clear with %s: keep the sweep, twist "+
			"and keys to that side of it; or get the other out of the way "+
			"first, with keys of its own, and let the beat begin after them; "+
			"or move the mount further off", clear)}
}
