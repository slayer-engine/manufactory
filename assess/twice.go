package assess

import (
	"context"
	"fmt"
	"math"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodePartTwice is a part that lies exactly on another: the same skin drawn in
// the same place. It costs its whole weight again, and where the two differ in
// colour the picture speckles. It was first a chair's arm on the middle line,
// mirrored onto itself, 2026-12-23.
const CodePartTwice = "part-twice"

// The limits of the check.
const (
	// twiceNear is how far apart, in metres, two skins are one skin: more than
	// the rounding of a mirror or a turn, and less than a coat of paint.
	twiceNear = .0001
	// twiceShare is the share of each skin that must lie on the other. Two
	// parts made to fill the same box, as a pane and its frame, share less.
	twiceShare = .98
)

// TwiceCriterion asks of every two parts whether one is drawn on the other.
func TwiceCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.twice",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			parts := solidsOf(subject)
			if none := unread(subject, parts); none != nil {
				return none, nil
			}
			return twice(parts), nil
		})
}

// twice is each part that lies exactly on one before it, once for each name.
func twice(parts []*solid) []sassess.Finding {
	var found copies
	for i, one := range parts {
		for _, other := range parts[:i] {
			if !sameBox(one.box, other.box) {
				continue
			}
			share := min(one.lying(other), other.lying(one))
			if share < twiceShare {
				continue
			}
			found.add(one, other, one.drawnOn(other, share))
			break
		}
	}
	return found.told()
}

// sameBox is whether two boxes have the same corners.
func sameBox(one, other maths.Box) bool {
	return one.Min.Sub(other.Min).Len() < twiceNear &&
		one.Max.Sub(other.Max).Len() < twiceNear
}

// lying is the share of the places on a part's skin that are on another's.
func (one *solid) lying(other *solid) float64 {
	if len(one.samples) == 0 {
		return 0
	}
	count := 0
	for _, p := range one.samples {
		// a place walked onto a skin is not quite on it: that much is let off
		off := one.offSkin(p, one.box.Max.Sub(one.box.Min).Len())
		if other.offSkin(p, off+2*twiceNear) < off+twiceNear {
			count++
		}
	}
	return float64(count) / float64(len(one.samples))
}

// offSkin is how far a place is from the nearest of a part's skin, or most
// where it is that far or further.
func (one *solid) offSkin(p maths.Vec, most float64) float64 {
	far := one.skin.point(p, most)
	for _, field := range one.part.Fields {
		far = min(far, math.Abs(field.distance(p)))
	}
	return far
}

// drawnOn is the finding on a part that lies on another.
func (one *solid) drawnOn(other *solid, share float64) sassess.Finding {
	hint := "take one of the two out"
	if plain(one.ref.Path) == plain(other.ref.Path) {
		hint = "a copy came back to where another is. A part with `around` from " +
			"0 to 360 has its last on its first: end it one step short. One " +
			"with `repeat` and no step has them all in one place"
	}
	return sassess.Finding{Code: CodePartTwice,
		Severity: sassess.SeverityWarning, PartPath: one.ref.Path,
		Region: regionOf(one.box),
		Measurement: sassess.Measurement{Quantity: "shared", Unit: "share",
			Measured: share, Limit: twiceShare},
		Message: fmt.Sprintf("%s lies exactly on %s: the same thing is drawn "+
			"twice in one place", one.ref.Path, other.ref.Path),
		Hint: hint}
}
