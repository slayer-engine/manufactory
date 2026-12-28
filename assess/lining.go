package assess

import (
	"context"
	"fmt"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeLiningThrough is a cockpit's lining that comes out through the body it
// lines. It was first a strip of brown hide under a blue sill, 2026-12-23.
const CodeLiningThrough = "lining-through"

// The limits of the check.
const (
	// liningSamples is how many places on a tub are asked about, so that a
	// strip a centimetre wide along a car's side is met by several.
	liningSamples = 1200
	// liningShare is the share of them that may be out: under it, a corner.
	liningShare = .005
	// liningStep is how finely, in metres, the way back in is measured, and
	// liningFar how far it is looked for. A tub further out than that is
	// not a lining that shows but a tub in the wrong place.
	liningStep = .002
	liningFar  = .12
)

// LiningCriterion asks of every open tub whether its walls and its floor
// stay behind the skin of the body it is let into.
func LiningCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.lining",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			parts := solidsOf(subject)
			var found []sassess.Finding
			for _, one := range parts {
				if !one.part.Cockpit {
					continue
				}
				if host := one.lines(parts); host != nil {
					found = append(found, one.through(host, parts)...)
				}
			}
			return found, nil
		})
}

// lines is the part most of a tub is within, or nil where that is under
// half of it.
func (one *solid) lines(parts []*solid) *solid {
	var host *solid
	most := len(one.samples) / 2
	for _, other := range parts {
		if other == one || other.part.Glass || other.part.Cockpit {
			continue
		}
		inside := 0
		for _, p := range one.samples {
			if other.walled(p) {
				inside++
			}
		}
		if inside > most {
			most, host = inside, other
		}
	}
	return host
}

// poke is how far a place on a tub is outside its body's skin, and whether
// the way back is up, through the belly, and not in, through the side.
// Nought is a place that is behind the skin, or above it, as a rim is.
func (host *solid) poke(p maths.Vec) (far float64, up bool) {
	in := maths.V(-1, 0, 0)
	if p.X < 0 {
		in = maths.V(1, 0, 0)
	}
	for d := liningStep; d <= liningFar; d += liningStep {
		if host.walled(p.Sub(maths.V(0, d, 0))) {
			return 0, false // the skin is beneath it
		}
	}
	for d := liningStep; d <= liningFar; d += liningStep {
		if host.walled(p.Add(in.Scale(d))) {
			return d, false
		}
		if host.walled(p.Add(maths.V(0, d, 0))) {
			return d, true
		}
	}
	return 0, false
}

// through is the finding on a tub that shows outside its body, or none.
func (one *solid) through(host *solid, parts []*solid) []sassess.Finding {
	count, worst, at, belly := 0, 0.0, maths.Vec{}, false
	places := spread(one.part.Faces, liningSamples)
	for _, p := range places {
		if hidden(one, parts, p) {
			continue
		}
		far, up := host.poke(p)
		if far == 0 {
			continue
		}
		count++
		if far > worst {
			worst, at, belly = far, p, up
		}
	}
	share := float64(count) / float64(max(1, len(places)))
	if share <= liningShare {
		return nil
	}
	fix := "take that much and 0.01 more off the second and fifth numbers, " +
		"how far out it goes"
	if belly {
		fix = "add that much and 0.01 more to the third and sixth numbers, " +
			"how low it goes"
	}
	return []sassess.Finding{{Code: CodeLiningThrough,
		Severity: sassess.SeverityWarning, PartPath: one.ref.Path,
		Region: regionOf(one.box),
		Measurement: sassess.Measurement{Quantity: "outside", Unit: "share",
			Measured: share, Limit: liningShare},
		Message: fmt.Sprintf("%s shows through the outside of %s: the most "+
			"by %.3f m, at [%.2f, %.2f, %.2f]", one.ref.Path, host.ref.Path,
			worst, at.X, at.Y, at.Z),
		Hint: fmt.Sprintf("a tub's sections are [along, out, low, top, "+
			"inner, floor]. In those near %.2f along, %s.", at.Z, fix)}}
}

// hidden is whether some part other than the tub covers a place.
func hidden(one *solid, parts []*solid, p maths.Vec) bool {
	for _, other := range parts {
		if other != one && !other.part.Glass && other.walled(p) {
			return true
		}
	}
	return false
}
