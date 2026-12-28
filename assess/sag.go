package assess

import (
	"context"
	"fmt"
	"math"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeSag is a floor that hangs below every rail of its body, because the
// skin turned a corner softly and was not held flat after it.
const CodeSag = "body-sag"

// sagLeast is how far, in metres, a floor may hang under the lowest rail. A
// hem that waves more than this is seen from the front and the side.
const sagLeast = .01

// SagCriterion asks of every body made of rails whether its floor hangs lower
// than its rails do.
func SagCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.sag",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			var found []sassess.Finding
			for _, ref := range subject.Parts() {
				part, known := ref.Value.(LookPart)
				if !known || len(part.Lines) < 3 {
					continue
				}
				if one := worstSag(ref.Path, part); one != nil {
					found = append(found, *one)
				}
			}
			return found, nil
		})
}

// worstSag is where a floor hangs lowest under its rails, or nil.
func worstSag(path string, part LookPart) *sassess.Finding {
	belly, last := part.Lines[len(part.Lines)-1], part.Lines[len(part.Lines)-2]
	worst := sagLeast
	from, to := math.Inf(1), math.Inf(-1)
	var where maths.Vec
	for _, row := range part.Keel {
		// the skin itself where the last rail is, for a rail curves between its
		// points
		edge := math.Abs(lineAt(last, row[0].Z).X)
		low, held := row[0], row[0]
		for _, p := range row {
			if math.Abs(math.Abs(p.X)-edge) < math.Abs(math.Abs(held.X)-edge) {
				held = p
			}
			if math.Abs(p.X) <= edge && p.Y < low.Y {
				low = p
			}
		}
		drop := min(row[0].Y, held.Y) - low.Y
		if drop <= sagLeast {
			continue
		}
		from, to = min(from, low.Z), max(to, low.Z)
		if drop > worst {
			worst, where = drop, low
		}
	}
	if from > to {
		return nil
	}
	far, count := 0.0, float64(len(last.Points))
	for _, at := range last.Points {
		far += lineAt(belly, at.Z).Sub(at).Len() / count
	}
	return &sassess.Finding{Code: CodeSag,
		Severity: sassess.SeverityWarning, PartPath: path,
		Region: regionOf(maths.NewBox(where, where)),
		Measurement: sassess.Measurement{Quantity: "drop", Unit: "m",
			Measured: worst, Limit: sagLeast},
		Message: fmt.Sprintf("the floor of %s sags from along %.2f to %.2f: at "+
			"along %.2f, out %.2f, it is %.0f mm below its lowest rail", path,
			from, to, where.Z, math.Abs(where.X), 1000*worst),
		Hint: fmt.Sprintf("A floor was once left to run from a soft corner straight "+
			"to the middle of the belly. With nothing to hold it, it hung 7 cm "+
			"down and the hem of the car waved. A rail just past the corner held "+
			"it. Add this one between %s and %s:\n%s", last.Name, belly.Name,
			railWords(last.Name+"-hold",
				last, belly, cornerHold*far)),
	}
}
