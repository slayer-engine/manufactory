package manufacture

import (
	"context"
	"fmt"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// openFindings are the checks an open car needs and a coupe does not: its
// lining, and the bars and pipes that nothing covers.
func openFindings(ctx context.Context, row Kind,
	kept drawings) ([]sassess.Finding, error) {
	refs, err := showingRefs(row, kept)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	bars, err := rodRefs(row)
	if err != nil {
		return nil, err
	}
	var found []sassess.Finding
	for _, one := range []struct {
		refs  []sassess.PartRef
		build func() (sassess.Criterion, error)
	}{{refs, massess.LiningCriterion}, {bars, massess.RodCriterion}} {
		if len(one.refs) == 0 {
			continue
		}
		subject, err := massess.SubjectFromParts(row.name, one.refs)
		if err != nil {
			return nil, err
		}
		criterion, err := one.build()
		if err != nil {
			return nil, err
		}
		more, err := criterion.Assess(ctx, subject)
		if err != nil {
			return nil, err
		}
		found = append(found, more...)
	}
	return found, nil
}

// rodRefs are a vehicle file's beams that bend, as bars, where they stand.
// Copies of one beam are alike, so the first speaks for them.
func rodRefs(row Kind) ([]sassess.PartRef, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return nil, err
	}
	var refs []sassess.PartRef
	said := map[string]bool{}
	for index, item := range profile.parts {
		spec := item.spec
		if spec.Shape != "beam" || spec.Faceted || said[spec.Name] {
			continue
		}
		said[spec.Name] = true
		points := make([]maths.Vec, len(spec.Points))
		var box maths.Box
		for i, p := range spec.Points {
			points[i] = item.frame.Out(maths.V(p[0]*item.hand, p[1], p[2]))
			at := maths.NewBox(points[i], points[i])
			if i == 0 {
				box = at
			}
			box = enclosing(box, at)
		}
		refs = append(refs, sassess.PartRef{
			Path: fmt.Sprintf("%s#%d", spec.Name, index), Bounds: box,
			Value: massess.RodPart{Points: points, Radius: spec.Radius}})
	}
	return refs, nil
}
