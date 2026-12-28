package assess

import (
	"context"
	"fmt"
	"math"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// CodeCornerHard is a corner with no radius in painted bodywork. Sheet metal
// is folded, never sharp: a corner with no radius catches no light, and the
// car looks cut from board.
const CodeCornerHard = "corner-hard"

const (
	// cornerTurn is the most a painted skin may turn at once, in degrees.
	// Under it an edge reads as a crease, which a press can make.
	cornerTurn = 50.0
	// cornerFold is how far to either side of the corner the two rails that
	// round it stand, in metres.
	cornerFold = .02
	// cornerSheet is how near another rail of the body is when the edge is that
	// of a thin sheet, as the lip of a wing: a sheet has a real edge.
	cornerSheet = .03
)

// CornerCriterion asks of every painted body made of rails whether a rail
// that says edge: true turns the skin further than a press could fold it.
func CornerCriterion() (sassess.Criterion, error) {
	return sassess.NewCriterion("manufactory.corner",
		func(_ context.Context, subject sassess.Subject) (
			[]sassess.Finding, error) {
			var found []sassess.Finding
			for _, ref := range subject.Parts() {
				part, known := ref.Value.(LookPart)
				if !known || !part.Glossy {
					continue
				}
				for k := 1; k+1 < len(part.Lines); k++ {
					if one := hardCorner(ref.Path, part.Lines, k); one != nil {
						found = append(found, *one)
					}
				}
			}
			return found, nil
		})
}

// corner is how a skin turns at one point of a rail.
type corner struct {
	at, before, after maths.Vec // the point, and the ways to the next rails
	turn              float64   // degrees
}

// hardCorner is what is wrong with one rail, or nil.
func hardCorner(path string, lines []SkinLine, k int) *sassess.Finding {
	line := lines[k]
	if !line.Edge {
		return nil
	}
	var worst corner
	from, to := math.Inf(1), math.Inf(-1)
	// the ends are where the skin closes, and have no section
	for i := 1; i+1 < len(line.Points); i++ {
		here := turnAt(line.Points[i], lines[k-1], lines[k+1])
		if onSheet(line.Points[i], lines, k) {
			continue
		}
		if here.turn <= cornerTurn {
			continue
		}
		from, to = min(from, here.at.Z), max(to, here.at.Z)
		if here.turn > worst.turn {
			worst = here
		}
	}
	if worst.turn == 0 {
		return nil
	}
	return &sassess.Finding{Code: CodeCornerHard,
		Severity: sassess.SeverityWarning, PartPath: path,
		Region: regionOf(maths.NewBox(worst.at, worst.at)),
		Measurement: sassess.Measurement{Quantity: "turn", Unit: "degrees",
			Measured: worst.turn, Limit: cornerTurn},
		Message: fmt.Sprintf("rail %s of %s is a knife edge: the paint turns "+
			"%.0f degrees at once, from along %.2f to %.2f", line.Name, path,
			worst.turn, from, to),
		Hint: cornerWords(lines, k),
	}
}

// onSheet is whether a point of a rail is at the edge of a thin sheet: some
// other rail of the body passes close by it.
func onSheet(at maths.Vec, lines []SkinLine, k int) bool {
	for i, line := range lines {
		if i != k && lineAt(line, at.Z).Sub(at).Len() < cornerSheet {
			return true
		}
	}
	return false
}

// turnAt is how far the section turns at a point, from the rail before it to
// the rail after.
func turnAt(at maths.Vec, before, after SkinLine) corner {
	made := corner{at: at, before: lineAt(before, at.Z).Sub(at),
		after: lineAt(after, at.Z).Sub(at)}
	if made.before.Len() < geometryLeast || made.after.Len() < geometryLeast {
		return made
	}
	made.before, made.after = made.before.Unit(), made.after.Unit()
	made.turn = 180 - math.Acos(max(-1, min(1,
		made.before.Dot(made.after))))*180/math.Pi
	return made
}

// geometryLeast is a length under which two points are one, in metres.
const geometryLeast = 1e-6

// lineAt is where a line is at a place along, straight between its points.
func lineAt(line SkinLine, along float64) maths.Vec {
	points := line.Points
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		if along <= b.Z || i == len(points)-1 {
			share := 0.0
			if b.Z != a.Z {
				share = max(0, min(1, (along-a.Z)/(b.Z-a.Z)))
			}
			return a.Add(b.Sub(a).Scale(share))
		}
	}
	return points[0]
}

// cornerFar is how far off the next rail may be before the skin needs holding
// on its way there, in metres, and cornerHold how far along that way the rail
// is that holds it. Without one a floor a metre wide sags seven centimetres.
const (
	cornerFar  = .15
	cornerHold = .05
)

// cornerWords is the rails to put in the place of one that is a knife edge.
func cornerWords(lines []SkinLine, k int) string {
	line, before, after := lines[k], lines[k-1], lines[k+1]
	rails := []string{railWords(line.Name, line, before, cornerFold),
		railWords(line.Name+"-under", line, after, cornerFold)}
	far, count := 0.0, float64(len(line.Points))
	for _, at := range line.Points {
		far += lineAt(after, at.Z).Sub(at).Len() / count
	}
	words := ""
	if far > cornerFar {
		rails = append(rails, railWords(line.Name+"-floor", line, after,
			cornerFold+cornerHold*far))
		words = "; then the floor sagged, until a third held it level"
	}
	return fmt.Sprintf("A sill was once given edge: true. The paint turned at "+
		"once, caught no light, and the car looked cut from board. Two rails "+
		"a little apart, with no edge, made it metal again%s. Put these %d "+
		"rails in the place of rail %s, in this order:\n%s", words, len(rails),
		line.Name, strings.Join(rails, "\n"))
}

// railWords is a rail as a recipe has it, each point moved toward the rail
// beside it: by so much, or by a third of the way where the two are close, so
// that they never cross.
func railWords(name string, line, beside SkinLine, by float64) string {
	points := make([]string, len(line.Points))
	for i, at := range line.Points {
		way := lineAt(beside, at.Z).Sub(at)
		if far := way.Len(); far > geometryLeast {
			at = at.Add(way.Scale(min(by/far, 1./3)))
		}
		points[i] = fmt.Sprintf("[%.3f,%.3f,%.3f]", at.Z, math.Abs(at.X), at.Y)
	}
	return fmt.Sprintf("- {name: %s, points: [%s]}", name,
		strings.Join(points, ","))
}
