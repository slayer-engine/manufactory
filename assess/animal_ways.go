package assess

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The findings about how a small animal gets about.
const (
	// CodeWayThrough is a gap an animal's head goes through, with a drop
	// behind it: a rail with wide balusters, or an edge with no rail.
	CodeWayThrough = "way-through"
	// CodePawHole is a hole in a floor that a paw goes into.
	CodePawHole = "paw-hole"
	// CodeStepTooHigh is a flight whose steps an animal cannot take.
	CodeStepTooHigh = "step-too-high"
	// CodeOpenBehind is a flight that is open behind its treads, by more than
	// an animal's head.
	CodeOpenBehind = "open-behind"
)

// Animal is what a way is measured by, in metres, standing.
type Animal struct {
	Name string
	// Withers is how high its back is over the shoulder, Breast how high its
	// chest hangs, and Ears how high it is altogether.
	Withers, Breast, Ears float64
	// Skull, Hips and Paw are how wide it is across each.
	Skull, Hips, Paw float64
}

// SmallDog is a miniature pinscher, the smaller of two measured from their own
// skins, 2026-12-24.
func SmallDog() Animal {
	return Animal{Name: "a small dog", Withers: .267, Breast: .141,
		Ears: .369, Skull: .060, Hips: .097, Paw: .029}
}

// The shares of an animal that are safe. Both are picked, and both hold for
// the small dog: a gap of .045 and a step of .11, which it has been over.
const (
	waysTight = .75 // of the skull
	waysStep  = .78 // of the breast
)

// WaysFloor is a floor to be looked at: its height, and the piece of it, of
// which the box's x and z are used.
type WaysFloor struct {
	Name  string
	Level float64
	Area  maths.Box
}

// AnimalWays are the places on a floor where an animal could come to harm:
// what it could fall through, and what it could put a foot in. The parts are
// those of every room that is near, each with a LookPart or a SolidPart.
func AnimalWays(parts []sassess.PartRef, floor WaysFloor,
	animal Animal) []sassess.Finding {
	net := NewWaysNet(floor, animal)
	for _, part := range parts {
		net.Lay(part)
	}
	return net.Said()
}

// WaysNet is AnimalWays a part at a time: a part is laid on it and let go of, so
// that rooms too big to be held at once can be looked over.
type WaysNet struct {
	floor  WaysFloor
	animal Animal
	ground *ground
	// laid is where each part was and what it is called, and no more of it.
	laid []sassess.PartRef
}

// NewWaysNet is a net over a floor with nothing on it.
func NewWaysNet(floor WaysFloor, animal Animal) *WaysNet {
	return &WaysNet{floor: floor, animal: animal,
		ground: newGround(floor, animal)}
}

// Lay lays a part on the net, if it is near enough to matter.
func (net *WaysNet) Lay(part sassess.PartRef) {
	if net.floor.reaches(part.Bounds) {
		net.ground.lay(part.Value)
	}
	part.Value = nil
	net.laid = append(net.laid, part)
}

// Said is what the net says once everything is on it.
func (net *WaysNet) Said() []sassess.Finding {
	ways := net.ground.look()
	var found []sassess.Finding
	for _, one := range ways.through {
		found = append(found, one.told(net.laid, net.floor, net.animal))
	}
	if len(ways.holes) > 0 {
		found = append(found,
			holesTold(ways.holes, net.laid, net.floor, net.animal))
	}
	return found
}

// The heights that matter over and under a floor, in metres.
const (
	waysDeep = 6.0 // no deeper than this is looked: a drop is a drop
	waysNear = .30 // a part this near a place is named with it
	waysWide = 1.5 // a part longer than this says nothing of where it is
)

// reaches is whether a box is over or under the floor, near enough to matter.
func (floor WaysFloor) reaches(box maths.Box) bool {
	area := floor.Area
	area.Min.Y, area.Max.Y = floor.Level-waysDeep, floor.Level+1
	return sassess.BoxOverlaps(area, box)
}

// wayThrough is one place where an animal gets to a drop: where, how wide the
// tightest place on its way is, how far along the edge it can do it, and how
// far down it is, or nought for nothing under it at all.
type wayThrough struct {
	at              maths.Vec
	gap, long, drop float64
	open            bool // nothing is in the way
}

// told is a way through as a finding.
func (one wayThrough) told(parts []sassess.PartRef, floor WaysFloor,
	animal Animal) sassess.Finding {
	limit := waysTight * animal.Skull
	down := fmt.Sprintf("a drop of %.2f m", one.drop)
	if one.drop == 0 {
		down = "nothing under it that is drawn"
	}
	message := fmt.Sprintf("%s: %s could go through at %s, near %s: the gap "+
		"is about %.3f m, along %.2f m, and behind it is %s", floor.Name,
		animal.Name, said(one.at), beside(parts, one.at), one.gap, one.long,
		down)
	hint := fmt.Sprintf("Close it to %.3f m, from the floor to %.2f m.", limit,
		waysFence*animal.Ears)
	if one.open {
		message = fmt.Sprintf("%s: nothing keeps %s from the edge at %s, near "+
			"%s, along %.2f m, and behind it is %s", floor.Name, animal.Name,
			said(one.at), beside(parts, one.at), one.long, down)
		hint = fmt.Sprintf("Put bars or a panel there to %.2f m high, with no "+
			"gap over %.3f m.", waysFence*animal.Ears, limit)
	}
	return sassess.Finding{Code: CodeWayThrough,
		Severity: sassess.SeverityWarning, PartPath: floor.Name,
		Region: sassess.PointRegion(one.at, one.long/2),
		Measurement: sassess.Measurement{Quantity: "gap", Unit: "m",
			Measured: one.gap, Limit: limit},
		Message: message, Hint: hint}
}

// waysFence is how high close bars go, as a share of the height of its ears.
const waysFence = 1.25

// pawHole is a hole that takes a paw: where, and how wide the narrow way.
type pawHole struct {
	at   maths.Vec
	wide float64
}

// holesTold is a floor's holes as one finding, with the widest.
func holesTold(holes []pawHole, parts []sassess.PartRef, floor WaysFloor,
	animal Animal) sassess.Finding {
	worst := slices.MaxFunc(holes, func(a, b pawHole) int {
		return cmp.Compare(a.wide, b.wide)
	})
	limit := waysPaw * animal.Paw
	return sassess.Finding{Code: CodePawHole,
		Severity: sassess.SeverityWarning, PartPath: floor.Name,
		Region: sassess.PointRegion(worst.at, worst.wide),
		Measurement: sassess.Measurement{Quantity: "hole", Unit: "m",
			Measured: worst.wide, Limit: limit},
		Message: fmt.Sprintf("%s: %d holes would take the paw of %s; the "+
			"widest is about %.3f m across, at %s, near %s", floor.Name,
			len(holes), animal.Name, worst.wide, said(worst.at),
			beside(parts, worst.at)),
		Hint: fmt.Sprintf("Make the narrow way across a hole %.3f m or less.",
			limit)}
}

// waysPaw is the widest hole that is safe, as a share of a paw.
const waysPaw = .9

// said is a place in words.
func said(at maths.Vec) string {
	return fmt.Sprintf("[%.2f, %.2f, %.2f]", at.X, at.Y, at.Z)
}

// beside is the name of the smallest part near a place, or a few words.
func beside(parts []sassess.PartRef, at maths.Vec) string {
	best, name := math.Inf(1), "nothing that has a name"
	for _, part := range parts {
		box := part.Bounds
		size := box.Max.Sub(box.Min)
		if max(size.X, size.Z) > waysWide {
			continue
		}
		box.Min.Y = min(box.Min.Y, at.Y)
		far := apart(box, maths.NewBox(at, at))
		if far <= waysNear && far+size.Len()/waysWide < best {
			best = far + size.Len()/waysWide
			name, _, _ = strings.Cut(part.Path, "#")
		}
	}
	return name
}
