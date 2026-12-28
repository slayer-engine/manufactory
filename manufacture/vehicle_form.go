package manufacture

import (
	"context"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
)

// formCriteria are the checks of how a body looks from outside.
var formCriteria = []func() (sassess.Criterion, error){
	massess.CornerCriterion,
	massess.DaylightCriterion,
	massess.HumpCriterion,
	massess.SagCriterion,
	massess.FaintCriterion,
	massess.NoseCriterion,
	massess.PlateCriterion,
}

// formFindings asks a vehicle file's parts how they look from outside. A
// boat made in code has no parts to name.
func formFindings(ctx context.Context, row Kind) ([]sassess.Finding, error) {
	refs, err := VehicleLooks(row)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		return nil, err
	}
	var found []sassess.Finding
	for _, build := range formCriteria {
		criterion, err := build()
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
