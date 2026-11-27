package hair

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

type fibres struct {
	points, paint, normals []maths.Vec
	faces                  [][3]int
	optical                *mesh.FibreField
}

func (group growth) at(points, normals []maths.Vec, faces [][3]int, skin *mesh.Mesh) (thing.Thing, error) {
	var cloth fibres
	if group.material.Fibre != nil {
		cloth.optical = new(mesh.FibreField)
	}
	for _, root := range group.roots {
		face := faces[root.face]
		basis := edges(points, face)
		posed := locate(points, normals, root.face, face, root.weights, basis)
		direction := basis.flow(root.flow)
		direction = direction.Sub(posed.Normal.Scale(direction.Dot(posed.Normal)))
		if direction.Len() < leastVector || !finite(direction.Len()) {
			direction = posed.Normal.Cross(basis.area().Cross(basis.first)).Unit()
		}
		cloth.add(root, posed, direction.Unit(), group.segments, group.sides, skin, group.skinGap)
		if cloth.optical != nil {
			cloth.optical.FaceEnds = append(cloth.optical.FaceEnds, len(cloth.faces))
		}
	}
	made, err := cloth.mesh()
	if err != nil {
		return thing.Thing{}, fmt.Errorf("hair %q: %w", group.material.Name, err)
	}
	return thing.Thing{Shape: made, Material: &group.material, Motion: thing.Still(maths.Local())}, nil
}

func (cloth fibres) mesh() (*mesh.Mesh, error) {
	if cloth.optical != nil {
		return mesh.NewWithFibres(cloth.points, cloth.paint, cloth.faces, cloth.normals, *cloth.optical)
	}
	return mesh.NewWithRestPoints(cloth.points, cloth.paint, cloth.faces, cloth.normals, true)
}

// heading gives the unit tangent along an authored shaft in its posed
// start frame. Sampling at step midpoints keeps the polygonal path length
// independent of how much the strand turns.
func (strand Strand) heading(t float64, along, side, normal maths.Vec) maths.Vec {
	angle := strand.Sweep*t + strand.Wave*math.Sin(2*math.Pi*t)
	lift := strand.RootLift + (strand.TipLift-strand.RootLift)*maths.Smooth(0, 1, t)
	return along.Scale(math.Cos(angle) * math.Cos(lift)).
		Add(side.Scale(math.Sin(angle) * math.Cos(lift))).
		Add(normal.Scale(math.Sin(lift)))
}

// add grows a capped, tapered shaft from a vertex on the skin. Intermediate
// cross sections follow a transported frame, avoiding a flip when the shaft
// approaches the skin normal.
func (cloth *fibres) add(root follicle, posed Site, flow maths.Vec, steps, sides int, skin *mesh.Mesh, gap float64) {
	start := len(cloth.points)
	site := root.paint
	normal := posed.Normal
	strand := root.strand
	along := flow
	side := normal.Cross(along).Unit()
	centre := posed.Point
	lastTangent := strand.heading(0, along, side, normal)
	frame := shaftFrame{along, normal, side}
	guided := strand.Guide.active()
	tracksSkin := gap > 0 || strand.SkinFollow > 0
	if guided {
		lastTangent = frame.out(strand.Guide.Lead).Unit()
	}
	cloth.vertex(centre, site, lastTangent.Neg(), centre, lastTangent)
	radial := side
	for step := 1; step <= steps; step++ {
		t := float64(step) / float64(steps)
		middle := (float64(step) - .5) / float64(steps)
		tangent := strand.heading(middle, along, side, normal)
		next := centre.Add(tangent.Scale(strand.Length / float64(steps)))
		if guided {
			next = posed.Point.Add(frame.out(strand.Guide.point(t)).Scale(strand.Length))
		}
		if tracksSkin {
			lift := next.Sub(posed.Point).Dot(normal)
			next = fitSkin(skin, next, max(gap, strand.Radius), lift, strand.SkinFollow*strand.Guide.retaining(t))
		}
		if guided || tracksSkin {
			if travel := next.Sub(centre).Unit(); travel != (maths.Vec{}) {
				tangent = travel
			}
		}
		centre = next
		if step == steps {
			tip := cloth.vertex(centre, site, tangent, centre, tangent)
			last := tip - sides
			for k := range sides {
				next := (k + 1) % sides
				cloth.faces = append(cloth.faces, [3]int{last + k, last + next, tip})
			}
			break
		}
		radial = transport(radial, lastTangent, tangent)
		lastTangent = tangent
		binormal := tangent.Cross(radial).Unit()
		radius := strand.Radius * (1 - .95*maths.Smooth(.4, 1, t))
		row := len(cloth.points)
		for k := range sides {
			angle := 2 * math.Pi * float64(k) / float64(sides)
			n := radial.Scale(math.Cos(angle)).Add(binormal.Scale(math.Sin(angle)))
			cloth.vertex(centre.Add(n.Scale(radius)), site, n, centre, tangent)
			next := (k + 1) % sides
			if step == 1 {
				cloth.faces = append(cloth.faces, [3]int{start, row + next, row + k})
				continue
			}
			last := row - sides
			cloth.faces = append(cloth.faces, [3]int{last + k, last + next, row + k},
				[3]int{last + next, row + next, row + k})
		}
	}
}

// fitSkin blends the lift of a ring centre against the nearest oriented
// face while leaving the follicle on its original skin triangle.
func fitSkin(skin *mesh.Mesh, point maths.Vec, gap, lift, follow float64) maths.Vec {
	meet, ok := skin.SurfaceNear(point)
	if !ok {
		return point
	}
	above := point.Sub(meet.Point).Dot(meet.Normal)
	wanted := max(gap, above+follow*(lift-above))
	return point.Add(meet.Normal.Scale(wanted - above))
}

// transport uses the shortest turn from one shaft tangent to the next.
func transport(axis, previous, tangent maths.Vec) maths.Vec {
	turn := previous.Cross(tangent)
	amount := turn.Len()
	if amount < leastVector {
		return axis
	}
	rotation := maths.Rotation(turn.Scale(1/amount), math.Atan2(amount, previous.Dot(tangent)))
	return rotation.Out(axis)
}

func (cloth *fibres) vertex(point, rest, normal, centre, tangent maths.Vec) int {
	index := len(cloth.points)
	cloth.points = append(cloth.points, point)
	cloth.paint = append(cloth.paint, rest)
	cloth.normals = append(cloth.normals, normal)
	if cloth.optical != nil {
		cloth.optical.Centres = append(cloth.optical.Centres, centre)
		cloth.optical.Tangents = append(cloth.optical.Tangents, tangent)
	}
	return index
}
