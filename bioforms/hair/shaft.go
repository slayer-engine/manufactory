package hair

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

type fibres struct {
	points, paint, normals []maths.Vec
	faces                  [][3]int
	optical                *mesh.FibreField
	sleek                  float64
	// tones are the faces' own, when the strands have more than one.
	tones []int
	// round is how the strand being added goes past what is in its way, if anything
	// is.
	round Round
}

// Round is where a strand that was going from one place to another goes instead,
// with so much room left for it.
type Round = func(from, to maths.Vec, room float64) maths.Vec

// Obstacle is something that hair lies over or hangs beside. Strand is how one strand
// goes past it, known by where it grows on the skin at rest, and whether that strand
// is there at all.
type Obstacle interface {
	Strand(root maths.Vec) (Round, bool)
}

// pastRoom is the least room, in metres, between a strand's middle and what it
// lies over, beside the strand's own thickness.
const pastRoom = .00008

// shine is the way a strand's side shades: its own way out leaned toward the
// skin's, and still square to the strand.
func (cloth *fibres) shine(own, skin, tangent maths.Vec) maths.Vec {
	if cloth.sleek == 0 {
		return own
	}
	leaned := own.Scale(1 - cloth.sleek).Add(skin.Scale(cloth.sleek))
	leaned = leaned.Sub(tangent.Scale(leaned.Dot(tangent)))
	if leaned.Len() < leastVector { // the strand stands straight up
		return own
	}
	return leaned.Unit()
}

// at builds the growth group’s posed strands on the supplied skin: one thing,
// or one for each tone that any of them has. Several goroutines grow them, each
// a run of the roots. How many does not show: the strands stand in the order of
// their roots. None is thinner than least.
func (group *growth) at(points, normals []maths.Vec, faces [][3]int, skin *mesh.Mesh,
	past Obstacle, least float64,
) ([]thing.Thing, error) {
	held := group.heldPaths(points, normals, faces, skin)
	hands := min(max(1, runtime.GOMAXPROCS(0)/2), len(group.roots))
	runs := make([]fibres, hands)
	var work sync.WaitGroup
	for hand := range hands {
		from := hand * len(group.roots) / hands
		to := (hand + 1) * len(group.roots) / hands
		work.Go(func() {
			runs[hand] = group.strands(group.roots[from:to], held[from:to],
				points, normals, faces, skin, past, least)
		})
	}
	work.Wait()
	cloth := joined(runs)
	if len(group.tones) == 0 {
		return cloth.thing(nil, &group.material)
	}
	var made []thing.Thing
	for i := range group.tones {
		var err error
		if made, err = cloth.ofTone(i).thing(made, &group.tones[i]); err != nil {
			return nil, err
		}
	}
	return made, nil
}

// thing adds the cloth to some things, in one material. A tone that no strand
// has is no thing.
func (cloth fibres) thing(made []thing.Thing, material *thing.Material) ([]thing.Thing, error) {
	if len(cloth.faces) == 0 {
		return made, nil
	}
	shape, err := cloth.mesh()
	if err != nil {
		return nil, fmt.Errorf("hair %q: %w", material.Name, err)
	}
	return append(made, thing.Thing{Shape: shape, Material: material,
		Motion: thing.Still(maths.Local())}), nil
}

// joined is runs of strands as one, in their order.
func joined(runs []fibres) fibres {
	points, faces := 0, 0
	for _, run := range runs {
		points += len(run.points)
		faces += len(run.faces)
	}
	made := fibres{points: make([]maths.Vec, 0, points),
		paint: make([]maths.Vec, 0, points), normals: make([]maths.Vec, 0, points),
		faces: make([][3]int, 0, faces)}
	for _, run := range runs {
		corner, face := len(made.points), len(made.faces)
		made.points = append(made.points, run.points...)
		made.paint = append(made.paint, run.paint...)
		made.normals = append(made.normals, run.normals...)
		made.tones = append(made.tones, run.tones...)
		for _, each := range run.faces {
			made.faces = append(made.faces,
				[3]int{corner + each[0], corner + each[1], corner + each[2]})
		}
		if run.optical == nil {
			continue
		}
		if made.optical == nil {
			made.optical = new(mesh.FibreField)
		}
		made.optical.Centres = append(made.optical.Centres, run.optical.Centres...)
		made.optical.Tangents = append(made.optical.Tangents, run.optical.Tangents...)
		for _, end := range run.optical.FaceEnds {
			made.optical.FaceEnds = append(made.optical.FaceEnds, face+end)
		}
	}
	return made
}

// strands builds a run of the group's strands on the posed skin, each along the
// path held for it, if there is one, and none thinner than least.
func (group *growth) strands(roots []follicle, held [][]maths.Vec,
	points, normals []maths.Vec, faces [][3]int, skin *mesh.Mesh, past Obstacle,
	least float64,
) fibres {
	cloth := fibres{sleek: group.sleek}
	if group.material.Fibre != nil {
		cloth.optical = new(mesh.FibreField)
	}
	var samples [64]maths.Vec
	for i, root := range roots {
		if past != nil {
			grown := false
			if cloth.round, grown = past.Strand(root.paint); !grown {
				continue
			}
		}
		root.strand = root.atLeast(least)
		face := faces[root.face]
		basis := edges(points, face)
		posed := locate(points, normals, root.face, face, root.weights, basis)
		direction := basis.flow(root.flow)
		direction = direction.Sub(posed.Normal.Scale(direction.Dot(posed.Normal)))
		if direction.Len() < leastVector || !finite(direction.Len()) {
			direction = posed.Normal.Cross(basis.area().Cross(basis.first)).Unit()
		}
		along := direction.Unit()
		frame := shaftFrame{along, posed.Normal, posed.Normal.Cross(along).Unit()}
		adjust := root.strand.pinOffsets(posed.Point, frame, points, normals)
		path, gap := group.path(root, held[i], samples[:], points, normals)
		cloth.add(root, posed.Point, frame, group.segments, group.sides, skin, gap, adjust, path)
		if cloth.optical != nil {
			cloth.optical.FaceEnds = append(cloth.optical.FaceEnds, len(cloth.faces))
		}
		if len(group.tones) > 0 {
			cloth.tinted(root.strand.Tint, group.segments, group.sides)
		}
	}
	return cloth
}

// mesh selects the mesh representation for strands with or without optical tangents.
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
func (cloth *fibres) add(root follicle, origin maths.Vec, frame shaftFrame,
	steps, sides int, skin *mesh.Mesh, gap float64, adjust guideOffsets, path []maths.Vec,
) {
	start := len(cloth.points)
	site := root.paint
	strand := root.strand
	centre := origin
	lastTangent := strand.heading(0, frame.along, frame.side, frame.up)
	radial := frame.side
	guided := strand.Guide.active()
	followsCourse := len(path) != 0
	tracksSkin := gap > 0 || strand.SkinFollow > 0
	guideEnd := strand.GuideEnd
	if guideEnd == 0 {
		guideEnd = 1
	}
	if guided {
		lead := frame.out(strand.Guide.Lead)
		lastTangent = lead.Unit()
		if adjust.lead != (maths.Vec{}) {
			pinned := lead.Add(adjust.lead.Scale(1 / strand.Length)).Unit()
			if pinned != (maths.Vec{}) {
				lastTangent = pinned
				if axis := frame.up.Cross(pinned).Unit(); axis != (maths.Vec{}) {
					radial = axis
				}
			}
		}
	}
	if followsCourse {
		direction := path[0].Sub(origin).Unit()
		if direction != (maths.Vec{}) {
			lastTangent = direction
			if axis := frame.up.Cross(direction).Unit(); axis != (maths.Vec{}) {
				radial = axis
			}
		}
	}
	cloth.vertex(centre, site, cloth.shine(lastTangent.Neg(), frame.up, lastTangent),
		centre, lastTangent)
	for step := 1; step <= steps; step++ {
		t := float64(step) / float64(steps)
		middle := (float64(step) - .5) / float64(steps)
		tangent := strand.heading(middle, frame.along, frame.side, frame.up)
		next := centre.Add(tangent.Scale(strand.Length / float64(steps)))
		progress := t * guideEnd
		if followsCourse {
			next = path[step-1]
		} else if guided {
			next = origin.Add(frame.out(strand.Guide.point(progress)).Scale(strand.Length))
			if adjust != (guideOffsets{}) {
				next = next.Add(adjust.at(progress))
			}
		}
		if tracksSkin {
			lift := next.Sub(origin).Dot(frame.up)
			next = fitSkin(skin, next, max(gap, strand.Radius), lift, strand.SkinFollow*strand.Guide.retaining(progress))
		}
		if cloth.round != nil {
			next = cloth.round(centre, next, strand.Radius+pastRoom)
		}
		if guided || followsCourse || tracksSkin || cloth.round != nil {
			if travel := next.Sub(centre).Unit(); travel != (maths.Vec{}) {
				tangent = travel
			}
		}
		centre = next
		if step == steps {
			tip := cloth.vertex(centre, site, cloth.shine(tangent, frame.up, tangent),
				centre, tangent)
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
		radius := strand.Radius * strand.Taper.scale(t)
		row := len(cloth.points)
		for k := range sides {
			angle := 2 * math.Pi * float64(k) / float64(sides)
			n := radial.Scale(math.Cos(angle)).Add(binormal.Scale(math.Sin(angle)))
			cloth.vertex(centre.Add(n.Scale(radius)), site,
				cloth.shine(n, frame.up, tangent), centre, tangent)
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

// vertex appends a shaft vertex with its rest and optical data where available.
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
