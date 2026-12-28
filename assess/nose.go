package assess

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeNoseFlat is a painted nose that ends in a flat plate, square across,
// where bodywork would roll over into its mouth.
const CodeNoseFlat = "nose-flat"

const (
	// noseLean is how far from straight ahead skin may face and still read
	// as flat, in degrees.
	noseLean = 15.0
	// noseDeep is how far back from the foremost point the nose goes, in
	// metres.
	noseDeep = .08
	// noseShare is the most of a nose, of the square across that the body
	// fills, that may be flat paint. The first Daytona's was .074 and looked
	// like a board; mended, it was .034.
	noseShare = .06
	// noseBack is how far back a rounded nose takes to turn, in metres.
	noseBack = .25
	// noseBend shapes the rounding given in a hint: how far out the skin
	// has come is the share of the way back to this power.
	noseBend = .6
)

// noseAt are the places, as shares of the way back, where a hint puts the
// points of a rounded nose.
var noseAt = []float64{.08, .2, .45}

// NoseCriterion asks of a painted body made of rails that is the nose of
// its vehicle, with nothing ahead of it, how much of that nose is flat and
// square to the road.
func NoseCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.nose",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			first := subject.Bounds().Min.Z
			var found []sassess.Finding
			for _, ref := range subject.Parts() {
				part, known := ref.Value.(LookPart)
				if !known || !part.Glossy || part.Mark ||
					len(part.Lines) < 2 || len(part.Faces) == 0 {
					continue
				}
				if one := flatNosed(ref, part, first); one != nil {
					found = append(found, *one)
				}
			}
			return found, nil
		})
}

// flatNosed is what is wrong with one body's nose, or nil. A body that
// starts behind the first part of its vehicle has a radiator or a lamp ahead
// of it, and is no nose.
func flatNosed(ref sassess.PartRef, part LookPart,
	first float64) *sassess.Finding {
	box := boxed(part.Faces)
	size := box.Max.Sub(box.Min)
	if box.Min.Z > first+noseDeep/2 {
		return nil
	}
	flat := flatAhead(part.Faces, box.Min.Z+noseDeep)
	share := flat / (size.X * size.Y)
	if share <= noseShare || bluntNosed(part.Lines) {
		return nil
	}
	return &sassess.Finding{Code: CodeNoseFlat,
		Severity: sassess.SeverityWarning, PartPath: ref.Path,
		Region: regionOf(maths.NewBox(box.Min, maths.V(box.Max.X, box.Max.Y,
			box.Min.Z+noseDeep))),
		Measurement: sassess.Measurement{Quantity: "flat-share",
			Unit: "share", Measured: share, Limit: noseShare},
		Message: fmt.Sprintf("the nose of %s is a flat plate at along %.2f: "+
			"%.0f square cm of paint face straight ahead, %.0f%% of the "+
			"front of it", plain(ref.Path), box.Min.Z, 1e4*flat, 100*share),
		Hint: rounder(part.Lines),
	}
}

const (
	// bluntBehind is how far back a blunt nose is measured against, in metres.
	bluntBehind = .3
	// bluntShare is the least of the body's width there that a blunt nose has
	// at its very end. The first Daytona's plate had .52, and a saloon's
	// upright nose about .85.
	bluntShare = .8
	// bluntRound is the least its sides are turned in at the end, in metres,
	// and bluntTurn how far back they are out again. A board has none.
	bluntRound, bluntTurn = .04, .08
)

// bluntNosed is whether a nose is meant to be flat: a saloon's is upright and
// as wide as the car, and its edge is turned over. A plate in the middle of a
// round nose is no such thing, and neither is a board with a sharp edge.
func bluntNosed(lines []SkinLine) bool {
	nose := lines[0].Points[0].Z
	wide := func(back float64) float64 {
		most := 0.0
		for _, line := range lines {
			most = max(most, math.Abs(lineAt(line, nose+back).X))
		}
		return most
	}
	return wide(0) >= bluntShare*wide(bluntBehind) &&
		wide(bluntTurn)-wide(0) >= bluntRound
}

// flatAhead is the area of skin before a place along that faces the road
// ahead, as it is seen from there.
func flatAhead(faces [][3]maths.Vec, before float64) float64 {
	least := math.Cos(noseLean * math.Pi / 180)
	sum := 0.0
	for _, face := range faces {
		if min(face[0].Z, face[1].Z, face[2].Z) > before {
			continue
		}
		across := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
		if long := across.Len(); long > 0 && -across.Z >= least*long {
			sum -= across.Z / 2
		}
	}
	return sum
}

// rounder is the hint: the points that round the nose's widest line, worked
// out from where it ends and where it is a hand's breadth further back.
func rounder(lines []SkinLine) string {
	widest := slices.MaxFunc(lines, func(a, b SkinLine) int {
		return cmp.Compare(math.Abs(a.Points[0].X), math.Abs(b.Points[0].X))
	})
	end := widest.Points[0]
	back := lineAt(widest, end.Z+noseBack)
	var points []string
	for _, share := range noseAt {
		by := math.Pow(share, noseBend)
		points = append(points, fmt.Sprintf("[%.3f, %.3f, %.3f]",
			end.Z+share*(back.Z-end.Z),
			math.Abs(end.X)+by*(math.Abs(back.X)-math.Abs(end.X)),
			end.Y+by*(back.Y-end.Y)))
	}
	return fmt.Sprintf("Let the skin turn back at once from the edge of the "+
		"mouth. First, end every rail 3 or 4 cm outside the mouth's outline "+
		"and no further. Then round rail %s: between its end [%.3f, %.3f, "+
		"%.3f] and [%.3f, %.3f, %.3f] give it these points and no others: %s. "+
		"Give every other rail points at the same three places along, each "+
		"as far over from its own end. A bumper that is meant to be flat may "+
		"stay.", widest.Name, end.Z, math.Abs(end.X), end.Y,
		back.Z, math.Abs(back.X), back.Y, strings.Join(points, ", "))
}
