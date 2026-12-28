package manufacture

import (
	"context"
	"fmt"
	"math"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/groom"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// AssessVehicleWorn makes a vehicle's parts and assesses them as an old
// ship's: what looks new, what shows its flats, what grows wrongly, and what
// is drawn past its box. A stock part is its own maker's to assess.
func AssessVehicleWorn(ctx context.Context, row Kind, options massess.SeawornOptions) (sassess.Report, error) {
	suite, err := massess.SeawornSuite(options)
	if err != nil {
		return sassess.Report{}, err
	}
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return sassess.Report{}, err
	}
	var refs []sassess.PartRef
	for index, item := range profile.parts {
		if item.spec.Shape == "stock" {
			continue
		}
		ref, err := profile.seaworn(item, index)
		if err != nil {
			return sassess.Report{}, fmt.Errorf("part %q: %w", item.spec.Name, err)
		}
		refs = append(refs, ref)
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		return sassess.Report{}, err
	}
	return suite.Assess(ctx, subject)
}

// seaworn is one part made, without its growth's bodies: only where they
// stand.
func (row vehicleProfile) seaworn(item vehiclePart, index int) (sassess.PartRef, error) {
	finishes := vehicleFinishes(row.paint, row.trim)
	parts := &showcaseBuild{gadgetAssembly: gadgetAssembly{instrumentAssembly{
		fine:   cut{around: max(24, int(spacecraftValue("sides-quick")))},
		object: good{dressed: finishes}}}, seed: 1}
	item.draw(parts)
	if parts.trouble != nil {
		return sassess.PartRef{}, parts.trouble
	}
	pieces, err := item.apart(parts, finishes)
	if err != nil {
		return sassess.PartRef{}, err
	}
	box, err := item.localBounds()
	if err != nil {
		return sassess.PartRef{}, err
	}
	value := massess.SeawornPart{Clear: item.finish == showcaseClearGlass,
		Rough: item.spec.Shape == "plated-hull" || item.spec.Shape == "trellis-cage",
		Axis:  item.frame.Orientation.Out(loftAxis(item.spec.Shape)),
		Shape: item.spec.Shape, Specs: item.spec.guided(),
		Faceted: item.spec.Faceted,
		Room:    transformed(item.handed(box), item.frame)}
	if item.spec.Worn != nil {
		value.Wear = item.spec.Worn.Wear
	}
	low, high := maths.V(math.Inf(1), math.Inf(1), math.Inf(1)), maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))
	for _, piece := range pieces {
		skin, err := groomSkin(piece.Shape)
		if err != nil {
			continue // a solid with no triangles has no flats to show
		}
		var shaded massess.RoundPart
		roundFaces(&shaded, piece.Shape, piece.Motion.At(0))
		value.Normals = append(value.Normals, shaded.Normals...)
		space, placed := piece.Motion.At(0), groom.Skin{Faces: skin.Faces}
		for _, p := range skin.Points {
			at := space.Out(p)
			placed.Points = append(placed.Points, at)
			low = maths.V(min(low.X, at.X), min(low.Y, at.Y), min(low.Z, at.Z))
			high = maths.V(max(high.X, at.X), max(high.Y, at.Y), max(high.Z, at.Z))
		}
		value.Skins = append(value.Skins, placed)
	}
	if len(value.Skins) == 0 {
		low, high = value.Room.Min, value.Room.Max
	}
	for _, coat := range item.spec.Groom {
		growth := massess.Growth{Coat: coat}
		for _, skin := range groomed(pieces) {
			roots, err := coat.Roots(skin, maths.YAxis, maths.V(0, 0, -1))
			if err != nil {
				return sassess.PartRef{}, err
			}
			growth.Roots = append(growth.Roots, roots...)
		}
		value.Growth = append(value.Growth, growth)
	}
	return sassess.PartRef{Path: fmt.Sprintf("%s#%d", item.spec.Name, index),
		Bounds: maths.Box{Min: low, Max: high}, Value: value}, nil
}

// loftAxis is the way a shape's sections follow one another: a wing's go out
// along its span and everything else's along Z.
func loftAxis(shape string) maths.Vec {
	if shape == "foil" {
		return maths.XAxis
	}
	return maths.ZAxis
}

// guided is the values of a part that the guides know something about.
func (spec vehiclePartSpec) guided() []massess.SeawornSpec {
	var said []massess.SeawornSpec
	if screw := spec.Screw; screw != nil && spec.Size[0] > 0 {
		said = append(said, massess.SeawornSpec{Family: massess.GuideScrew, Where: "screw",
			Values: map[string]float64{"pitch-ratio": screw.Pitch, "area-ratio": screw.Area,
				"boss-share": spec.Size[1] / spec.Size[0], "blades": float64(spec.Count)}})
	}
	if worn := spec.Worn; worn != nil && worn.Scar != nil {
		said = append(said, massess.SeawornSpec{Family: massess.GuideWorn, Where: "worn.scar",
			Values: map[string]float64{"scar-deep-over-wide": worn.Scar.Deep / worn.Scar.Wide}})
	}
	for i, coat := range spec.Groom {
		said = append(said, massess.SeawornSpec{Family: massess.GuideGroom, Where: fmt.Sprintf("groom[%d]", i),
			Values: map[string]float64{"cover": coat.Cover, "patch": coat.Patch}})
	}
	return said
}

// groomed is the still skin things grow on, as aged joins it.
func groomed(pieces []thing.Thing) []groom.Skin {
	var still groom.Skin
	for _, piece := range pieces {
		if !takesGrowth(piece.Material) {
			continue
		}
		skin, err := groomSkin(piece.Shape)
		if err == nil {
			still = joinedSkin(still, skin, piece.Motion.At(0))
		}
	}
	return []groom.Skin{still}
}
