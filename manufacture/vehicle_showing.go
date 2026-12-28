package manufacture

import (
	"context"
	"fmt"
	"math"
	"slices"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	sassess "github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// ringSides is how many sides the filled hollow of a duct is given.
const ringSides = 32

// VehicleStations is the station table of a vehicle or boat, measured
// from what is built. A boat made in code has its matters for parts.
func VehicleStations(row Kind) (massess.StationTable, error) {
	refs, err := showingRefs(row, nil)
	if err == nil && len(refs) == 0 {
		refs, err = madeSolids(row)
	}
	if err != nil {
		return massess.StationTable{}, err
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		return massess.StationTable{}, err
	}
	table := massess.Stations(subject)
	table.Notes, err = sailNotes(row)
	return table, err
}

// showingFindings runs the buried, floating and fitment checks over a vehicle
// file's parts. A boat made in code has no parts to name.
func showingFindings(ctx context.Context, row Kind,
	kept drawings) ([]sassess.Finding, error) {
	refs, err := showingRefs(row, kept)
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	subject, err := massess.SubjectFromParts(row.name, refs)
	if err != nil {
		return nil, err
	}
	var found []sassess.Finding
	for _, build := range []func() (sassess.Criterion, error){
		massess.ShowingCriterion, massess.FitmentCriterion,
		massess.SailCriterion} {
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

// showingRefs are a vehicle file's parts as solids, its truck chassis
// among them as one. A part already drawn is not drawn again.
func showingRefs(row Kind, kept drawings) ([]sassess.PartRef, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return nil, err
	}
	var refs []sassess.PartRef
	for index, item := range profile.parts {
		value, err := profile.solidPart(item, kept[index])
		if err != nil {
			return nil, fmt.Errorf("part %q: %w", item.spec.Name, err)
		}
		refs = appendSolid(refs,
			fmt.Sprintf("%s#%d", item.spec.Name, index), value)
	}
	if profile.baseTruck == nil {
		return refs, nil
	}
	base, err := profile.baseTruck.detailed(Sow(1), profile.model, false)
	if err != nil {
		return nil, err
	}
	things, err := base.things(maths.Local())
	if err != nil {
		return nil, err
	}
	var chassis massess.SolidPart
	solidPieces(&chassis, things)
	return appendSolid(refs, "chassis", chassis), nil
}

// solidPart is one part as a solid: drawn whole, without its plates, so
// that a panelled hull is closed. drawn is its pieces, if it has been.
func (row vehicleProfile) solidPart(item vehiclePart,
	drawn []thing.Thing) (massess.SolidPart, error) {
	value := massess.SolidPart{
		Glass:   item.glazed(),
		Meant:   item.spec.Shape == "stock",
		Curved:  curvedShape(item.spec.Shape),
		Cockpit: item.spec.Shape == "tub",
		Open: slices.Concat(item.openings(), item.hole.openings(),
			item.cutRooms()),
		Foil:   item.foilEdges(),
		Filled: item.filled(),
	}
	var err error
	if value.Cloth, err = item.clothed(); err != nil {
		return value, err
	}
	if drawn == nil {
		drawn, err = row.solidThings(item)
	}
	if err != nil {
		return value, err
	}
	solidPieces(&value, drawn)
	return value, nil
}

// curvedShape is whether a shape is a skin that a flat thing does not fit.
func curvedShape(shape string) bool {
	switch shape {
	case "body", "foil", "plated-hull", "duct", "duct-loft", "turned":
		return true
	}
	return isWarpShape(shape)
}

// solidThings are a part's pieces, placed.
func (row vehicleProfile) solidThings(item vehiclePart) (
	[]thing.Thing, error) {
	if item.spec.Shape == "stock" {
		made, err := MakeWithComplexity(item.stock, item.spec.sown(), "quick")
		if err != nil {
			return nil, err
		}
		return made.things(item.frame)
	}
	// whole, so that there is an inside to be in
	item.spec.Panels, item.hole, item.spec.Openings = nil, nil, nil
	return row.drawn(item)
}

// solidPieces adds pieces to a solid: their triangles where they have
// them, and otherwise the shape itself, to be asked its distance.
func solidPieces(value *massess.SolidPart, pieces []thing.Thing) {
	for _, piece := range pieces {
		space := piece.Motion.At(0)
		switch piece.Shape.(type) {
		case *mesh.Mesh, *shape.Mesh, *shape.MeshGroup:
			var faces massess.RoundPart
			roundFaces(&faces, piece.Shape, space)
			value.Faces = append(value.Faces, faces.Faces...)
		default:
			value.Fields = append(value.Fields,
				massess.Field{Shape: piece.Shape, At: space})
		}
	}
}

// appendSolid adds a solid that has anything to it, with its box.
func appendSolid(refs []sassess.PartRef, path string,
	value massess.SolidPart) []sassess.PartRef {
	var box maths.Box
	first := true
	grown := func(more maths.Box) {
		if first {
			box, first = more, false
		}
		box = enclosing(box, more)
	}
	for _, face := range value.Faces {
		for _, p := range face {
			grown(maths.NewBox(p, p))
		}
	}
	for _, field := range value.Fields {
		grown(transformed(field.Shape.Bounds(), field.At))
	}
	if first {
		return refs
	}
	return append(refs, sassess.PartRef{Path: path, Bounds: box,
		Value: value})
}

// madeSolids are a made thing's matters as solids.
func madeSolids(row Kind) ([]sassess.PartRef, error) {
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
		var value massess.SolidPart
		solidPieces(&value, []thing.Thing{one})
		name := fmt.Sprintf("matter-%d", i)
		if one.Material != nil {
			name = fmt.Sprintf("%s#%d", one.Material.Name, i)
		}
		refs = appendSolid(refs, name, value)
	}
	return refs, nil
}

// glazed is whether a part is made of glass, of any sort.
func (item vehiclePart) glazed() bool {
	return item.finish == showcaseGlass || item.finish == showcaseClearGlass ||
		item.finish == showcaseCoatedGlass || item.finish == showcaseWater ||
		item.finish == showcaseScreenGlass || item.finish == showcaseWatchGlass
}

// openings is where a body with a fit-opening lets the eye in: over its
// upper half, between the two stations.
func (item vehiclePart) openings() []maths.Box {
	opening := item.spec.FitOpening
	if opening == nil {
		return nil
	}
	rows := item.spec.Sections[opening[0] : opening[1]+1]
	wide, mid, deck := 0.0, math.MaxFloat64, -math.MaxFloat64
	for _, s := range rows {
		wide = max(wide, s[1])
		mid = min(mid, (s[2]+s[3])/2)
		deck = max(deck, s[3])
	}
	local := maths.NewBox(maths.V(-wide, mid, rows[0][0]),
		maths.V(wide, deck+wide, rows[len(rows)-1][0]))
	return []maths.Box{transformed(local, item.frame)}
}

// foilEdges are the ends of a foil: its root, the section nearest its
// centreline, and its tip, the one farthest out.
func (item vehiclePart) foilEdges() *massess.FoilEdges {
	if item.spec.Shape != "foil" {
		return nil
	}
	root, tip := item.spec.Sections[0], item.spec.Sections[0]
	for _, s := range item.spec.Sections {
		if math.Abs(s[0]) < math.Abs(root[0]) {
			root = s
		}
		if math.Abs(s[0]) > math.Abs(tip[0]) {
			tip = s
		}
	}
	end := func(s []float64) [2]maths.Vec {
		x := s[0] * item.hand
		if item.spec.lifting() {
			frame := foilFrame(x, s[1:]).Within(item.frame)
			return [2]maths.Vec{frame.Out(maths.V(0, 0, -s[3]/4)), frame.Out(maths.V(0, 0, 3*s[3]/4))}
		}
		return [2]maths.Vec{item.frame.Out(maths.V(x, s[1], s[2])),
			item.frame.Out(maths.V(x, s[1], s[2]+s[3]))}
	}
	return &massess.FoilEdges{Root: end(root), Tip: end(tip)}
}

// filled is a duct's hollow filled in, and nil for any other shape.
func (item vehiclePart) filled() [][3]maths.Vec {
	var rings [][]maths.Vec
	switch item.spec.Shape {
	case "duct":
		radius, half := item.spec.Size[0], item.spec.Size[2]/2
		for _, z := range []float64{-half, half} {
			ring := make([]maths.Vec, ringSides)
			for i := range ring {
				sine, cosine := math.Sincos(fullTurn * float64(i) / ringSides)
				ring[i] = maths.V(radius*cosine, radius*sine, z)
			}
			rings = append(rings, ring)
		}
	case "duct-loft":
		loft := item.duct
		if item.hand < 0 {
			loft = loft.mirrored()
		}
		for _, section := range loft.sections {
			rings = append(rings, section.ring(0))
		}
	default:
		return nil
	}
	return item.capped(rings)
}

// capped is rings joined into a closed skin, placed with the part.
func (item vehiclePart) capped(rings [][]maths.Vec) [][3]maths.Vec {
	var skin surface
	for k := 1; k < len(rings); k++ {
		from, to := rings[k-1], rings[k]
		for i := range from {
			next := (i + 1) % len(from)
			skin = geometry.Quad(skin, from[i], from[next], to[next], to[i])
		}
	}
	first, last := rings[0], rings[len(rings)-1]
	near, far := geometry.Middle(first), geometry.Middle(last)
	for i := range first {
		next := (i + 1) % len(first)
		skin = append(skin, face{near, first[next], first[i]},
			face{far, last[i], last[next]})
	}
	var placed [][3]maths.Vec
	for _, one := range outwardMechanismSkin(skin) {
		placed = append(placed, [3]maths.Vec{item.frame.Out(one[0]),
			item.frame.Out(one[1]), item.frame.Out(one[2])})
	}
	return placed
}
