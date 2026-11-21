package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
)

// A skeleton is a tree of rigid bones, laid out at rest in the animal's own
// space. A pose turns some bones about their joints; every bone below a
// turned one is carried with it, as an arm carries its hand. Any animal
// built of bones uses it: the bones say where the body and the skin go.

// boneSides is the number of points round every ring of a bone's tube.
const boneSides = 10

// boneTiny is a length below which a direction is taken to be no direction.
const boneTiny = 1e-9

var (
	errBoneParent = errors.New("skeleton: no bone of that name to hang from")
	errBoneTwice  = errors.New("skeleton: a bone of that name is already there")
	errBonePose   = errors.New("skeleton: the pose turns a bone there is not")
)

// boneShape is a bone's form at rest. build adds it to a mesh as closed
// tubes, every point carried by place to where the pose puts it.
type boneShape interface {
	build(vs []maths.Vec, fs [][3]int,
		place func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int)
}

// bone is one rigid piece of a skeleton: its name, the bone it hangs from
// (minus one for the root), the joint it turns about and its form at rest.
type bone struct {
	name   string
	parent int
	joint  maths.Vec
	form   boneShape
}

// skeleton is every bone, each after the bone it hangs from, with the first
// fault met while it was laid out.
type skeleton struct {
	bones []bone
	index map[string]int
	fault error
}

// jointTurn turns one bone, and every bone that hangs from it, by angle
// about axis through the bone's joint, in the skeleton's rest space.
type jointTurn struct {
	bone  string
	axis  maths.Vec
	angle float64
}

// newSkeleton is a skeleton with no bones.
func newSkeleton() *skeleton {
	return &skeleton{index: map[string]int{}}
}

// add hangs a bone from the bone named parent, or makes it the root when
// parent is empty, and gives back the new bone's name. A wrong parent or a
// second bone of one name is kept as the skeleton's fault.
func (body *skeleton) add(name, parent string, joint maths.Vec,
	form boneShape) string {
	if _, there := body.index[name]; there {
		body.keep(fmt.Errorf("%w: %s", errBoneTwice, name))
		return name
	}
	from := -1
	if parent != "" {
		at, there := body.index[parent]
		if !there {
			body.keep(fmt.Errorf("%w: %s under %s", errBoneParent, name, parent))
			return name
		}
		from = at
	}
	body.index[name] = len(body.bones)
	body.bones = append(body.bones,
		bone{name: name, parent: from, joint: joint, form: form})
	return name
}

// keep records the first fault met in laying out the skeleton.
func (body *skeleton) keep(fault error) {
	if body.fault == nil {
		body.fault = fault
	}
}

// posed is the motion of every bone in the pose: the subspace that carries
// a point of the bone at rest to where the pose puts it.
func (body *skeleton) posed(turns []jointTurn) ([]maths.Subspace, error) {
	if body.fault != nil {
		return nil, body.fault
	}
	own := make([]maths.Orientation, len(body.bones))
	for i := range own {
		own[i] = maths.Identity
	}
	for _, turn := range turns {
		at, there := body.index[turn.bone]
		if !there {
			return nil, fmt.Errorf("%w: %s", errBonePose, turn.bone)
		}
		own[at] = maths.Rotation(turn.axis, turn.angle).Then(own[at])
	}
	motions := make([]maths.Subspace, len(body.bones))
	for i, piece := range body.bones {
		pivot := piece.joint
		local := maths.NewSubspace(pivot.Sub(own[i].Out(pivot)), own[i], 1)
		if piece.parent < 0 {
			motions[i] = local
			continue
		}
		motions[i] = local.Within(motions[piece.parent])
	}
	return motions, nil
}

// motion is the motion of the bone of that name among motions.
func (body *skeleton) motion(motions []maths.Subspace,
	name string) (maths.Subspace, error) {
	at, there := body.index[name]
	if !there || at >= len(motions) {
		return maths.Local(), fmt.Errorf("%w: %s", errBonePose, name)
	}
	return motions[at], nil
}

// mesh is every bone in the pose given by motions, as one mesh of closed
// tubes, each wound outward.
func (body *skeleton) mesh(motions []maths.Subspace) (*shape.Mesh, error) {
	if len(motions) != len(body.bones) {
		return nil, fmt.Errorf("skeleton: %d motions for %d bones",
			len(motions), len(body.bones))
	}
	var vs []maths.Vec
	var fs [][3]int
	for i, piece := range body.bones {
		vs, fs = piece.form.build(vs, fs, motions[i].Out)
	}
	return shape.NewMesh(vs, fs, nil, false)
}

// loft adds a closed tube round path to the mesh: rings+1 rings of
// boneSides points, each an ellipse whose half sizes half gives, the first
// across the path square to up, then a flat cap at either end. The tube is
// wound so that its faces look outward.
func loft(vs []maths.Vec, fs [][3]int, rings int, path func(float64) maths.Vec,
	half func(float64) (float64, float64), up maths.Vec,
	place func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int) {
	first, firstFace := len(vs), len(fs)
	for ring := 0; ring <= rings; ring++ {
		t := float64(ring) / float64(rings)
		side, normal := loftFrame(path, t, up)
		wide, deep := half(t)
		for j := 0; j < boneSides; j++ {
			angle := fullTurn * float64(j) / boneSides
			offset := side.Scale(wide * math.Cos(angle)).
				Add(normal.Scale(deep * math.Sin(angle)))
			vs = append(vs, path(t).Add(offset))
		}
	}
	vs = append(vs, path(0), path(1))
	fs = loftFaces(fs, first, rings)
	for i := first; i < len(vs); i++ {
		vs[i] = place(vs[i])
	}
	return vs, outward(vs, fs, firstFace)
}

// loftFrame is the two directions across path at t: side, square to the
// path and to up, and normal, square to both. When the path runs along up,
// side is taken square to the x axis instead.
func loftFrame(path func(float64) maths.Vec, t float64,
	up maths.Vec) (side, normal maths.Vec) {
	const step = 1e-3
	along := path(math.Min(1, t+step)).Sub(path(math.Max(0, t-step))).Unit()
	side = along.Cross(up)
	if side.Len() < boneTiny {
		side = along.Cross(maths.V(1, 0, 0))
	}
	side = side.Unit()
	return side, side.Cross(along).Unit()
}

// loftFaces adds the faces of a tube of rings+1 rings starting at vertex
// first, and the two caps whose middles follow the last ring.
func loftFaces(fs [][3]int, first, rings int) [][3]int {
	for i := 0; i < rings; i++ {
		for j := 0; j < boneSides; j++ {
			a := first + i*boneSides + j
			b := first + i*boneSides + (j+1)%boneSides
			c := b + boneSides
			d := a + boneSides
			fs = append(fs, [3]int{a, b, c}, [3]int{a, c, d})
		}
	}
	start := first + (rings+1)*boneSides
	end := start + 1
	last := first + rings*boneSides
	for j := 0; j < boneSides; j++ {
		k := (j + 1) % boneSides
		fs = append(fs, [3]int{start, first + k, first + j},
			[3]int{end, last + j, last + k})
	}
	return fs
}

// outward turns the faces from firstFace on inside out if, taken together,
// they enclose a negative volume.
func outward(vs []maths.Vec, fs [][3]int, firstFace int) [][3]int {
	volume := 0.
	for _, face := range fs[firstFace:] {
		a, b, c := vs[face[0]], vs[face[1]], vs[face[2]]
		volume += a.Dot(b.Cross(c))
	}
	if volume >= 0 {
		return fs
	}
	for i := firstFace; i < len(fs); i++ {
		fs[i][1], fs[i][2] = fs[i][2], fs[i][1]
	}
	return fs
}

// longBone is a straight bone, round in section, wider at its two ends
// than along its shaft, as a limb bone, a digit's bone or a centrum is.
type longBone struct {
	from, to maths.Vec
	radius   float64
	shaft    float64
}

// longBoneRings is the rings along a long bone.
const longBoneRings = 8

// boneJointGap is the share of a long bone's length left open at each end,
// as the cartilage of a joint is, so that no two bones meet in one corner.
const boneJointGap = .02

// build adds the long bone to the mesh.
func (piece longBone) build(vs []maths.Vec, fs [][3]int,
	place func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int) {
	span := piece.to.Sub(piece.from)
	start := piece.from.Add(span.Scale(boneJointGap))
	length := span.Scale(1 - 2*boneJointGap)
	path := func(t float64) maths.Vec {
		return start.Add(length.Scale(t))
	}
	half := func(t float64) (float64, float64) {
		end := math.Pow(2*t-1, 4)
		r := piece.radius * (piece.shaft + (1-piece.shaft)*end)
		return r, r
	}
	return loft(vs, fs, longBoneRings, path, half, maths.V(0, 1, 0), place)
}

// flatBone is a blade, as a shoulder blade or a hip bone is: thin through
// facing, and widening from start times its width at from to its whole
// width at to.
type flatBone struct {
	from, to         maths.Vec
	width, thickness float64
	start            float64
	facing           maths.Vec
}

// flatBoneRings is the rings along a flat bone.
const flatBoneRings = 8

// build adds the blade to the mesh.
func (piece flatBone) build(vs []maths.Vec, fs [][3]int,
	place func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int) {
	path := func(t float64) maths.Vec {
		return piece.from.Add(piece.to.Sub(piece.from).Scale(t))
	}
	half := func(t float64) (float64, float64) {
		const least = .15
		round := math.Max(least, math.Sqrt(math.Max(0, 1-math.Pow(2*t-1, 8))))
		return piece.width * (piece.start + (1-piece.start)*t) * round,
			piece.thickness
	}
	return loft(vs, fs, flatBoneRings, path, half, piece.facing, place)
}

// curvedBone is a bone whose middle line is the cubic curve through four
// points, as a rib or a jaw is, with its half sizes wide across the curve
// square to up and deep square to that.
type curvedBone struct {
	points     [4]maths.Vec
	wide, deep float64
	up         maths.Vec
}

// curvedBoneRings is the rings along a curved bone.
const curvedBoneRings = 14

// build adds the curved bone to the mesh, a little thinner at its ends.
func (piece curvedBone) build(vs []maths.Vec, fs [][3]int,
	place func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int) {
	half := func(t float64) (float64, float64) {
		taper := .7 + .3*math.Sin(math.Pi*t)
		return piece.wide * taper, piece.deep * taper
	}
	return loft(vs, fs, curvedBoneRings, piece.at, half, piece.up, place)
}

// at is the point t along the curve.
func (piece curvedBone) at(t float64) maths.Vec {
	s := 1 - t
	p := piece.points
	return p[0].Scale(s * s * s).Add(p[1].Scale(3 * s * s * t)).
		Add(p[2].Scale(3 * s * t * t)).Add(p[3].Scale(t * t * t))
}

// vertebra is one bone of the backbone: a round centrum from head to tail,
// a neural spine standing spine high above it, and a transverse process
// reaching out reach to either side.
type vertebra struct {
	head, tail           maths.Vec
	radius, spine, reach float64
}

// build adds the centrum and its processes to the mesh.
func (piece vertebra) build(vs []maths.Vec, fs [][3]int,
	place func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int) {
	length := piece.tail.Sub(piece.head).Len()
	vs, fs = longBone{from: piece.head, to: piece.tail,
		radius: piece.radius, shaft: .85}.build(vs, fs, place)
	middle := piece.head.Add(piece.tail).Scale(.5)
	axis := piece.tail.Sub(piece.head).Unit()
	up := maths.V(0, 1, 0)
	if piece.spine > 0 {
		base := middle.Add(up.Scale(piece.radius * .8))
		top := base.Add(up.Scale(piece.spine))
		vs, fs = loft(vs, fs, longBoneRings, segment(base, top),
			fixed(piece.radius*.22, length*.3), axis, place)
	}
	if piece.reach > 0 {
		for _, side := range []float64{-1, 1} {
			out := maths.V(0, 0, side)
			base := middle.Add(out.Scale(piece.radius * .5))
			tip := middle.Add(out.Scale(piece.radius + piece.reach))
			vs, fs = loft(vs, fs, longBoneRings, segment(base, tip),
				fixed(length*.25, piece.radius*.2), up, place)
		}
	}
	return vs, fs
}

// segment is the straight path from a to b.
func segment(a, b maths.Vec) func(float64) maths.Vec {
	return func(t float64) maths.Vec { return a.Add(b.Sub(a).Scale(t)) }
}

// fixed is half sizes that do not change along a path.
func fixed(wide, deep float64) func(float64) (float64, float64) {
	return func(float64) (float64, float64) { return wide, deep }
}
