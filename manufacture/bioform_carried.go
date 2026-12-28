package manufacture

import (
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Much of a figure in a clip goes whole with one bone, or does not move at all: its
// eyes and teeth and the hair of its scalp go with the head, its coat's buttons stay
// where they are. Such a part is given as the mesh it was, placed again, for a tracer
// to know it and not take it in anew every frame.

// carriers are the bones a part may go whole with. A part that goes with none of them,
// nor stays, is a new mesh.
var carriers = [...]string{"head", "neck", "left-eye", "right-eye"}

// carrySlack is how far, in metres, a corner may be from where a bone would have
// carried it: a tenth of a pixel, with his face as high as a large picture.
const carrySlack = .00003

// keptParts is what a figure's parts were when each was last a new mesh.
type keptParts struct {
	lock  sync.Mutex
	parts []carriedPart
}

// carriedPart is one part: its mesh, and where the bones were then.
type carriedPart struct {
	shape *mesh.Mesh
	bones [len(carriers)]maths.Subspace
}

// carrierPlaces is where the bones of a pose are.
func carrierPlaces(frames skeleton.BoneFrames) [len(carriers)]maths.Subspace {
	var places [len(carriers)]maths.Subspace
	for i, name := range carriers {
		if frame, found := frames.Frame(name); found {
			places[i] = frame.Place(maths.Local())
		}
	}
	return places
}

// again is a pose's parts, with the mesh of an earlier pose in place of each that has
// only been carried since.
func (kept *keptParts) again(parts []thing.Thing, frames skeleton.BoneFrames) []thing.Thing {
	kept.lock.Lock()
	defer kept.lock.Unlock()
	places := carrierPlaces(frames)
	kept.parts = append(kept.parts, make([]carriedPart, max(0, len(parts)-len(kept.parts)))...)
	made := make([]thing.Thing, len(parts))
	var each sync.WaitGroup
	for i, part := range parts {
		each.Go(func() {
			made[i] = part
			shape, ok := part.Shape.(*mesh.Mesh)
			if !ok || part.Motion != nil {
				return
			}
			if way, found := kept.parts[i].way(shape, places); found {
				made[i].Shape, made[i].Motion = kept.parts[i].shape, thing.Still(way)
				return
			}
			kept.parts[i] = carriedPart{shape: shape, bones: places}
		})
	}
	each.Wait()
	return made
}

// way is what carries the part's mesh to where a new one is, if anything does.
func (part carriedPart) way(now *mesh.Mesh, places [len(carriers)]maths.Subspace) (maths.Subspace, bool) {
	if part.shape == nil || part.shape.FaceCount() != now.FaceCount() {
		return maths.Subspace{}, false
	}
	was, is := part.shape.Points(), now.Points()
	if len(was) != len(is) {
		return maths.Subspace{}, false
	}
	ways := []maths.Subspace{maths.Local()}
	for i, place := range places {
		ways = append(ways, undone(part.bones[i]).Within(place))
	}
	for _, way := range ways {
		if carries(way, was, is) {
			return way, true
		}
	}
	return maths.Subspace{}, false
}

// carries is whether a placement takes every corner to where it is now.
func carries(way maths.Subspace, was, is []maths.Vec) bool {
	for i, corner := range was {
		if way.Out(corner).Sub(is[i]).Len() > carrySlack {
			return false
		}
	}
	return true
}

// undone is the placement that takes back what another does. Neither has a scale.
func undone(place maths.Subspace) maths.Subspace {
	back := maths.Orientation{X: place.Orientation.In(maths.XAxis),
		Y: place.Orientation.In(maths.YAxis), Z: place.Orientation.In(maths.ZAxis)}
	return maths.NewSubspace(place.In(maths.Vec{}), back, 1)
}
