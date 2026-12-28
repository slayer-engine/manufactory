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

// VehicleLooks are a vehicle file's parts as the checks that look at it from
// outside read them: with their openings cut, which are glossy, which are
// only laid on another, and the lines a body's skin runs through.
func VehicleLooks(row Kind) ([]sassess.PartRef, error) {
	var refs []sassess.PartRef
	err := eachLook(row, func(ref sassess.PartRef) { refs = append(refs, ref) })
	if err != nil {
		return nil, err
	}
	return refs, nil
}

// eachLook gives the parts of VehicleLooks one at a time.
func eachLook(row Kind, give func(sassess.PartRef)) error {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return err
	}
	finishes := vehicleFinishes(profile.paint, profile.trim)
	for index, item := range profile.parts {
		if item.spec.Shape == "stock" {
			continue
		}
		pieces, err := profile.drawn(item)
		if err != nil {
			return fmt.Errorf("part %q: %w", item.spec.Name, err)
		}
		colour := finishes[item.finish].Colour
		if c := item.spec.Colour; c != nil {
			colour = maths.RGB(c[0], c[1], c[2])
		}
		value := massess.LookPart{
			Finish: item.spec.Finish,
			Glossy: item.finish == showcaseLacquer,
			Mark:   item.spec.Shape == "trace",
			Whole:  item.spec.Shape == "trace" || len(item.spec.Rails) > 0,
			Clear:  item.glazed(),
			Bright: colour.Luminance(),
			Tint:   huesOf(colour),
			Wide:   item.wide(),
			Lines:  item.lines(),
			Deck:   item.rows(railQuarter),
			Keel:   item.rows(3 * railQuarter),
		}
		var box maths.Box
		for i, piece := range pieces {
			lookPiece(&value, piece)
			own := transformed(piece.Shape.Bounds(), piece.Motion.At(0))
			if i == 0 {
				box = own
			}
			box = enclosing(box, own)
		}
		give(sassess.PartRef{Bounds: box, Value: value,
			Path: fmt.Sprintf("%s#%d", item.spec.Name, index)})
	}
	return nil
}

// lookPiece adds a piece to a look's part: triangles with their normals, or
// the solid itself.
func lookPiece(value *massess.LookPart, piece thing.Thing) {
	space := piece.Motion.At(0)
	switch piece.Shape.(type) {
	case *mesh.Mesh, *shape.Mesh, *shape.MeshGroup:
		var faces massess.RoundPart
		roundFaces(&faces, piece.Shape, space)
		value.Faces = append(value.Faces, faces.Faces...)
		value.Normals = append(value.Normals, faces.Normals...)
	default:
		value.Fields = append(value.Fields,
			massess.Field{Shape: piece.Shape, At: space})
	}
}

// lines are a rail body's rails, where they stand.
func (item vehiclePart) lines() []massess.SkinLine {
	var made []massess.SkinLine
	for _, rail := range item.spec.Rails {
		line := massess.SkinLine{Name: rail.Name, Edge: rail.Edge}
		for _, p := range rail.Points {
			line.Points = append(line.Points,
				item.frame.Out(maths.V(p[1]*item.hand, p[2], p[0])))
		}
		made = append(made, line)
	}
	return made
}

// rows are a rail body's skin out to its widest, where it stands: from the
// middle of the top, which is a quarter of the way round a ring, or from the
// middle of the belly, which is three.
func (item vehiclePart) rows(middle int) [][]maths.Vec {
	if len(item.spec.Rails) == 0 {
		return nil
	}
	var made [][]maths.Vec
	for _, ring := range item.spec.skin().rings {
		var row []maths.Vec
		way := 1
		if middle == railQuarter {
			way = -1 // back to the start of the ring, which is the widest
		}
		for i := range railQuarter + 1 {
			p := ring[(middle+way*i)%len(ring)]
			row = append(row, item.frame.Out(maths.V(p.X*item.hand, p.Y, p.Z)))
		}
		made = append(made, row)
	}
	return made
}

// wide is how wide a line laid on a body is, or nought for what is no line.
func (item vehiclePart) wide() float64 {
	if item.spec.Trace == nil || len(item.spec.Trace.Line) == 0 {
		return 0
	}
	return item.spec.Trace.Wide
}

// huesOf is what part of a colour is red, green and blue.
func huesOf(colour maths.Light) maths.Vec {
	all := colour.R + colour.G + colour.B
	if all == 0 {
		return maths.Vec{}
	}
	return maths.V(colour.R/all, colour.G/all, colour.B/all)
}
