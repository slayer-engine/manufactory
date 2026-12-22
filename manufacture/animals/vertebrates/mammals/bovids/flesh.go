package bovids

import (
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// muscle is one row of flesh in its posed place: an egg drawn out along a
// line, as tall and as wide at each end as the row says.
type muscle struct {
	from, along, up, side maths.Vec
	long                  float64
	start, end            [2]float64
	over                  float64
	middle                maths.Vec
	reach                 float64
	moved                 motion
}

// muscleOf is a row carried by its bone, on the side given.
func muscleOf(row fleshRow, moved motion, right bool) muscle {
	from, to := vec(row.From), vec(row.To)
	if row.Paired && !right {
		from, to = across(from), across(to)
	}
	from, to = moved.frame.Apply(from), moved.frame.Apply(to)
	along := to.Sub(from)
	made := muscle{from: from, along: along.Unit(), long: along.Len(),
		start: row.Start, end: row.End, over: row.Over, moved: moved}
	side := moved.z.Sub(made.along.Scale(moved.z.Dot(made.along)))
	made.side = side.Unit()
	made.up = made.side.Cross(made.along)
	made.middle = from.Add(to).Scale(.5)
	made.reach = made.long/2 + max(row.Start[0], row.Start[1], row.End[0],
		row.End[1])
	return made
}

// distance is about how far p is outside the muscle, less than nought
// inside. It is nought exactly on the skin of the egg.
func (one muscle) distance(p maths.Vec) float64 {
	q := p.Sub(one.from)
	run := q.Dot(one.along)
	share := math.Max(0, math.Min(1, run/one.long))
	tall := one.start[0] + (one.end[0]-one.start[0])*share
	wide := one.start[1] + (one.end[1]-one.start[1])*share
	cap := (tall + wide) / 2
	a, b, c := (run-share*one.long)/cap, q.Dot(one.up)/tall, q.Dot(one.side)/wide
	k := math.Sqrt(a*a + b*b + c*c)
	if k < 1e-9 {
		return -math.Min(tall, wide)
	}
	a, b, c = a/cap, b/tall, c/wide
	return k * (k - 1) / math.Sqrt(a*a+b*b+c*c)
}

// hollow is a groove pressed into the skin.
type hollow struct {
	from, to   maths.Vec
	size, over float64
}

// distance is how far p is outside the groove, less than nought inside.
func (one hollow) distance(p maths.Vec) float64 {
	line := one.to.Sub(one.from)
	share := math.Max(0, math.Min(1, p.Sub(one.from).Dot(line)/line.Dot(line)))
	return p.Sub(one.from.Add(line.Scale(share))).Len() - one.size
}

// body is an animal's flesh in a pose.
type body struct {
	profile Profile
	stood   *stance
	muscles []muscle
	rows    []int // where each row of flesh begins in muscles
	hollows []hollow
	// where the eyes, horns and ears stand, the right and then the left,
	// and where each row of hair does.
	eyes, horns, ears [2]motion
	hairs             []motion
}

// sides is the sides a row is made on: the right alone, or both.
func sides(paired bool) []bool {
	if paired {
		return []bool{true, false}
	}
	return []bool{true}
}

// bodyOf lays a row's flesh on its bones in the pose named.
func bodyOf(profile Profile, pose string) (*body, error) {
	stood, err := profile.stand(pose)
	if err != nil {
		return nil, err
	}
	made := &body{profile: profile, stood: stood}
	for at, row := range profile.Flesh {
		made.rows = append(made.rows, len(made.muscles))
		for _, right := range sides(row.Paired) {
			moved, err := stood.on(row.On, right)
			if err != nil {
				return nil, fmt.Errorf("flesh %d: %w", at, err)
			}
			made.muscles = append(made.muscles, muscleOf(row, moved, right))
		}
	}
	for at, row := range profile.Hollows {
		for _, right := range sides(row.Paired) {
			moved, err := stood.on(row.On, right)
			if err != nil {
				return nil, fmt.Errorf("hollow %d: %w", at, err)
			}
			from, to := vec(row.From), vec(row.To)
			if !right {
				from, to = across(from), across(to)
			}
			made.hollows = append(made.hollows, hollow{
				from: moved.frame.Apply(from), to: moved.frame.Apply(to),
				size: row.Size, over: row.Over})
		}
	}
	return made, made.mount()
}

// mount finds the bones that what grows on the skin is carried by.
func (flesh *body) mount() error {
	profile := flesh.profile
	for _, one := range []struct {
		what, on string
		into     *[2]motion
	}{{"eye", profile.Eye.On, &flesh.eyes}, {"horns", profile.Horns.On, &flesh.horns},
		{"ears", profile.Ears.On, &flesh.ears}} {
		for at, right := range sides(true) {
			moved, err := flesh.stood.on(one.on, right)
			if err != nil {
				return fmt.Errorf("%s: %w", one.what, err)
			}
			one.into[at] = moved
		}
	}
	for _, row := range profile.Hair {
		moved, err := flesh.stood.on(row.On, true)
		if err != nil {
			return fmt.Errorf("%s: %w", row.Name, err)
		}
		flesh.hairs = append(flesh.hairs, moved)
	}
	return nil
}

// far is a distance no muscle is at.
const far = 10.

// field is about how far p is outside the skin. A pair of muscles melt
// into each other first and then into the rest, so that neither side of
// the animal comes before the other.
func (flesh *body) field(p maths.Vec) float64 {
	out := far
	for at, first := range flesh.rows {
		end := len(flesh.muscles)
		if at+1 < len(flesh.rows) {
			end = flesh.rows[at+1]
		}
		pair := far
		for i := first; i < end; i++ {
			one := &flesh.muscles[i]
			// one too far off to melt into the skin here is passed by.
			if p.Sub(one.middle).Len()-one.reach <= math.Min(out, far/2)+one.over {
				pair = geometry.SmoothMin(pair, one.distance(p), one.over)
			}
		}
		out = geometry.SmoothMin(out, pair, flesh.muscles[first].over)
	}
	for _, one := range flesh.hollows {
		out = -geometry.SmoothMin(-out, one.distance(p), one.over)
	}
	return math.Max(out, -p.Y) // the feet are flat on the ground
}

// slope is the way the skin faces at p.
func (flesh *body) slope(p maths.Vec) maths.Vec {
	const step = .0015
	x, y, z := maths.V(step, 0, 0), maths.V(0, step, 0), maths.V(0, 0, step)
	return maths.V(flesh.field(p.Add(x))-flesh.field(p.Sub(x)),
		flesh.field(p.Add(y))-flesh.field(p.Sub(y)),
		flesh.field(p.Add(z))-flesh.field(p.Sub(z))).Unit()
}

// rest is where a point of the posed skin was before the pose: each near
// muscle says where, and the nearer say it louder.
func (flesh *body) rest(p maths.Vec) maths.Vec {
	const near = .018
	sum, whole := maths.Vec{}, 0.
	least := far
	for i := range flesh.muscles {
		least = math.Min(least, flesh.muscles[i].distance(p))
	}
	for i := range flesh.muscles {
		one := &flesh.muscles[i]
		weight := math.Exp((least - one.distance(p)) / near)
		if weight < 1e-5 {
			continue
		}
		sum = sum.Add(one.moved.back(p).Scale(weight))
		whole += weight
	}
	return sum.Scale(1 / whole)
}

// the box geometry.FieldMeshGrid meshes, from its middle.
var meshBox = maths.V(1.9, .75, 1)

// box is a box that holds the flesh, with room for a cell round it.
func (flesh *body) box() (middle, half maths.Vec) {
	low, high := maths.V(far, far, far), maths.V(-far, -far, -far)
	for _, one := range flesh.muscles {
		room := one.reach + .02
		low = maths.V(math.Min(low.X, one.middle.X-room),
			-.02, math.Min(low.Z, one.middle.Z-room))
		high = maths.V(math.Max(high.X, one.middle.X+room),
			math.Max(high.Y, one.middle.Y+room), math.Max(high.Z, one.middle.Z+room))
	}
	return low.Add(high).Scale(.5), high.Sub(low).Scale(.5)
}

// skin is the flesh's surface on cells of the size given, in metres. Each
// corner keeps its place at rest, which is what the coat is painted by.
func (flesh *body) skin(cell float64) (*mesh.Mesh, error) {
	middle, half := flesh.box()
	out := func(p maths.Vec) maths.Vec {
		return maths.V(middle.X+p.X/meshBox.X*half.X,
			middle.Y+p.Y/meshBox.Y*half.Y, middle.Z+p.Z/meshBox.Z*half.Z)
	}
	cells := func(half float64) int { return int(math.Ceil(2 * half / cell)) }
	made, err := geometry.FieldMeshShared(func(p maths.Vec) float64 {
		return flesh.field(out(p))
	}, out, cells(half.X), cells(half.Y), cells(half.Z))
	if err != nil {
		return nil, err
	}
	normals := make([]maths.Vec, len(made.Vertices))
	rest := make([]maths.Vec, len(made.Vertices))
	each(len(rest), func(i int) {
		normals[i] = flesh.slope(made.Vertices[i])
		rest[i] = flesh.rest(made.Vertices[i])
	})
	return mesh.NewWithRestPoints(made.Vertices, rest, made.Faces, normals, true)
}

// each does work for every number under count, shared over the processors.
func each(count int, work func(int)) {
	hands := max(1, runtime.GOMAXPROCS(0)/2)
	var group sync.WaitGroup
	for hand := range hands {
		group.Go(func() {
			for i := hand; i < count; i += hands {
				work(i)
			}
		})
	}
	group.Wait()
}
