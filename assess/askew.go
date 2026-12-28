package assess

import (
	"context"
	"fmt"
	"math"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodePartAskew is a round flat part that leans across another on the same
// hub, as a wheel's wires across its rim. Seen first on a spare wheel laid
// back on a tail: its parts had been turned in two different ways.
const CodePartAskew = "part-askew"

// What two round flat parts on one hub are, and how far they may lean.
const (
	// askewFlat is how thick a round flat part may be: the spread of its
	// skin through it, as a share of the spread across it.
	askewFlat = .2
	// askewRound is how nearly alike its two spreads across must be.
	askewRound = .75
	// askewHub is how near two middles are for one hub, as a share of the
	// larger part's radius.
	askewHub = .2
	// askewAlike is how large the smaller part is at the least, as a share
	// of the larger: a cap on a wheel is not one of its rings.
	askewAlike = .5
	// askewMost is the lean, in degrees, past which it is a fault, and
	// askewCross the lean from which it is meant, as rings of a gimbal.
	askewMost, askewCross = 5.0, 80.0
)

// disc is a round flat part: its middle, its radius and which way its axle
// points.
type disc struct {
	of     *solid
	middle maths.Vec
	axle   maths.Vec
	radius float64
}

// AskewCriterion asks of every round flat part whether it lies square with
// the largest one on its hub.
func AskewCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.askew",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			return askew(solidsOf(subject)), nil
		})
}

// askew is each round flat part that leans across the largest one on the
// same hub.
func askew(parts []*solid) []sassess.Finding {
	var discs []disc
	for _, one := range parts {
		if made, round := discOf(one); round {
			discs = append(discs, made)
		}
	}
	var found copies
	for _, one := range discs {
		hub := one
		for _, other := range discs {
			if other.radius > hub.radius && other.holdsHub(one) {
				hub = other
			}
		}
		lean := math.Acos(min(1, math.Abs(one.axle.Dot(hub.axle)))) *
			180 / math.Pi
		if lean > askewMost && lean < askewCross {
			found.add(one.of, hub.of, leaning(one, hub, lean))
		}
	}
	return found.told()
}

// holdsHub is whether a smaller disc is on this one's hub and near its size.
func (one disc) holdsHub(other disc) bool {
	return other.radius >= askewAlike*one.radius &&
		one.middle.Sub(other.middle).Len() <= askewHub*one.radius
}

// discOf reads a part as a round flat thing, if it is one, by how its skin
// is spread about its middle.
func discOf(one *solid) (disc, bool) {
	var middle maths.Vec
	whole := 0.0
	for _, face := range one.part.Faces {
		area := face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Len()
		whole += area
		for _, p := range face {
			middle = middle.Add(p.Scale(area / float64(len(face))))
		}
	}
	if whole == 0 {
		return disc{}, false
	}
	middle = middle.Scale(1 / whole)
	var spread [3][3]float64
	for _, face := range one.part.Faces {
		area := face[1].Sub(face[0]).Cross(face[2].Sub(face[0])).Len()
		for _, p := range face {
			d := p.Sub(middle)
			row := [3]float64{d.X, d.Y, d.Z}
			for i := range row {
				for j := range row {
					spread[i][j] += area / whole / float64(len(face)) *
						row[i] * row[j]
				}
			}
		}
	}
	size, way := principal(spread)
	round := size[1] >= askewRound*size[2] && size[0] <= askewFlat*size[1]
	return disc{of: one, middle: middle, axle: way,
		radius: math.Sqrt(size[1] + size[2])}, round
}

// principal is the three spreads of a skin, least first, and the direction
// of the least, found by turning the matrix until it is all diagonal.
func principal(spread [3][3]float64) ([3]float64, maths.Vec) {
	const sweeps = 12 // four turns of each pair settle any three by three
	turned := [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for sweep := range sweeps {
		i, j := sweep%3, (sweep+1)%3
		sine, cosine := math.Sincos(math.Atan2(2*spread[i][j],
			spread[i][i]-spread[j][j]) / 2)
		for k := range spread {
			a, b := spread[k][i], spread[k][j]
			spread[k][i], spread[k][j] = cosine*a+sine*b, cosine*b-sine*a
			a, b = turned[k][i], turned[k][j]
			turned[k][i], turned[k][j] = cosine*a+sine*b, cosine*b-sine*a
		}
		for k := range spread {
			a, b := spread[i][k], spread[j][k]
			spread[i][k], spread[j][k] = cosine*a+sine*b, cosine*b-sine*a
		}
	}
	least, most := 0, 0
	for i := range spread {
		if spread[i][i] < spread[least][least] {
			least = i
		}
		if spread[i][i] >= spread[most][most] {
			most = i
		}
	}
	const all = 0 + 1 + 2 // the three places, so what is left is the middle one
	mid := all - least - most
	return [3]float64{spread[least][least], spread[mid][mid],
			spread[most][most]},
		maths.V(turned[0][least], turned[1][least], turned[2][least])
}

// leaning is the finding for one disc across another, with the turn that
// would put it right, whichever way it was drawn.
func leaning(one, hub disc, lean float64) sassess.Finding {
	axle := hub.axle
	if axle.Y < 0 || axle.Y == 0 && axle.X+axle.Z < 0 {
		axle = axle.Neg() // the end that points up, or out, or aft
	}
	const degrees = 180 / math.Pi
	at := one.middle
	return sassess.Finding{Code: CodePartAskew,
		Severity: sassess.SeverityWarning, PartPath: one.of.ref.Path,
		Region: regionOf(one.of.box),
		Measurement: sassess.Measurement{Quantity: "lean", Unit: "degrees",
			Measured: lean, Limit: askewMost},
		Message: fmt.Sprintf("%s leans %.0f degrees across %s, and both are "+
			"round the same hub at [%.2f, %.2f, %.2f]", one.of.ref.Path, lean,
			hub.of.ref.Path, at.X, at.Y, at.Z),
		Hint: fmt.Sprintf("Turn it so that its axle points [%.2f, %.2f, "+
			"%.2f], as the other's does. turn-deg turns about x first, then "+
			"y, then z. If the part is drawn round its own x, write turn-deg: "+
			"[0, %.0f, %.0f]; if round its own z, turn-deg: [%.0f, %.0f, 0].",
			told(axle.X, 100), told(axle.Y, 100), told(axle.Z, 100),
			told(-math.Asin(axle.Z)*degrees, 1),
			told(math.Atan2(axle.Y, axle.X)*degrees, 1),
			told(-math.Asin(axle.Y)*degrees, 1),
			told(math.Atan2(axle.X, axle.Z)*degrees, 1))}
}

// told is a number rounded to so many parts of one, and never minus nought.
func told(value, parts float64) float64 {
	return math.Round(value*parts)/parts + 0
}
