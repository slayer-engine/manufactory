package muscle

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// Row is a muscle that goes where its bone goes: an egg drawn out along a
// line, half as tall and half as wide at each end as Start and End say. Over
// is how far it melts into what it touches. A Fold is soft hide that lies so in
// one pose and in no other, as a belly spread on a bed: the hide over it is that
// of the muscle nearest, and no weight rests on it.
type Row struct {
	On         string
	Paired     bool
	From, To   Place
	Start, End [2]float64
	Over       float64
	Fold       bool
}

// Checked is why a muscle cannot be meshed, or nil.
func (row Row) Checked() error {
	least := min(row.Start[0], row.Start[1], row.End[0], row.End[1], row.Over)
	if !(least > 0) {
		return errors.New("a size that is not above nought")
	}
	if row.From == row.To {
		return errors.New("no length")
	}
	return nil
}

// Hollow is a groove pressed into the skin.
type Hollow struct {
	On         string
	Paired     bool
	From, To   Place
	Size, Over float64
}

// muscle is one row of flesh in its posed place.
type muscle struct {
	from, along, up, side maths.Vec
	long                  float64
	start, end            [2]float64
	over                  float64
	middle                maths.Vec
	reach                 float64
	moved                 Motion
	fold, paired          bool
	row, bone             int // of the flesh, and of the stance
}

// muscleOf is a row carried by its bone, on the side given.
func muscleOf(row Row, moved Motion, right bool) muscle {
	from, to := vec(row.From), vec(row.To)
	if row.Paired && !right {
		from, to = Across(from), Across(to)
	}
	from, to = moved.Frame.Apply(from), moved.Frame.Apply(to)
	along := to.Sub(from)
	made := muscle{from: from, along: along.Unit(), long: along.Len(),
		start: row.Start, end: row.End, over: row.Over, moved: moved,
		fold: row.Fold, paired: row.Paired}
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

// hollow is a groove in its posed place.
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

// Body is an animal's flesh in a pose.
type Body struct {
	Stood   *Stance
	muscles []muscle
	rows    []int // where each row of flesh begins in muscles
	hollows []hollow
}

// Lay lays rows of flesh on a stance, and presses the hollows into it.
func Lay(stood *Stance, flesh []Row, hollows []Hollow) (*Body, error) {
	made := &Body{Stood: stood}
	for at, row := range flesh {
		made.rows = append(made.rows, len(made.muscles))
		for _, right := range Sides(row.Paired) {
			bone, err := stood.number(row.On, right)
			if err != nil {
				return nil, fmt.Errorf("flesh %d: %w", at, err)
			}
			one := muscleOf(row, stood.motions[bone], right)
			one.row, one.bone = at, bone
			made.muscles = append(made.muscles, one)
		}
	}
	for at, row := range hollows {
		for _, right := range Sides(row.Paired) {
			moved, err := stood.On(row.On, right)
			if err != nil {
				return nil, fmt.Errorf("hollow %d: %w", at, err)
			}
			from, to := vec(row.From), vec(row.To)
			if !right {
				from, to = Across(from), Across(to)
			}
			made.hollows = append(made.hollows, hollow{
				from: moved.Frame.Apply(from), to: moved.Frame.Apply(to),
				size: row.Size, over: row.Over})
		}
	}
	return made, nil
}

// far is a distance no muscle is at.
const far = 10.

// Field is about how far p is outside the skin. A pair of muscles melt
// into each other first and then into the rest, so that neither side of
// the animal comes before the other.
func (flesh *Body) Field(p maths.Vec) float64 {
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
func (flesh *Body) slope(p maths.Vec) maths.Vec {
	const step = .0015
	x, y, z := maths.V(step, 0, 0), maths.V(0, step, 0), maths.V(0, 0, step)
	return maths.V(flesh.Field(p.Add(x))-flesh.Field(p.Sub(x)),
		flesh.Field(p.Add(y))-flesh.Field(p.Sub(y)),
		flesh.Field(p.Add(z))-flesh.Field(p.Sub(z))).Unit()
}

// Rest is where a point of the posed skin was before the pose: each near
// muscle says where, and the nearer say it louder. A fold was nowhere, and a
// limb folded away beneath one says little: the hide over it is the trunk's.
func (flesh *Body) Rest(p maths.Vec) maths.Vec {
	const near, hushed = .018, 6.
	sum, whole := maths.Vec{}, 0.
	least, cover := far, far
	for i := range flesh.muscles {
		if one := &flesh.muscles[i]; one.fold {
			cover = math.Min(cover, one.distance(p))
		}
	}
	away := func(one *muscle) float64 {
		out := one.distance(p)
		if one.paired {
			out += hushed * math.Max(0, out-cover)
		}
		return out
	}
	for i := range flesh.muscles {
		if one := &flesh.muscles[i]; !one.fold {
			least = math.Min(least, away(one))
		}
	}
	for i := range flesh.muscles {
		one := &flesh.muscles[i]
		if one.fold {
			continue
		}
		weight := math.Exp((least - away(one)) / near)
		if weight < 1e-5 {
			continue
		}
		sum = sum.Add(one.moved.Back(p).Scale(weight))
		whole += weight
	}
	return sum.Scale(1 / whole)
}

// the box geometry.FieldMeshGrid meshes, from its middle.
var meshBox = maths.V(1.9, .75, 1)

// box is a box that holds the flesh, with room for a cell round it.
func (flesh *Body) box() (middle, half maths.Vec) {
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

// Skin is the flesh's surface: its corners as posed, where each was at rest,
// the way out at each, and its faces, wound to face outward.
type Skin struct {
	Points, Rest, Normals []maths.Vec
	Faces                 [][3]int
}

// Mesh is the skin as a mesh whose corners keep their places at rest.
func (skin Skin) Mesh() (*mesh.Mesh, error) {
	return mesh.NewWithRestPoints(skin.Points, skin.Rest, skin.Faces, skin.Normals, true)
}

// Skin is the flesh's surface on cells of the size given, in metres. Each
// corner keeps its place at rest, which is what a coat is painted by.
func (flesh *Body) Skin(cell float64) (Skin, error) {
	middle, half := flesh.box()
	out := func(p maths.Vec) maths.Vec {
		return maths.V(middle.X+p.X/meshBox.X*half.X,
			middle.Y+p.Y/meshBox.Y*half.Y, middle.Z+p.Z/meshBox.Z*half.Z)
	}
	cells := func(half float64) int { return int(math.Ceil(2 * half / cell)) }
	// The field is only about a distance: within an egg it can say half as
	// deep again as it is, and where muscles melt it is a little off. A block
	// is passed by when it is out of reach at twice that, with room over.
	const steep, room = 2, .03
	sides := func(at, reach maths.Vec) (float64, bool) {
		value := flesh.Field(out(at))
		far := maths.V(reach.X/meshBox.X*half.X, reach.Y/meshBox.Y*half.Y,
			reach.Z/meshBox.Z*half.Z).Len()
		return value, math.Abs(value) > steep*far+room
	}
	made, err := geometry.FieldMeshSparse(func(p maths.Vec) float64 {
		return flesh.Field(out(p))
	}, out, sides, cells(half.X), cells(half.Y), cells(half.Z))
	if err != nil {
		return Skin{}, err
	}
	normals := make([]maths.Vec, len(made.Vertices))
	rest := make([]maths.Vec, len(made.Vertices))
	each(len(rest), func(i int) {
		normals[i] = flesh.slope(made.Vertices[i])
		rest[i] = flesh.Rest(made.Vertices[i])
	})
	return Skin{Points: made.Vertices, Rest: rest, Normals: normals, Faces: made.Faces}, nil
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

// Surface is where a line through p along way leaves the flesh: ahead of
// p where p is in it, and behind where it is not. It is false where the
// line has no skin within reach.
func (flesh *Body) Surface(p, way maths.Vec) (maths.Vec, bool) {
	const reach, steps = .11, 44
	last, back := p, 0
	for flesh.Field(last) > 0 {
		if back++; back > steps {
			return maths.Vec{}, false
		}
		last = p.Sub(way.Scale(reach * float64(back) / steps))
	}
	start := last
	for i := 1; i <= steps; i++ {
		next := start.Add(way.Scale(reach * float64(i) / steps))
		if flesh.Field(next) > 0 {
			for range 12 {
				middle := last.Add(next).Scale(.5)
				if flesh.Field(middle) > 0 {
					next = middle
				} else {
					last = middle
				}
			}
			return last, true
		}
		last = next
	}
	return maths.Vec{}, false
}

// Lowest is the height of the lowest flesh of the body, as it would hang if
// there were no ground. A fold only spreads on it.
func (flesh *Body) Lowest() float64 {
	low := math.Inf(1)
	for _, one := range flesh.muscles {
		if one.fold {
			continue
		}
		for _, end := range []struct {
			at   maths.Vec
			size [2]float64
		}{{one.from, one.start}, {one.from.Add(one.along.Scale(one.long)), one.end}} {
			tall, wide := end.size[0], end.size[1]
			a, b, c := one.along.Y*(tall+wide)/2, one.up.Y*tall, one.side.Y*wide
			low = math.Min(low, end.at.Y-math.Sqrt(a*a+b*b+c*c))
		}
	}
	return low
}
