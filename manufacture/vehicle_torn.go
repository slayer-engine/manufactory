package manufacture

import (
	"context"
	"fmt"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// tornFindings runs the check for splinters over the parts of a vehicle
// file that have openings cut in them.
func tornFindings(ctx context.Context, row Kind) ([]sassess.Finding, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return nil, err
	}
	var refs []sassess.PartRef
	for index, item := range profile.parts {
		if len(item.spec.Openings) == 0 {
			continue
		}
		value := item.holed()
		refs = append(refs, sassess.PartRef{
			Path:   fmt.Sprintf("%s#%d", item.spec.Name, index),
			Bounds: transformed(value.Whole, item.frame), Value: value})
	}
	if len(refs) == 0 {
		return nil, nil
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		return nil, err
	}
	criterion, err := massess.TornCriterion()
	if err != nil {
		return nil, err
	}
	return criterion.Assess(ctx, subject)
}

// holed is a body as its openings leave it, in its own space, with the box
// of it uncut.
func (item vehiclePart) holed() massess.HoledPart {
	whole := bodySheet(item.spec).closed()
	first := whole.surface[0][0]
	value := massess.HoledPart{At: item.frame,
		Whole: maths.NewBox(first, first)}
	for _, face := range whole.surface {
		for _, p := range face {
			value.Whole = enclosing(value.Whole, maths.NewBox(p, p))
		}
	}
	for _, face := range item.spec.opening(whole).surface {
		value.Faces = append(value.Faces, face)
	}
	return value
}
