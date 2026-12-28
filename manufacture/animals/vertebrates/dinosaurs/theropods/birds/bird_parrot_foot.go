package birds

import (
	"fmt"
	"math"
	"strings"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// A parrot's foot: a short stout tarsus and long soft toes in one pebbled
// skin, with no scutes, each toe ending in a long hooked claw.

const (
	// birdParrotClaw is a claw along its curve, of the tarsus: about 13 mm on
	// a kea, judged from a photograph against its toes.
	birdParrotClaw = .29
	// birdPebble is how big the grains of the skin are, and birdPebbleHigh
	// how far they stand, in metres; picked.
	birdPebble     = .0011
	birdPebbleHigh = .00032
)

// parrotClaws are the horn of a parrot's feet, and the end of each shank.
func (body *birdBody) parrotClaws() []birdPiece {
	pieces := []birdPiece{}
	for _, piece := range body.legPieces() {
		if strings.HasPrefix(piece.bone, "tibiotarsus-") {
			pieces = append(pieces, piece)
		}
	}
	for _, side := range birdSides {
		for n, toe := range body.toeTable() {
			name := fmt.Sprintf("toe%d-%d-%s", n+1, toe.phalanges, side.name)
			at, _ := body.bones.Find(name)
			bone := body.bones.Bone(at)
			thick, _ := bone.Thickness()
			pieces = append(pieces, birdPiece{bone: name, region: "bill",
				form: birdHook{root: bone.Head().Add(bone.Tail().Sub(bone.Head()).Scale(.70)),
					way:  bone.Tail().Sub(bone.Head()).Unit(),
					long: birdParrotClaw * body.measures.tarsus,
					fat:  1.35 * birdLegSkin * birdParrotGirth * thick}})
		}
	}
	return pieces
}

// parrotFeet is the skin of both feet, posed: a tube down each tarsus, and
// one along each toe from under the foot to its claw, pebbled all over.
func (body *birdBody) parrotFeet(frames []skeleton.Frame) ([]maths.Vec, [][3]int) {
	points, faces := []maths.Vec{}, [][3]int{}
	add := func(line []maths.Vec, radius func(t float64) float64) {
		some, sides := birdPebbled(line, radius)
		first := len(points)
		points = append(points, some...)
		for _, f := range sides {
			faces = append(faces, [3]int{f[0] + first, f[1] + first, f[2] + first})
		}
	}
	ends := func(name string) (maths.Vec, maths.Vec, float64) {
		at, _ := body.bones.Find(name)
		bone := body.bones.Bone(at)
		thick, _ := bone.Thickness()
		return frames[at].Apply(bone.Head()), frames[at].Apply(bone.Tail()),
			birdLegSkin * birdParrotGirth * thick
	}
	for _, side := range birdSides {
		heel, foot, stout := ends("tarsometatarsus-" + side.name)
		add([]maths.Vec{heel, heel.Add(foot.Sub(heel).Scale(.5)), foot},
			func(t float64) float64 {
				// thinnest above the middle, spreading into the foot and
				// rounded off in it
				return stout * (.74 + .14*math.Pow(1-t, 4) + .16*t*t) *
					math.Sqrt(math.Max(.05, 1-math.Pow(t, 10)))
			})
		for n, toe := range body.toeTable() {
			line := []maths.Vec{}
			root, slim := 0., 0.
			for k := 1; k <= toe.phalanges; k++ {
				head, tail, thick := ends(fmt.Sprintf("toe%d-%d-%s", n+1, k, side.name))
				if k == 1 {
					line, root = append(line, head), thick
				}
				line, slim = append(line, tail), thick
			}
			joints := float64(toe.phalanges)
			add(line, func(t float64) float64 {
				pad := 1 + .13*math.Cos(2*math.Pi*(t*joints-.5))
				end := math.Sqrt(math.Max(.05, 1-math.Pow(t, 14)))
				return (1.12*root + (1.05*slim-1.12*root)*t) * pad * end
			})
		}
	}
	return points, faces
}

// birdPebbled is a closed tube along line, its radius given along it, its skin
// raised in rounded grains.
func birdPebbled(line []maths.Vec, radius func(t float64) float64) ([]maths.Vec, [][3]int) {
	const rings, sides = 110, 44
	last := len(line) - 1
	at := func(t float64) maths.Vec {
		place := t * float64(last)
		j := min(int(place), last-1)
		return line[j].Add(line[j+1].Sub(line[j]).Scale(place - float64(j)))
	}
	rows := make([][]maths.Vec, rings)
	for i := range rows {
		t := float64(i) / (rings - 1)
		along := at(math.Min(1, t+.02)).Sub(at(math.Max(0, t-.02))).Unit()
		side := along.Cross(maths.V(.13, .31, .94)).Unit()
		if math.Abs(along.Y) < .8 {
			side = along.Cross(birdUp).Unit()
		}
		up := side.Cross(along)
		rows[i] = make([]maths.Vec, sides)
		for k := range rows[i] {
			angle := 2 * math.Pi * float64(k) / sides
			out := side.Scale(math.Cos(angle)).Add(up.Scale(math.Sin(angle)))
			p := at(t).Add(out.Scale(radius(t)))
			grain := math.Abs(noise.Gradient(77, p.X/birdPebble, p.Y/birdPebble, p.Z/birdPebble))
			rows[i][k] = p.Add(out.Scale(birdPebbleHigh * (1 - 3*grain)))
		}
	}
	return birdTube(rows)
}

// birdHook is a claw: an arc that rises over the toe's end and comes down to
// a point on the ground, long along its curve and fat at its root.
type birdHook struct {
	root, way maths.Vec
	long, fat float64
}

// birdHookBend is how far a claw turns down from root to point, in radians;
// picked.
const birdHookBend = 1.35

// path is the claw's middle line at t.
func (hook birdHook) path(t float64) maths.Vec {
	// an arc that leaves the toe rising a little and turns down evenly
	const rise = .55
	round := hook.long / birdHookBend
	turn := birdHookBend * t
	flat := round * (math.Sin(turn-rise) + math.Sin(rise))
	up := round * (math.Cos(turn-rise) - math.Cos(rise))
	return hook.root.Add(hook.way.Scale(flat)).Add(birdUp.Scale(up))
}

// Middle is the claw's line, root to point.
func (hook birdHook) Middle() []maths.Vec {
	return []maths.Vec{hook.path(0), hook.path(.5), hook.path(1)}
}

// Build adds the claw to the mesh.
func (hook birdHook) Build(points []maths.Vec, faces [][3]int,
	place func(maths.Vec) maths.Vec) ([]maths.Vec, [][3]int) {
	size := func(t float64) (float64, float64) {
		thin := math.Max(.05, 1-math.Pow(t, 1.3))
		return .62 * hook.fat * thin, .95 * hook.fat * thin
	}
	return skeleton.Sweep(points, faces, 14, hook.path, size, birdUp, place)
}

// trousered is the middle of a parrot's feathered leg at t, from low on the
// tarsus, round the heel and the knee, to the hip, and how thick it is there,
// of the trunk's width. It goes through each joint, or the heel stands out
// bare behind.
func trousered(low, heel, knee, hip maths.Vec, t float64) (maths.Vec, float64) {
	line := []maths.Vec{low, heel, knee, hip}
	place := t * 3
	j := min(int(place), 2)
	a, b := line[max(j-1, 0)], line[j]
	c, d := line[j+1], line[min(j+2, 3)]
	t = place - float64(j)
	return maths.V(birdCurve(a.X, b.X, c.X, d.X, t), birdCurve(a.Y, b.Y, c.Y, d.Y, t),
		birdCurve(a.Z, b.Z, c.Z, d.Z, t)), birdWay(.070, .27, (place-1.1)/1.9)
}

// trouserCoat covers a parrot's legs from the hip to low on the tarsus, in
// loose ragged feathers that do not end in a line. It is legCoat's work, done
// apart, so that the settled birds' sums stay the same to the last bit.
func (dress *birdDresser) trouserCoat(frames []skeleton.Frame) {
	const rings, sides, near = 40, 24, .04
	body := dress.body
	m := body.measures
	belly := body.colour("belly")
	for _, side := range birdSides {
		end := func(name string, tail bool) maths.Vec {
			i, _ := body.bones.Find(name + side.name)
			if tail {
				return frames[i].Apply(body.bones.Bone(i).Tail())
			}
			return frames[i].Apply(body.bones.Bone(i).Head())
		}
		hip, knee, heel := end("femur-", false), end("femur-", true), end("tibiotarsus-", true)
		low := heel.Add(end("tarsometatarsus-", true).Sub(heel).Scale(birdParrotTrousers))
		rows := make([][]maths.Vec, rings)
		for i := range rows {
			t := float64(i) / (rings - 1)
			middle, thick := trousered(low, heel, knee, hip, t)
			before, _ := trousered(low, heel, knee, hip, math.Max(0, t-near))
			after, _ := trousered(low, heel, knee, hip, math.Min(1, t+near))
			normal := birdAcross.Cross(after.Sub(before).Unit()).Unit()
			rows[i] = make([]maths.Vec, sides)
			for k := range rows[i] {
				angle := 2 * math.Pi * float64(k) / sides
				rows[i][k] = middle.Add(birdAcross.Scale(.8 * math.Cos(angle)).
					Add(normal.Scale(math.Sin(angle))).Scale(thick * m.width))
			}
		}
		hide := newBirdHide(rows).wound()
		dress.under = append(dress.under, birdUnder{hide, belly.Scale(.45)})
		same := func(_, _ float64) maths.Light { return belly }
		dress.coverWound(hide, birdCoat{from: 1, to: rings - 1, row: 200,
			stand: .10, rise: .0006, slim: .62, wild: 1.2,
			long: func(ring, _ float64) float64 {
				return m.contour * m.length * birdWay(.55, .95, ring/rings)
			}, colour: same, fringe: same,
			mark: func(_, _ float64) *birdVaneMark { return body.marked(.45) }})
	}
}
