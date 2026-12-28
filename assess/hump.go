package assess

import (
	"context"
	"fmt"
	"math"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeHump is a roof, bonnet or lid with a valley down its middle that no
// rail asked for: the skin swells between the middle and the next rail out.
const CodeHump = "body-hump"

// humpLeast is how far, in metres, the skin may stand above both the rails it
// runs between. A roof a metre wide shows a valley deeper than this.
const humpLeast = .006

// HumpCriterion asks of every body made of rails whether its skin stands
// higher beside the middle than on it, where its rails do not.
func HumpCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.hump",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			var found []sassess.Finding
			for _, ref := range subject.Parts() {
				part, known := ref.Value.(LookPart)
				if !known || len(part.Lines) < 2 {
					continue
				}
				if one := worstHump(ref.Path, part); one != nil {
					found = append(found, *one)
				}
			}
			return found, nil
		})
}

// worstHump is the deepest valley down the middle of a body, or nil.
func worstHump(path string, part LookPart) *sassess.Finding {
	top, next := part.Lines[0], part.Lines[1]
	var middle, crown maths.Vec
	worst := humpLeast
	from, to := math.Inf(1), math.Inf(-1)
	for _, row := range part.Deck {
		edge := lineAt(next, row[0].Z)
		high := row[0]
		for _, p := range row {
			if math.Abs(p.X) < math.Abs(edge.X) && p.Y > high.Y {
				high = p
			}
		}
		rise := high.Y - max(row[0].Y, edge.Y)
		if rise <= humpLeast {
			continue
		}
		from, to = min(from, row[0].Z), max(to, row[0].Z)
		if rise > worst {
			worst, middle, crown = rise, row[0], high
		}
	}
	if from > to {
		return nil
	}
	return &sassess.Finding{Code: CodeHump,
		Severity: sassess.SeverityWarning, PartPath: path,
		Region: regionOf(maths.NewBox(crown, crown)),
		Measurement: sassess.Measurement{Quantity: "rise", Unit: "m",
			Measured: worst, Limit: humpLeast},
		Message: fmt.Sprintf("%s has two humps with a valley down its middle, "+
			"from along %.2f to %.2f: at along %.2f the skin is %.0f mm higher "+
			"at out %.2f than on rail %s", path, from, to, middle.Z,
			1000*worst, math.Abs(crown.X), top.Name),
		Hint: fmt.Sprintf("A roof was once drawn with a rail down its middle and "+
			"one at its edge, and nothing between. The skin swelled on its way "+
			"from one to the other, and the roof had two humps with a valley "+
			"between them. A rail half way out mended it. Add this one between "+
			"%s and %s:\n%s", top.Name, next.Name, domeRail(top, next)),
	}
}

// domeRail is the rail that makes a dome between the middle of a top and the
// rail beside it: half way out, and a quarter of the way down.
func domeRail(top, next SkinLine) string {
	points := make([]string, len(top.Points))
	for i, at := range top.Points {
		edge := lineAt(next, at.Z)
		points[i] = fmt.Sprintf("[%.3f,%.3f,%.3f]", at.Z, math.Abs(edge.X)/2,
			at.Y-(at.Y-edge.Y)/4)
	}
	return fmt.Sprintf("- {name: %s-dome, points: [%s]}", top.Name,
		strings.Join(points, ","))
}
