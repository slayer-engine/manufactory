package manufacture

import (
	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// AssessPair asks whether one vehicle set down on another fits it: at is
// where the host stands in the guest's own frame, in metres, x right, y up
// and minus z forward.
func AssessPair(guest, host Kind, at maths.Subspace) ([]sassess.Finding, error) {
	guests, err := placedSolids(guest, maths.Local())
	if err != nil {
		return nil, err
	}
	hosts, err := placedSolids(host, at)
	if err != nil {
		return nil, err
	}
	return massess.FitmentBetween(guests, hosts)
}

// placedSolids are a vehicle's parts as solids, set down somewhere.
func placedSolids(row Kind, at maths.Subspace) (massess.Placed, error) {
	made := massess.Placed{Name: row.name}
	refs, err := showingRefs(row, nil)
	if err == nil && len(refs) == 0 {
		refs, err = madeSolids(row)
	}
	if err != nil {
		return made, err
	}
	for _, ref := range refs {
		value, known := ref.Value.(massess.SolidPart)
		if !known {
			continue
		}
		made.Parts = appendSolid(made.Parts, ref.Path, movedSolid(value, at))
	}
	return made, nil
}

// movedSolid is a solid set down somewhere.
func movedSolid(value massess.SolidPart, at maths.Subspace) massess.SolidPart {
	moved := func(faces [][3]maths.Vec) [][3]maths.Vec {
		var made [][3]maths.Vec
		for _, face := range faces {
			made = append(made, [3]maths.Vec{at.Out(face[0]), at.Out(face[1]),
				at.Out(face[2])})
		}
		return made
	}
	value.Faces, value.Filled = moved(value.Faces), moved(value.Filled)
	var fields []massess.Field
	for _, field := range value.Fields {
		fields = append(fields, massess.Field{Shape: field.Shape,
			At: field.At.Within(at)})
	}
	value.Fields = fields
	var open []maths.Box
	for _, box := range value.Open {
		open = append(open, transformed(box, at))
	}
	value.Open = open
	if foil := value.Foil; foil != nil {
		value.Foil = &massess.FoilEdges{
			Root: [2]maths.Vec{at.Out(foil.Root[0]), at.Out(foil.Root[1])},
			Tip:  [2]maths.Vec{at.Out(foil.Tip[0]), at.Out(foil.Tip[1])}}
	}
	return value
}
