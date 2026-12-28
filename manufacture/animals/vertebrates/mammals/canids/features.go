package canids

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/muscle"
	"github.com/slayer-engine/manufactory/bioforms/pelage"
	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// mounted is a part that is stiff, and goes where one bone goes.
type mounted struct {
	thing.Thing
	on    string
	right bool
}

// mount is parts on one bone.
func mount(parts []thing.Thing, on string, right bool) []mounted {
	made := make([]mounted, len(parts))
	for i, part := range parts {
		made[i] = mounted{Thing: part, on: on, right: right}
	}
	return made
}

// eyes is both eyes and their lids.
func (flesh *body) eyes(worn coat, fur pelage.Coat, seed uint64) ([]mounted, error) {
	parts := []mounted{}
	for _, right := range muscle.Sides(true) {
		made, err := flesh.eye(right, worn, fur, seed)
		if err != nil {
			return nil, fmt.Errorf("eye: %w", err)
		}
		parts = append(parts, mount(made, flesh.profile.Eye.On, right)...)
	}
	return parts, nil
}

// features is what is not the skin and does not change: the nose, the ears, the
// claws and the whiskers.
func (flesh *body) features(worn coat, fur pelage.Coat, seed uint64) ([]mounted, error) {
	leather := light(flesh.dog.Leather)
	skin, err := flesh.nose.Skin(noseCell)
	if err != nil {
		return nil, fmt.Errorf("nose: %w", err)
	}
	shape, err := skin.Mesh()
	if err != nil {
		return nil, fmt.Errorf("nose: %w", err)
	}
	parts := mount([]thing.Thing{{Shape: shape, Material: &thing.Material{
		Name: "nose", Colour: leather, Texture: pebbled{leather, seed},
		Gloss: .45, Satin: .38, Index: 1.4}}}, flesh.profile.Nose.Flesh[0].On, true)
	for _, right := range muscle.Sides(true) {
		made, err := flesh.ear(right, worn, fur, seed)
		if err != nil {
			return nil, fmt.Errorf("ear: %w", err)
		}
		parts = append(parts, mount(made, flesh.profile.Ears.On, right)...)
	}
	horns, err := flesh.horns(seed)
	if err != nil {
		return nil, err
	}
	return append(parts, horns...), nil
}

// horns is what is of horn: the claws of each foot, and the whiskers.
func (flesh *body) horns(seed uint64) ([]mounted, error) {
	parts := []mounted{}
	add := func(name, on string, right bool, colour place, made *mesh.Mesh) {
		if made != nil {
			parts = append(parts, mount([]thing.Thing{{Shape: made,
				Material: &thing.Material{Name: name, Colour: light(colour),
					Gloss: .35, Satin: .4, Index: 1.54}}}, on, right)...)
		}
	}
	feet, tufts := []string{}, []string{}
	for _, row := range flesh.profile.Claws {
		feet = append(feet, row.On)
	}
	for _, row := range flesh.profile.Whiskers {
		tufts = append(tufts, row.On)
	}
	slices.Sort(feet)
	slices.Sort(tufts)
	for _, on := range slices.Compact(feet) {
		for _, right := range muscle.Sides(true) {
			made, err := flesh.claws(on, right)
			if err != nil {
				return nil, fmt.Errorf("claws: %w", err)
			}
			add("claws", on, right, flesh.dog.Claw, made)
		}
	}
	for _, on := range slices.Compact(tufts) {
		made, err := flesh.whiskers(on, seed)
		if err != nil {
			return nil, fmt.Errorf("whiskers: %w", err)
		}
		add("whiskers", on, true, flesh.dog.Leather, made)
	}
	return parts, nil
}

// pebbled is the leather of a nose, grained in small round scales.
type pebbled struct {
	plain maths.Light
	seed  uint64
}

// At is the leather's colour at p.
func (paint pebbled) At(p maths.Vec) maths.Light {
	const grain = 1 / .0034
	crease := math.Abs(noise.Gradient(paint.seed+9, p.X*grain, p.Y*grain, p.Z*grain))
	return paint.plain.Scale(.55 + 1.1*maths.Smooth(0, .35, crease))
}

// carried is a surface at rest taken where its bone went, its ways out worked
// from its faces.
func carried(rest []maths.Vec, faces [][3]int, moved muscle.Motion) muscle.Skin {
	points := make([]maths.Vec, len(rest))
	for i, p := range rest {
		points[i] = moved.Frame.Apply(p)
	}
	return muscle.Skin{Points: points, Rest: rest, Faces: faces,
		Normals: geometry.UnitNormals(points, faces)}
}

// sided is a point or a way on the side given.
func sided(at maths.Vec, right bool) maths.Vec {
	if right {
		return at
	}
	return muscle.Across(at)
}

// tube gathers a tapering tube along points into corners and faces.
func tube(corners []maths.Vec, faces [][3]int, line []maths.Vec,
	radius func(share float64) float64, around int) ([]maths.Vec, [][3]int) {
	first, last := len(corners), len(line)-1
	for i, at := range line {
		way := line[min(i+1, last)].Sub(line[max(i-1, 0)]).Unit()
		side := way.Cross(maths.V(.31, .2, .93)).Unit()
		up := side.Cross(way)
		wide := radius(float64(i) / float64(last))
		for k := range around {
			angle := 2 * math.Pi * float64(k) / float64(around)
			corners = append(corners, at.Add(side.Scale(wide*math.Cos(angle))).
				Add(up.Scale(wide*math.Sin(angle))))
		}
	}
	for i := range last {
		for k := range around {
			a, b := first+i*around+k, first+i*around+(k+1)%around
			faces = append(faces, [3]int{a, b, a + around}, [3]int{b, b + around, a + around})
		}
	}
	end := first + last*around
	for k := 1; k+1 < around; k++ {
		faces = append(faces, [3]int{first, first + k + 1, first + k},
			[3]int{end, end + k, end + k + 1})
	}
	return corners, faces
}

// closed is corners and faces as a mesh, turned right side out, or nil where
// there are none.
func closed(corners []maths.Vec, faces [][3]int) (*mesh.Mesh, error) {
	if len(faces) == 0 {
		return nil, nil
	}
	if geometry.SignedVolume6(corners, faces) < 0 {
		geometry.ReverseFaces(faces)
	}
	return mesh.New(corners, faces, geometry.AreaNormals(corners, faces), true)
}

// claws are the claws of one foot, or nil if the rows have none on it.
func (flesh *body) claws(on string, right bool) (*mesh.Mesh, error) {
	const steps = 10
	corners, faces := []maths.Vec{}, [][3]int{}
	moved, err := flesh.Stood.On(on, right)
	if err != nil {
		return nil, err
	}
	for _, row := range flesh.profile.Claws {
		if row.On != on {
			continue
		}
		from, to := sided(vec(row.From), right), sided(vec(row.To), right)
		line := []maths.Vec{}
		for i := range steps + 1 {
			t := float64(i) / steps
			at := from.Add(to.Sub(from).Scale(t))
			at.Y += 4 * row.Drop * t * (1 - t)
			line = append(line, moved.Frame.Apply(at))
		}
		corners, faces = tube(corners, faces, line, func(t float64) float64 {
			return row.Radius * math.Max(.12, 1-math.Pow(t, 1.8))
		}, 14)
	}
	return closed(corners, faces)
}

// whiskers are the long single hairs on one bone, or nil if it has none.
func (flesh *body) whiskers(on string, seed uint64) (*mesh.Mesh, error) {
	const bends, root, fall, swept = 8, .00055, .16, .20
	corners, faces := []maths.Vec{}, [][3]int{}
	for number, row := range flesh.profile.Whiskers {
		if row.On != on {
			continue
		}
		for side, right := range muscle.Sides(true) {
			moved, err := flesh.Stood.On(row.On, right)
			if err != nil {
				return nil, err
			}
			for strand := range row.Count {
				draw := func(which int64) float64 {
					return noise.Hash3(seed+71, int64(number*100+strand), which, int64(side)) - .5
				}
				at := vec(row.At).Add(maths.V(draw(1), .7*draw(2), 0).Scale(2 * row.Spread))
				way := vec(row.Toward).Unit().Add(maths.V(draw(3), draw(4), draw(5)).
					Scale(2 * row.Fan)).Unit()
				way = moved.Frame.Direction(sided(way, right))
				start, ok := flesh.Surface(moved.Frame.Apply(sided(at, right)), way)
				if !ok {
					continue
				}
				long := row.Long * (1 + .7*draw(6))
				line := []maths.Vec{}
				for i := range bends + 1 {
					t := float64(i) / bends
					line = append(line, start.Add(way.Scale(long*t)).
						Sub(maths.V(swept, fall, 0).Scale(long*t*t)))
				}
				corners, faces = tube(corners, faces, line, func(t float64) float64 {
					return root * (1 - .85*t)
				}, 5)
			}
		}
	}
	return closed(corners, faces)
}
