package manufacture

import (
	"math"
	"slices"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// threadShape is what one stitch is like, for a stitch a metre from end to
// end. Every stitch of a shape is one mesh, put down again and again.
type threadShape struct {
	thick float64 // the thread's radius
	bow   float64 // how far its middle stands off the line between its ends
	// joined is whether its first end lies on others in place of going down
	// through the cover.
	joined bool
}

// A stitch's thread, laid from two strands, in shares of its own length or
// of its radius.
const (
	threadSides  = 10
	threadRings  = 7    // along one turn of the strands
	threadTurn   = 9.0  // radii, that the strands take to go round once
	threadStrand = .13  // of the radius, that the two strands stand out
	threadDown   = .20  // of the length, that an end takes to go down
	threadTip    = .35  // of the radius, that is left at an end
	threadStitch = .055 // of the length, that an end takes to swell
)

// threadMeshes keeps each shape of stitch once it has been made.
var threadMeshes sync.Map

// mesh is the one mesh of a shape of stitch.
func (kind threadShape) mesh() (*mesh.Mesh, error) {
	if kept, known := threadMeshes.Load(kind); known {
		return kept.(*mesh.Mesh), nil
	}
	made, err := kind.spun().surface.shaded(nil)
	if err != nil {
		return nil, err
	}
	kept, _ := threadMeshes.LoadOrStore(kind, made)
	return kept.(*mesh.Mesh), nil
}

// spun is the stitch: x runs from end to end, z is up out of the cover, and
// it bows toward y.
func (kind threadShape) spun() bentSkin {
	rings := max(12, int(math.Ceil(threadRings/(threadTurn*kind.thick))))
	middle := func(at float64) maths.Vec {
		up := eases(min(at, 1-at) / threadDown)
		if kind.joined {
			up = eases((1 - at) / threadDown)
		}
		return maths.V(at-.5, kind.bow*4*at*(1-at),
			kind.thick*lerp(-stitchDive, stitchLift, up))
	}
	ring := func(i int) (round [threadSides]maths.Vec) {
		at := float64(i) / float64(rings)
		way := middle(min(1, at+.01)).Sub(middle(max(0, at-.01))).Unit()
		side := maths.V(0, 0, 1).Cross(way).Unit()
		over := way.Cross(side)
		full := lerp(threadTip, 1, eases(min(at, 1-at)/threadStitch))
		for k := range round {
			turn := fullTurn * float64(k) / threadSides
			strands := 1 + threadStrand*math.Cos(2*(turn-
				fullTurn*at/(threadTurn*kind.thick)))
			sine, cosine := math.Sincos(turn)
			round[k] = middle(at).Add(side.Scale(cosine).Add(over.Scale(sine)).
				Scale(kind.thick * full * strands))
		}
		return round
	}
	var skin shell
	for i := range rings {
		p, q := ring(i), ring(i+1)
		for k := range threadSides {
			next := (k + 1) % threadSides
			skin.flat(p[k], p[next], q[next], q[k])
		}
	}
	first, last := ring(0), ring(rings)
	for k := range threadSides {
		next := (k + 1) % threadSides
		skin.flat(first[next], first[k], middle(0), middle(0))
		skin.flat(last[k], last[next], middle(1), middle(1))
	}
	return skin.form()
}

// looks are the threads a cushion is sewn with, in the order first sewn.
func (made cushion) looks() []threadLook {
	if made.sewing == nil {
		return nil
	}
	var looks []threadLook
	for _, line := range made.sewing.lines {
		if line.pitch > 0 && !slices.Contains(looks, line.look) {
			looks = append(looks, line.look)
		}
	}
	return looks
}

// shape is what the stitches along a line are like.
func (line sewnLine) shape() threadShape {
	if line.whole {
		long := pathLong([][2]float64{line.path[0], line.path[len(line.path)-1]})
		// to the micron, so that arms of one length are one shape
		return threadShape{thick: math.Round(1e6*forkThick/long) / 1e6,
			bow: forkBow, joined: true}
	}
	return threadShape{thick: stitchThick / (stitchShare * stitchPitch)}
}

// thread is every stitch sewn in one look of thread, as one group.
func (made cushion) thread(look threadLook) (*shape.MeshGroup, error) {
	var sewn []shape.MeshMember
	for _, line := range made.sewing.lines {
		if line.pitch == 0 || line.look != look {
			continue
		}
		one, err := line.shape().mesh()
		if err != nil {
			return nil, err
		}
		for _, ends := range line.stitches() {
			sewn = append(sewn, shape.MeshMember{Mesh: one, Space: made.stitch(ends)})
		}
	}
	return shape.NewMeshGroup(sewn)
}

// stitch is where one stitch goes: along the cover from end to end, with its
// own up the way the cover faces.
func (made cushion) stitch(ends [2][2]float64) maths.Subspace {
	first, last := made.laid(ends[0][0], ends[0][1]), made.laid(ends[1][0], ends[1][1])
	middle := [2]float64{(ends[0][0] + ends[1][0]) / 2, (ends[0][1] + ends[1][1]) / 2}
	long := last.Sub(first).Len()
	way := last.Sub(first).Unit()
	side := made.facing(middle[0], middle[1], probeStep).Cross(way).Unit()
	return maths.NewSubspace(made.laid(middle[0], middle[1]),
		maths.Orientation{X: way, Y: side, Z: way.Cross(side)}, long)
}

// sew adds the cushion's thread, one thing for each look.
func (made cushion) sew(b *showcaseBuild) {
	for _, look := range made.looks() {
		group, err := made.thread(look)
		if err != nil {
			b.trouble = err
			return
		}
		b.object.native = append(b.object.native, thing.Thing{Shape: group,
			Material: b.object.dressed[look.slot(showcaseThread)],
			Motion:   thing.Still(maths.Local())})
	}
}
