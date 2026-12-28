package assess

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/clothing"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// CoatFamily is the family name of the suite a coat on a body is assessed
// by.
const CoatFamily = "peacoat"

// ErrCoatSubject is things that are not a dressed body.
var ErrCoatSubject = errors.New("manufactory/assess: a coat needs a skin " +
	"mesh and its own cloth")

// The codes a coat's findings carry.
const (
	// CodeSkinThrough is skin showing outside the cloth that covers it.
	CodeSkinThrough = "coat-skin-through"
	// CodeCoatTight is cloth with no room over the skin.
	CodeCoatTight = "coat-tight"
	// CodeCoatLoose is a coat that stands far off its wearer.
	CodeCoatLoose = "coat-loose"
	// CodeButtonOff is a button that does not sit on any cloth.
	CodeButtonOff = "coat-button-off"
)

// The suite's limits, in metres. They are picked.
const (
	tightGap  = .002 // the inner face nearer than this is touching
	tightMost = .03  // the share of places that may touch
	looseGap  = .060 // the middle gap past which a coat is a tent
	buttonGap = .004 // a button farther than this from cloth floats
	gapReach  = .25  // how far out from the skin cloth is looked for
	sunkReach = .03  // how far in, for cloth the skin has come through
	sampled   = 7    // one skin corner in this many is asked
)

// The part of a body a coat is meant to cover, in metres: between these
// heights, and below handsHeight only near the middle line.
const (
	coverLow    = .75
	coverHigh   = 1.38
	handsHeight = .87
	handsAside  = .19
)

// Place is a place on the skin and the way out from it.
type Place struct{ At, Out maths.Vec }

// CoatPart is the Value of a coat's part: the skin it should cover, its
// cloth, its buttons, and what it was asked to be.
type CoatPart struct {
	Skin           []Place
	Cloth, Buttons []*mesh.Mesh
	Coat           clothing.Peacoat
}

// CoatSubject reads a dressed body's things into the subject the coat suite
// takes. coat is what was asked for.
func CoatSubject(worn []thing.Thing, coat clothing.Peacoat) (sassess.Subject, error) {
	part := CoatPart{Coat: coat}
	var bounds maths.Box
	for _, one := range worn {
		shape, ok := one.Shape.(*mesh.Mesh)
		if !ok {
			continue
		}
		switch one.Material.Name {
		case clothing.ClothName:
			part.Cloth = append(part.Cloth, shape)
			bounds = shape.Bounds()
		case clothing.BrassName:
			part.Buttons = append(part.Buttons, shape)
		case "adult human skin":
			part.Skin = covered(shape)
		}
	}
	if len(part.Skin) == 0 || len(part.Cloth) == 0 {
		return nil, ErrCoatSubject
	}
	return SubjectFromParts("a coat", []sassess.PartRef{{Path: "coat", Bounds: bounds, Value: part}})
}

// covered is the places of a skin that a coat is meant to be over.
func covered(skin *mesh.Mesh) []Place {
	points, normals := skin.Points(), skin.VertexNormals()
	var places []Place
	for i := 0; i < len(points); i += sampled {
		at := points[i]
		hands := at.Y < handsHeight && math.Abs(at.X) > handsAside
		if at.Y > coverLow && at.Y < coverHigh && !hands && normals[i].Len() > 0 {
			places = append(places, Place{At: at, Out: normals[i].Unit()})
		}
	}
	return places
}

// CoatSuite is the checks a coat on a body is assessed by.
func CoatSuite() (sassess.Suite, error) {
	var checks []sassess.Criterion
	for _, one := range []struct {
		code  string
		check func(string, CoatPart) []sassess.Finding
	}{
		{CodeSkinThrough, fitted}, {CodeButtonOff, buttoned}, {CodeOddValue, oddCoat},
	} {
		criterion, err := sassess.NewCriterion(CoatFamily+"."+one.code,
			func(_ context.Context, subject sassess.Subject) ([]sassess.Finding, error) {
				var found []sassess.Finding
				for _, ref := range subject.Parts() {
					if part, ok := ref.Value.(CoatPart); ok {
						found = append(found, one.check(ref.Path, part)...)
					}
				}
				return found, nil
			})
		if err != nil {
			return sassess.Suite{}, err
		}
		checks = append(checks, criterion)
	}
	return sassess.NewSuite(CoatFamily, checks...)
}

// nearest is how far along a ray the first cloth is, within reach.
func nearest(cloth []*mesh.Mesh, ray maths.Ray, reach float64) (float64, bool) {
	best, found := reach, false
	for _, sheet := range cloth {
		if far, hit := sheet.Hit(ray, 1e-6, best); hit {
			best, found = far, true
		}
	}
	return best, found
}

// fitted finds skin through the cloth, and cloth too tight or too loose.
func fitted(path string, part CoatPart) []sassess.Finding {
	var gaps []float64
	var through []Place
	worst := 0.0
	for _, place := range part.Skin {
		if gap, out := nearest(part.Cloth, maths.NewRay(place.At, place.Out), gapReach); out {
			gaps = append(gaps, gap)
		} else if deep, in := nearest(part.Cloth, maths.NewRay(place.At, place.Out.Scale(-1)), sunkReach); in {
			through = append(through, place)
			worst = max(worst, deep)
		}
	}
	var found []sassess.Finding
	if len(through) > 0 {
		found = append(found, coatFinding(path, CodeSkinThrough, sassess.SeverityViolation,
			sassess.Measurement{Quantity: "through", Unit: "m", Measured: worst},
			through[0].At,
			fmt.Sprintf("skin shows through the coat at %d places, by up to %.0f mm", len(through), 1000*worst),
			fmt.Sprintf("give the cloth more room: set clearance: %.3g", part.Coat.Clearance+worst+.004)))
	}
	if len(gaps) == 0 {
		return found
	}
	slices.Sort(gaps)
	return append(found, roomy(path, part, gaps)...)
}

// roomy judges the gaps between skin and cloth, sorted.
func roomy(path string, part CoatPart, gaps []float64) []sassess.Finding {
	var found []sassess.Finding
	at := part.Skin[0].At
	touching, _ := slices.BinarySearch(gaps, tightGap)
	if share := float64(touching) / float64(len(gaps)); share > tightMost {
		found = append(found, coatFinding(path, CodeCoatTight, sassess.SeverityWarning,
			sassess.Measurement{Quantity: "touching", Unit: "share", Measured: share, Limit: tightMost}, at,
			fmt.Sprintf("the cloth lies on the skin at %.0f%% of places", 100*share),
			fmt.Sprintf("set clearance: %.3g", max(part.Coat.Clearance*2, .008))))
	}
	if middle := gaps[len(gaps)/2]; middle > looseGap {
		found = append(found, coatFinding(path, CodeCoatLoose, sassess.SeverityAdvisory,
			sassess.Measurement{Quantity: "gap", Unit: "m", Measured: middle, Limit: looseGap}, at,
			fmt.Sprintf("the coat stands %.0f mm off its wearer", 1000*middle),
			"set clearance: 0.008; a peacoat is boxy, and this is a tent"))
	}
	return found
}

// buttoned finds buttons that float off the cloth.
func buttoned(path string, part CoatPart) []sassess.Finding {
	var found []sassess.Finding
	for i, button := range part.Buttons {
		least := math.Inf(1)
		points := button.Points()
		for k := 0; k < len(points); k += sampled {
			for _, sheet := range part.Cloth {
				least = min(least, math.Abs(sheet.Distance(points[k])))
			}
		}
		if least <= buttonGap {
			continue
		}
		box := button.Bounds()
		found = append(found, coatFinding(path, CodeButtonOff, sassess.SeverityViolation,
			sassess.Measurement{Quantity: "off-cloth", Unit: "m", Measured: least, Limit: buttonGap},
			box.Min.Add(box.Max).Scale(.5),
			fmt.Sprintf("button %d floats %.0f mm off the cloth", i+1, 1000*least),
			fmt.Sprintf("move it %.0f mm back onto the cloth: set lift: the cloth's own, %.3g",
				1000*least, part.Coat.Thickness*1.15)))
	}
	return found
}

// oddCoat finds values that no real coat has.
func oddCoat(path string, part CoatPart) []sassess.Finding {
	values := map[string]float64{"clearance": part.Coat.Clearance,
		"thickness": part.Coat.Thickness, "wear": part.Coat.Wear}
	var found []sassess.Finding
	for _, usual := range coatGuide().Usual {
		value := values[usual.Key]
		if value >= usual.Least && value <= usual.Most {
			continue
		}
		limit, low := usual.Most, value < usual.Least
		if low {
			limit = usual.Least
		}
		one := coatFinding(path, CodeOddValue, sassess.SeverityAdvisory,
			sassess.Measurement{Quantity: usual.Key, Measured: value, Limit: limit, Minimum: low},
			part.Skin[0].At,
			fmt.Sprintf("%s is %.3g; real ones run from %.3g to %.3g", usual.Key, value, usual.Least, usual.Most),
			fmt.Sprintf("%s. Set %s: %.3g", usual.Why, usual.Key, usual.Good))
		found = append(found, one)
	}
	return found
}

// coatFinding is one finding about a coat, at a place.
func coatFinding(path, code string, severity sassess.Severity, measured sassess.Measurement,
	at maths.Vec, message, hint string) sassess.Finding {
	return sassess.Finding{Code: code, Severity: severity, PartPath: path,
		Region: sassess.PointRegion(at, .1), Measurement: measured, Message: message, Hint: hint}
}
