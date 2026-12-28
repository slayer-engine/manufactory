package manufacture

import (
	"fmt"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// WaysParts are the parts of a kind as assess.AnimalWays and assess.Flights
// read them, stood in a place: a room among the rooms beside it. A vehicle's
// parts have their own names, and anything else's are named for their matter.
func WaysParts(row Kind, at maths.Subspace) ([]sassess.PartRef, error) {
	var refs []sassess.PartRef
	err := EachWaysPart(row, at, func(ref sassess.PartRef) {
		refs = append(refs, ref)
	})
	return refs, err
}

// EachWaysPart gives the parts of WaysParts one at a time, and keeps none of a
// vehicle's: a room full of stores is more than there is room for at once.
func EachWaysPart(row Kind, at maths.Subspace,
	give func(sassess.PartRef)) error {
	some := false
	err := eachLook(row, func(ref sassess.PartRef) {
		some = true
		give(stoodWays(ref, at))
	})
	if err != nil || some {
		return err
	}
	refs, err := madeWays(row, at)
	for _, ref := range refs {
		give(ref)
	}
	return err
}

// stoodWays is a look's part stood in a place.
func stoodWays(ref sassess.PartRef, at maths.Subspace) sassess.PartRef {
	part, _ := ref.Value.(massess.LookPart)
	stood := massess.LookPart{Faces: part.Faces, Clear: part.Clear}
	for f, face := range stood.Faces {
		for k, corner := range face {
			stood.Faces[f][k] = at.Out(corner)
		}
	}
	for _, field := range part.Fields {
		field.At = field.At.Within(at)
		stood.Fields = append(stood.Fields, field)
	}
	ref.Value, ref.Bounds = stood, transformed(ref.Bounds, at)
	return ref
}

// madeWays are the parts of a kind that is made whole.
func madeWays(row Kind, at maths.Subspace) ([]sassess.PartRef, error) {
	made, err := Make(row, Sow(1))
	if err != nil {
		return nil, err
	}
	things, err := made.Things(at)
	if err != nil {
		return nil, err
	}
	refs := make([]sassess.PartRef, 0, len(things))
	for i, one := range things {
		name := row.name
		if one.Material != nil {
			name += "/" + one.Material.Name
		}
		refs = append(refs, thingWays(fmt.Sprintf("%s#%d", name, i), one)...)
	}
	return refs, nil
}

// thingWays is a thing as parts: each mesh of a group by itself, so that a box
// says where it is.
func thingWays(name string, one thing.Thing) []sassess.PartRef {
	space := one.Motion.At(0)
	group, many := one.Shape.(*shape.MeshGroup)
	if !many {
		return []sassess.PartRef{wayPart(name, one.Shape, space)}
	}
	var refs []sassess.PartRef
	for _, member := range group.Members() {
		refs = append(refs, wayPart(name, member.Mesh,
			member.Space.Within(space)))
	}
	return refs
}

// wayPart is one shape where it stands.
func wayPart(name string, solid shape.Shape,
	space maths.Subspace) sassess.PartRef {
	var part massess.LookPart
	switch solid.(type) {
	case *mesh.Mesh, *shape.Mesh:
		var faces massess.RoundPart
		roundFaces(&faces, solid, space)
		part.Faces = faces.Faces
	default:
		part.Fields = []massess.Field{{Shape: solid, At: space}}
	}
	return sassess.PartRef{Path: name, Value: part,
		Bounds: transformed(solid.Bounds(), space)}
}
