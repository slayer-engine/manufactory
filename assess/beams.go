package assess

import (
	"fmt"
	"math"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// The findings about beams of light. They were first four spots in the water
// before a ship, none of them at one of her lamps, 2026-12-24.
const (
	// CodeBeamAdrift is a beam that begins where there is no lamp.
	CodeBeamAdrift = "beam-adrift"
	// CodeBeamBlocked is a beam that runs into something as it leaves its lamp:
	// a lamp that points another way, or a cowl longer than the beam is narrow.
	CodeBeamBlocked = "beam-blocked"
)

// Beam is a cone of light: where it begins, where it goes, and how many degrees
// it is across.
type Beam struct {
	Name    string
	At, Aim maths.Vec
	Arc     float64
}

// The limits of the check, picked 2026-12-24.
const (
	beamNear  = .15 // how far from a lamp's glass its beam may begin
	beamClear = 1.5 // how far a beam must go before it meets anything
	beamRays  = 8   // round its edge
)

// BeamsBegin asks of every beam whether it begins at a lamp, and gets away from
// it. Lenses are the parts that glow, and round is all else that is there.
func BeamsBegin(beams []Beam, lenses, round Placed) ([]sassess.Finding, error) {
	glass, err := lenses.solids()
	if err != nil {
		return nil, err
	}
	things, err := round.solids()
	if err != nil {
		return nil, err
	}
	var found []sassess.Finding
	for _, beam := range beams {
		near, whose := math.Inf(1), "none"
		for _, one := range glass {
			if far := one.skin.point(beam.At, math.Inf(1)); far < near {
				near, whose = far, one.ref.Path
			}
		}
		if near > beamNear {
			found = append(found, beam.adrift(near, whose))
			continue
		}
		if one, far := beam.meets(things); one != nil {
			found = append(found, beam.blocked(one.ref.Path, far))
		}
	}
	return found, nil
}

// meets is the first thing in the beam's way as it sets out, if any is, and how
// far off it is.
func (beam Beam) meets(things []*solid) (*solid, float64) {
	aim := beam.Aim.Unit()
	side := aim.Cross(maths.YAxis)
	if side.Len() < 1e-6 {
		side = aim.Cross(maths.XAxis)
	}
	side = side.Unit()
	other := aim.Cross(side)
	spread := math.Tan(beam.Arc / 2 * maths.Degree)
	ways := []maths.Vec{aim}
	for i := range beamRays {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / beamRays)
		ways = append(ways, aim.Add(side.Scale(spread*cos)).
			Add(other.Scale(spread*sin)).Unit())
	}
	var worst *solid
	least := beamClear
	for _, one := range things {
		if one.part.Glass {
			continue
		}
		for _, way := range ways {
			if far := one.skin.first(beam.At, way); far < least {
				worst, least = one, far
			}
		}
	}
	return worst, least
}

// region is where the beam sets out.
func (beam Beam) region() sassess.Region {
	return regionOf(boxOf(beam.At, beam.At.Add(beam.Aim.Unit())))
}

// adrift is the finding for a beam that is at no lamp.
func (beam Beam) adrift(near float64, whose string) sassess.Finding {
	return sassess.Finding{Code: CodeBeamAdrift,
		Severity: sassess.SeverityViolation, PartPath: beam.Name,
		Region: beam.region(),
		Measurement: sassess.Measurement{Quantity: "from-a-lens", Unit: "m",
			Measured: near, Limit: beamNear},
		Message: fmt.Sprintf("%s begins %.2f m from the nearest lamp, %s",
			beam.Name, near, whose),
		Hint: "a beam comes out of a lamp. Begin it at the lens and aim it the " +
			"way the lens faces, or build a lamp there, bolted to something."}
}

// blocked is the finding for a beam that runs into something at once.
func (beam Beam) blocked(what string, far float64) sassess.Finding {
	return sassess.Finding{Code: CodeBeamBlocked,
		Severity: sassess.SeverityViolation, PartPath: beam.Name,
		Region: beam.region(),
		Measurement: sassess.Measurement{Quantity: "clear-way", Unit: "m",
			Measured: far, Limit: beamClear, Minimum: true},
		Message: fmt.Sprintf("%s runs into %s %.2f m from its lamp", beam.Name,
			what, far),
		Hint: "aim the beam the way its lamp points, start it at the mouth of " +
			"the housing, or make it narrower than the housing lets out."}
}
