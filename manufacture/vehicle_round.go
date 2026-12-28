package manufacture

import (
	"context"
	"fmt"

	massess "github.com/slayer-engine/manufactory/assess"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// unassessed are the shapes that dent or weld their own skins, so that an
// uneven one is meant.
var unassessed = map[string]bool{
	"stock": true, "plated-hull": true, "trellis-cage": true,
}

// drawings are parts already drawn, by their number in the profile. Only
// a part without plates is kept: it is drawn the same for every check.
type drawings map[int][]thing.Thing

// roundRefs are the parts of a vehicle or boat as the roundness check
// reads them: a vehicle file's parts one by one, without growth, and
// anything made in code by its matters.
func roundRefs(row Kind, kept drawings) ([]sassess.PartRef, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return nil, err
	}
	if len(profile.parts) == 0 {
		return madeRefs(row)
	}
	var refs []sassess.PartRef
	for index, item := range profile.parts {
		// the tool cuts these skins itself, finely, and a recipe has no word for
		// how many pieces: a note on it is one no author can act on
		if unassessed[item.spec.Shape] || item.spec.Shape == "trace" ||
			len(item.spec.Rails) > 0 {
			continue
		}
		pieces, err := profile.drawn(item)
		if err != nil {
			return nil, fmt.Errorf("part %q: %w", item.spec.Name, err)
		}
		if item.spec.Panels == nil && item.hole == nil &&
			len(item.spec.Openings) == 0 {
			kept[index] = pieces
		}
		value := massess.RoundPart{Shape: item.spec.Shape,
			Faceted: item.spec.Faceted,
			Square:  item.spec.square(),
			Axis:    item.frame.Orientation.Out(loftAxis(item.spec.Shape)),
			Creases: item.creases()}
		refs = appendRound(refs,
			fmt.Sprintf("%s#%d", item.spec.Name, index), value, pieces)
	}
	return refs, nil
}

// squareFrom is the least top, bottom and side of a cross-section that is a
// box with its corners eased. An oval has 2 and the squarest has 12.
const squareFrom = 8

// square is whether every cross-section a body names is a box with eased
// corners: its first section on, flat above, below and beside.
func (spec vehiclePartSpec) square() bool {
	if len(spec.CrossSection) == 0 || spec.CrossSection[0].At != 0 {
		return false
	}
	for _, one := range spec.CrossSection {
		made := one.section()
		if min(made.Top, made.Bottom, made.Side) < squareFrom {
			return false
		}
	}
	return true
}

// creases are the planes of the sections a part keeps an edge at: those it
// names, and its two ends, where a cut end has a rim.
func (item vehiclePart) creases() []massess.CreasePlane {
	last := len(item.spec.Sections) - 1
	if last < 1 {
		return nil
	}
	axis := loftAxis(item.spec.Shape)
	var planes []massess.CreasePlane
	for _, index := range append([]int{0, last}, item.spec.Crease...) {
		along := item.spec.Sections[index][0]
		if item.spec.Shape == "foil" {
			along *= item.hand
		}
		planes = append(planes, massess.CreasePlane{
			At:     item.frame.Out(axis.Scale(along)),
			Facing: item.frame.Orientation.Out(axis)})
	}
	return planes
}

// drawn is one part's pieces, placed, without what grows on them.
func (row vehicleProfile) drawn(item vehiclePart) ([]thing.Thing, error) {
	finishes := vehicleFinishes(row.paint, row.trim)
	parts := &showcaseBuild{gadgetAssembly: gadgetAssembly{instrumentAssembly{
		fine:   cut{around: max(24, int(spacecraftValue("sides-quick")))},
		object: good{dressed: finishes}}}, seed: 1}
	item.draw(parts)
	if parts.trouble != nil {
		return nil, parts.trouble
	}
	return item.apart(parts, finishes)
}

// madeRefs are a made thing's matters, for a boat built in code.
func madeRefs(row Kind) ([]sassess.PartRef, error) {
	made, err := Make(row, Sow(1))
	if err != nil {
		return nil, err
	}
	things, err := made.Things(maths.Local())
	if err != nil {
		return nil, err
	}
	var refs []sassess.PartRef
	for i, one := range things {
		name := fmt.Sprintf("matter#%d", i)
		if one.Material != nil {
			name = fmt.Sprintf("%s#%d", one.Material.Name, i)
		}
		refs = appendRound(refs, name, massess.RoundPart{}, []thing.Thing{one})
	}
	return refs, nil
}

// appendRound adds a part made of pieces, when any of them has triangles.
func appendRound(refs []sassess.PartRef, path string,
	part massess.RoundPart, pieces []thing.Thing) []sassess.PartRef {
	for _, piece := range pieces {
		roundFaces(&part, piece.Shape, piece.Motion.At(0))
	}
	if len(part.Faces) == 0 {
		return refs
	}
	box := maths.NewBox(part.Faces[0][0], part.Faces[0][0])
	for _, face := range part.Faces {
		for _, p := range face {
			box = enclosing(box, maths.NewBox(p, p))
		}
	}
	return append(refs, sassess.PartRef{Path: path, Bounds: box, Value: part})
}

// roundFaces adds a shape's triangles, where they stand, with their
// normals. A shape that is truly round has none and is left out.
func roundFaces(part *massess.RoundPart, solid shape.Shape,
	space maths.Subspace) {
	add := func(corners, normals [3]maths.Vec, smooth bool) {
		for k := range corners {
			corners[k] = space.Out(corners[k])
			normals[k] = space.Orientation.Out(normals[k])
		}
		if !smooth {
			own := corners[1].Sub(corners[0]).
				Cross(corners[2].Sub(corners[0])).Unit()
			normals = [3]maths.Vec{own, own, own}
		}
		part.Faces = append(part.Faces, corners)
		part.Normals = append(part.Normals, normals)
	}
	switch made := solid.(type) {
	case *mesh.Mesh:
		for i := range made.FaceCount() {
			a, b, c := made.Corners(i)
			normals, smooth := made.CornerNormals(i)
			add([3]maths.Vec{a, b, c}, normals, smooth)
		}
	case *shape.Mesh:
		for _, f := range made.Faces {
			var corners, normals [3]maths.Vec
			smooth := made.Smooth && len(made.Normals) > 0
			for k, v := range f {
				corners[k] = made.Vertices[v]
				if smooth {
					normals[k] = made.Normals[v]
				}
			}
			add(corners, normals, smooth)
		}
	case *shape.MeshGroup:
		for _, member := range made.Members() {
			roundFaces(part, member.Mesh, member.Space.Within(space))
		}
	}
}

// AssessVehicle assesses any vehicle or boat: every part for flats that
// show on what should be round, for being buried or floating, and its
// warp solids by the coachwork suite.
func AssessVehicle(ctx context.Context, row Kind,
	opts massess.VehicleOptions) (sassess.Report, error) {
	kept := drawings{}
	found, err := roundFindings(ctx, row, kept)
	if err != nil {
		return sassess.Report{}, err
	}
	seen, err := showingFindings(ctx, row, kept)
	if err != nil {
		return sassess.Report{}, err
	}
	torn, err := tornFindings(ctx, row)
	if err != nil {
		return sassess.Report{}, err
	}
	found = append(found, torn...)
	found = append(found, seen...)
	open, err := openFindings(ctx, row, kept)
	if err != nil {
		return sassess.Report{}, err
	}
	found = append(found, open...)
	carried, err := sweptFindings(ctx, row, kept)
	if err != nil {
		return sassess.Report{}, err
	}
	found = append(found, carried...)
	form, err := formFindings(ctx, row)
	if err != nil {
		return sassess.Report{}, err
	}
	found = append(found, form...)
	opts.WarpOnly = true // the whole was looked at just above
	suite, err := massess.VehicleCoachworkSuite(opts)
	if err != nil {
		return sassess.Report{}, err
	}
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return sassess.Report{}, err
	}
	for _, item := range profile.parts {
		if !isWarpShape(item.spec.Shape) || item.spec.Shape == "warp-wheel" {
			continue
		}
		asm, err := VehicleWarpAssembly(row)
		if err != nil {
			return sassess.Report{}, err
		}
		report, err := asm.Assess(ctx, suite)
		if err != nil {
			return sassess.Report{}, err
		}
		return sassess.NewReport(report.Family(), report.Subject(),
			report.Pass(), append(report.Findings(), found...)), nil
	}
	const first = 1 // a report's passes are counted from one
	return sassess.NewReport("vehicle-coachwork", row.name, first, found), nil
}

// roundFindings runs the roundness check over a vehicle's mesh parts.
func roundFindings(ctx context.Context, row Kind,
	kept drawings) ([]sassess.Finding, error) {
	refs, err := roundRefs(row, kept)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		return nil, err
	}
	criterion, err := massess.RoundnessCriterion()
	if err != nil {
		return nil, err
	}
	return criterion.Assess(ctx, subject)
}
