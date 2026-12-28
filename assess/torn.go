package assess

import (
	"context"
	"fmt"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeOpeningTorn is a body whose openings have left a splinter of skin
// standing outside it. Seen first as hairs on wheels: two openings cut from
// opposite sides on one outline, each with its edge turned in.
const CodeOpeningTorn = "opening-torn"

// tornLeast is how far, in metres, skin may stand past the body it was cut
// from, for what the cutting rounds.
const tornLeast = .001

// HoledPart is the Value of a part with openings, for the check that they
// were cut clean. All but At is in the part's own space.
type HoledPart struct {
	// Faces are its triangles as cut.
	Faces [][3]maths.Vec
	// Whole is the box of the body before anything was cut out of it.
	Whole maths.Box
	// At is where the part stands.
	At maths.Subspace
}

// TornCriterion asks of every part with openings whether any of its skin
// stands outside the body it was cut from. Cutting only takes away, and an
// edge turned in stays within, so whatever is outside is a splinter.
func TornCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.torn",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			var found []sassess.Finding
			for _, ref := range subject.Parts() {
				part, known := ref.Value.(HoledPart)
				if !known {
					continue
				}
				past, at := part.splinter()
				if past > tornLeast {
					found = append(found, torn(ref, past, part.At.Out(at)))
				}
			}
			return found, nil
		})
}

// splinter is how far the farthest skin stands outside the whole body, and
// where that is.
func (part HoledPart) splinter() (float64, maths.Vec) {
	most, where := 0.0, maths.Vec{}
	for _, face := range part.Faces {
		for _, p := range face {
			low, high := part.Whole.Min.Sub(p), p.Sub(part.Whole.Max)
			past := max(low.X, low.Y, low.Z, high.X, high.Y, high.Z)
			if past > most {
				most, where = past, p
			}
		}
	}
	return most, where
}

// torn is the finding for a part with a splinter outside it.
func torn(ref sassess.PartRef, past float64, at maths.Vec) sassess.Finding {
	return sassess.Finding{Code: CodeOpeningTorn,
		Severity: sassess.SeverityWarning, PartPath: ref.Path,
		Region: sassess.Region{Area: ref.Bounds, Focus: at},
		Measurement: sassess.Measurement{Quantity: "past-body", Unit: "m",
			Measured: past, Limit: tornLeast},
		Message: fmt.Sprintf("cutting the openings of %s left a splinter "+
			"that stands %.3f m outside it, at [%.2f, %.2f, %.2f]", ref.Path,
			past, at.X, at.Y, at.Z),
		Hint: "Two openings cut from opposite sides, as front and rear, " +
			"must not share an outline: make the second one 0.0007 smaller " +
			"all round (oval: [0,0,0.2220,0.2220], then [0,0,0.2213,0.2213]). " +
			"If there is only one opening, move its outline by 0.0007."}
}
