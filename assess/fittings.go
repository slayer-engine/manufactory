package assess

import (
	"context"
	"strings"

	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// A tube's end is a sharp edge, and a lamp is rings one within another. Asked
// of a vehicle's fittings, the two checks written for its sheet metal find
// something in every good one, and hide what is wrong.

// fittingLong is the longest a part may be and still be a fitting and not
// a panel, in metres.
const fittingLong = .35 // picked: over a lamp, a mirror or a wing's foot

// turned is whether a part is turned or drawn: a ring, a rod, a pipe or a plug.
func turned(ref sassess.PartRef) bool {
	placed, ok := ref.Value.(warp.PlacedPart)
	if !ok {
		return false
	}
	switch placed.Solid.(type) {
	case *warp.Tube, *warp.Sweep:
		return true
	}
	return false
}

// fitting is whether a part is a small thing fixed to a vehicle.
func fitting(ref sassess.PartRef) bool {
	span := ref.Bounds.Max.Sub(ref.Bounds.Min)
	return turned(ref) || max(span.X, span.Y, span.Z) < fittingLong
}

// assemblyOf is the group a part's path puts it in: lamp, of lamp/lens#4.
func assemblyOf(path string) string {
	group, _, _ := strings.Cut(path, "/")
	return group
}

// trimThin is how thin a part is that is a strip and not a panel, in metres.
const trimThin = .03 // picked: over a belt line, a wiper or a plate

// sheetEdge is whether a sharp edge is on sheet metal, and not on a strip.
func sheetEdge(finding sassess.Finding, parts map[string]sassess.PartRef) bool {
	part := parts[finding.PartPath]
	span := part.Bounds.Max.Sub(part.Bounds.Min)
	return !fitting(part) && min(span.X, span.Y, span.Z) >= trimThin
}

// sheetOverlap is whether two parts that overlap are two panels, and not the
// layers of one assembly, or a fitting let into what holds it.
func sheetOverlap(finding sassess.Finding, parts map[string]sassess.PartRef) bool {
	one, other, both := strings.Cut(finding.PartPath, " <> ")
	return !both || assemblyOf(one) != assemblyOf(other) &&
		!fitting(parts[one]) && !fitting(parts[other])
}

// only is a criterion that gives another's findings where they matter.
func only(of sassess.Criterion, matters func(sassess.Finding,
	map[string]sassess.PartRef) bool) (sassess.Criterion, error) {
	return sassess.NewCriterion(of.ID(), func(ctx context.Context,
		subject sassess.Subject) ([]sassess.Finding, error) {
		findings, err := of.Assess(ctx, subject)
		if err != nil {
			return nil, err
		}
		parts := map[string]sassess.PartRef{}
		for _, ref := range subject.Parts() {
			parts[ref.Path] = ref
		}
		var kept []sassess.Finding
		for _, finding := range findings {
			if matters(finding, parts) {
				kept = append(kept, finding)
			}
		}
		return kept, nil
	})
}
