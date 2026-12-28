package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// solidTruss is a recipe's open truss: truss.go's, about local z and as long
// as its length. Its radius is from its middle to each longeron, and its
// wire is a longeron's own radius.
const solidTruss = "truss"

// What a recipe's truss may be, and what it need not say.
const (
	trussLeastSides = 3
	trussMostSides  = 8
	trussMostBays   = 60
	trussBatten     = .7 // of a longeron's radius
	trussBrace      = .5 // of a longeron's, for a stiff diagonal
	trussCable      = .3 // of a longeron's, for a tensioned one
	trussThickest   = .25
	trussAround     = 28 // sides of a member
	trussWants      = "a truss takes length, radius (middle to longeron), " +
		"wire (a longeron's radius, under a quarter of radius), " +
		"sides (3 for a mast, 4 for a box) and bays"
	trussSidesAsked = "sides, bays and crossed require a truss"
)

// trussRefusal is why a truss cannot be made; or, of any other solid, why
// it cannot have a truss's fields.
func (solid mechanismSolid) trussRefusal() error {
	if solid.Kind != solidTruss {
		if solid.Sides != 0 || solid.Bays != 0 || solid.Crossed {
			return errors.New(trussSidesAsked)
		}
		return nil
	}
	sized := func(v float64) bool { return v >= sizeLeast && v <= sizeMost }
	if sized(solid.Length) && sized(solid.Radius) && sized(solid.Wire) &&
		solid.Wire < trussThickest*solid.Radius &&
		solid.Sides >= trussLeastSides && solid.Sides <= trussMostSides &&
		solid.Bays >= 1 && solid.Bays <= trussMostBays &&
		solid.Size == [3]float64{} && solid.Bore == 0 && solid.Taper == 0 &&
		solid.SweepDeg == 0 && solid.Turns == 0 {
		return nil
	}
	return fmt.Errorf("invalid %q dimensions: %s", solid.Kind, trussWants)
}

// truss is the skin of a recipe's truss: every member and joint in one. The
// end joints reach a little past its length, to be let into what holds it.
func (solid mechanismSolid) truss() surface {
	corners := make([]maths.Vec, solid.Sides)
	for i := range corners {
		// a flat side down for a box, one longeron uppermost for a mast
		turn := fullTurn * float64(i) / float64(solid.Sides)
		if solid.Sides%2 == 0 {
			turn += math.Pi / float64(solid.Sides)
		}
		corners[i] = maths.V(solid.Radius*math.Sin(turn),
			solid.Radius*math.Cos(turn), 0)
	}
	brace := trussBrace
	if solid.Crossed {
		brace = trussCable
	}
	end := maths.V(0, 0, solid.Length/2)
	assembly := &instrumentAssembly{fine: cut{around: trussAround}}
	assembly.openTruss(openTruss{from: end.Scale(-1), to: end,
		corners: corners, bays: solid.Bays, longeron: solid.Wire,
		batten:   trussBatten * solid.Wire,
		diagonal: brace * solid.Wire, crossed: solid.Crossed})
	var skin surface
	for _, member := range assembly.object.parts {
		skin = append(skin, outwardMechanismSkin(member.skin())...)
	}
	return skin
}
