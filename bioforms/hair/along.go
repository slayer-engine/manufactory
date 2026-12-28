package hair

import (
	"runtime"
	"sync"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// Along is a course through places somebody else has worked out, in the rest
// skin's own space: one for each segment of the layer, from the first past the
// root to the tip. The root's own face carries all of them, as a bone would.
//
// Places from number loose on may meet skin that moves otherwise than the
// root's does, as long hair does a shoulder. Only those are put clear of the
// posed skin by the layer's SkinGap. Give the number of places for none.
func (surface Surface) Along(root Site, places []maths.Vec, loose int) SurfaceCourse {
	frame := courseFrame(edges(surface.Points, surface.Faces[root.Face]))
	held := make([]maths.Vec, len(places))
	for i, place := range places {
		away := place.Sub(root.Point)
		held[i] = maths.V(away.Dot(frame.along), away.Dot(frame.up),
			away.Dot(frame.side))
	}
	return SurfaceCourse{held: held, loose: loose}
}

// validHeld checks places given to Along.
func (course SurfaceCourse) validHeld(segments int) bool {
	for _, local := range course.held {
		if !finite(local.Len()) {
			return false
		}
	}
	return len(course.held) == segments && len(course.rings) == 0 &&
		course.loose >= 0
}

// asksSkin says whether a strand must be told where the posed skin is.
func (strand Strand) asksSkin(gap float64) bool {
	course := strand.Course
	return strand.SkinFollow > 0 ||
		gap > 0 && (len(course.held) == 0 || course.loose < len(course.held))
}

// heldPaths are where strands with places given go on a posed skin, by the
// number of their root, and nothing for the others. Asking how near the skin is
// takes nearly all the time that posing hair does, so the cores share it.
func (group *growth) heldPaths(points, normals []maths.Vec, faces [][3]int,
	skin *mesh.Mesh,
) [][]maths.Vec {
	paths := make([][]maths.Vec, len(group.roots))
	hands := max(1, runtime.GOMAXPROCS(0)/2)
	var all sync.WaitGroup
	for hand := range hands {
		all.Go(func() {
			for i := hand; i < len(paths); i += hands {
				root := &group.roots[i]
				basis := edges(points, faces[root.face])
				site := locate(points, normals, root.face, faces[root.face],
					root.weights, basis)
				paths[i] = root.strand.Course.along(site, courseFrame(basis))
				for ring := root.strand.Course.loose; ring < len(paths[i]) && group.skinGap > 0; ring++ {
					paths[i][ring] = fitSkin(skin, paths[i][ring], group.skinGap, 0, 0)
				}
			}
		})
	}
	all.Wait()
	return paths
}

// along are the course's places from a posed root, or none for a course that
// was not given any.
func (course SurfaceCourse) along(root Site, frame shaftFrame) []maths.Vec {
	if len(course.held) == 0 {
		return nil
	}
	path := make([]maths.Vec, len(course.held))
	for i, local := range course.held {
		path[i] = root.Point.Add(frame.out(local))
	}
	return path
}

// path is where a strand's course goes on a posed skin, in samples, and the gap
// it has still to be kept off the skin by. A strand with no course has no path.
func (group *growth) path(root follicle, held, samples, points, normals []maths.Vec,
) ([]maths.Vec, float64) {
	if len(held) > 0 {
		return held, 0
	}
	path := samples[:len(root.strand.Course.rings)]
	for i, ring := range root.strand.Course.rings {
		path[i] = ring.posed(points, normals)
	}
	return path, group.skinGap
}
