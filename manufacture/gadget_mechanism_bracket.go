package manufacture

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// An accessory placed beside its engine by its own numbers hangs in the
// air. A bracket names it and what carries it, and an arm is drawn from
// its middle to the nearest of the carrier.

// mechanismBracket holds one part on another.
type mechanismBracket struct {
	Hold string `yaml:"hold"`
	On   string `yaml:"on"`
}

// The arm of a bracket, picked by eye against engine accessories.
const (
	armShare = .12  // its radius as a share of the held part's least side
	armLeast = .003 // metres, the thinnest arm
	armMost  = .02  // metres, the stoutest
	armBite  = .004 // metres it goes into the carrier
)

// bracketArm is the solid that joins the middle of one box to the nearest point
// of another.
func bracketArm(held, carrier maths.Box) (mechanismSolid, bool) {
	from := boxHeart(held)
	to := maths.V(min(max(from.X, carrier.Min.X), carrier.Max.X),
		min(max(from.Y, carrier.Min.Y), carrier.Max.Y),
		min(max(from.Z, carrier.Min.Z), carrier.Max.Z))
	if to.Sub(from).Len() < armBite {
		to = boxHeart(carrier)
	}
	way := to.Sub(from)
	if way.Len() < armBite {
		return mechanismSolid{}, false
	}
	end := to.Add(way.Unit().Scale(armBite))
	size := held.Max.Sub(held.Min)
	radius := min(max(armShare*min(size.X, size.Y, size.Z), armLeast),
		armMost)
	return mechanismSolid{Kind: "tube", Finish: "casting", Radius: radius,
		Path: [][3]float64{{from.X, from.Y, from.Z},
			{end.X, end.Y, end.Z}}}, true
}

// boxHeart is the centre of a box.
func boxHeart(box maths.Box) maths.Vec {
	return box.Min.Add(box.Max).Scale(.5)
}

// holdParts adds each bracket's arm to the parts built.
func holdParts(brackets []mechanismBracket,
	parts []mechanismPart) ([]mechanismPart, error) {
	for _, bracket := range brackets {
		held, err := partAt(parts, bracket.Hold)
		if err != nil {
			return nil, err
		}
		carrier, err := partAt(parts, bracket.On)
		if err != nil {
			return nil, err
		}
		solid, apart := bracketArm(held.swept(), carrier.swept())
		if !apart {
			return nil, fmt.Errorf("bracket %q: already on %q",
				bracket.Hold, bracket.On)
		}
		still := []mechanismFrame{{trans: maths.NewSubspace(maths.Vec{},
			mechanismRotation([3]float64{}), 1)}}
		parts = append(parts, mechanismPart{path: bracket.Hold + "/bracket",
			solid: solid, motion: mechanismMotion(still), frames: still})
	}
	return parts, nil
}
