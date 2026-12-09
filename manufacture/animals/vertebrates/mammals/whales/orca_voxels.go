package whales

import (
	"fmt"
	"sync"
	"time"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/voxel"
	"github.com/janearc/slayer/manufactory/bioforms/skeleton"
)

// Voxels is the orca cast at rest into a voxset whose voxels are bound to
// the skeleton as the points of its skin are, with the same weights. Posed
// by a move, each voxel goes where the skeleton carries its middle, turned
// as its heaviest bone turns, so the voxset stands where the skin stands at
// every moment and a picture can cut between them.
type Voxels struct {
	grid    *voxel.Grid
	middle  maths.Vec
	bones   *skeleton.Skeleton
	bound   *skeleton.Skin
	rest    []maths.Vec
	index   map[[3]int]int
	carrier []string

	mu    sync.Mutex
	move  Move
	at    time.Duration
	poses []voxel.Pose
}

// Voxels casts the orca at rest as casting says and binds the middle of
// each voxel to the skeleton by the skin's own weights.
func (p Profile) Voxels(casting voxel.Casting) (*Voxels, error) {
	bones, err := p.model.orcaSkeleton()
	if err != nil {
		return nil, err
	}
	still, err := p.model.orcaPosed(bones, skeleton.Pose{}, maths.Local(), p.Palette, p.Satin)
	if err != nil {
		return nil, err
	}
	var parts []voxel.Part
	for _, each := range still {
		part := voxel.Part{Shape: each.Shape, At: each.At(0)}
		if each.Material != nil {
			part.Colour, part.Texture = each.Material.Colour, each.Material.Texture
		}
		parts = append(parts, part)
	}
	grid, middle, err := casting.Cast(parts)
	if err != nil {
		return nil, err
	}
	v := &Voxels{grid: grid, middle: middle, bones: bones, index: map[[3]int]int{}}
	dims, low, size := grid.Dims(), grid.Bounds().Min, grid.Size()
	for z := range int(dims.Z) {
		for y := range int(dims.Y) {
			for x := range int(dims.X) {
				if grid.At(x, y, z) == voxel.Empty {
					continue
				}
				v.index[[3]int{x, y, z}] = len(v.rest)
				v.rest = append(v.rest, middle.Add(low).Add(maths.V(float64(x)+.5, float64(y)+.5, float64(z)+.5).Scale(size)))
			}
		}
	}
	spans := orcaAxis(bones)
	v.bound, err = bones.BindSkin(skeleton.SkinInput{Points: v.rest,
		Weigh: func(_ int, at maths.Vec) []skeleton.Influence { return p.model.orcaBind(bones, spans, at) }})
	if err != nil {
		return nil, err
	}
	for i := range v.rest {
		heaviest, weight := 0, -1.
		for _, each := range v.bound.Influences(i) {
			if each.Weight() > weight {
				heaviest, weight = each.Bone(), each.Weight()
			}
		}
		v.carrier = append(v.carrier, bones.Bone(heaviest).Name())
	}
	return v, nil
}

// Grid is the voxset's grid at rest.
func (v *Voxels) Grid() *voxel.Grid { return v.grid }

// Middle is where the grid's zero stands in the orca's rest space: the
// voxset is placed there, in the move's place.
func (v *Voxels) Middle() maths.Vec { return v.middle }

// Performing is the voxset doing move m: at each moment each voxel is
// where the skeleton carries its middle and turned as its heaviest bone
// turns, as the skin is at that moment. A moment before or after the move
// holds its first or last. It refuses a move the orca does not know.
func (v *Voxels) Performing(m Move) (voxel.Set, error) {
	act, ok := orcaMoves[m]
	if !ok {
		return voxel.Set{}, fmt.Errorf("%w: %q", errOrcaMove, m)
	}
	motion := func(home voxel.Home, at time.Duration) voxel.Pose {
		return v.posesAt(m, act, at)[v.index[[3]int{home.X, home.Y, home.Z}]]
	}
	return voxel.NewSet(v.grid, motion), nil
}

// posesAt is every voxel's pose a moment into a move, worked out once for
// that moment: the voxset asks for each voxel's in turn. Should the
// skeleton refuse the move's pose, every voxel stays home.
func (v *Voxels) posesAt(m Move, act orcaMove, at time.Duration) []voxel.Pose {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.poses != nil && v.move == m && v.at == at {
		return v.poses
	}
	poses := make([]voxel.Pose, len(v.rest))
	posed, err := v.bound.Pose(act.at(min(max(at, 0), act.length).Seconds()).pose(v.bones))
	if err == nil {
		for i, p := range posed.Points() {
			frame, _ := posed.Frame(v.carrier[i])
			poses[i] = voxel.Pose{Offset: p.Sub(v.rest[i]), Turn: maths.Orientation{X: frame.Direction(maths.XAxis),
				Y: frame.Direction(maths.YAxis), Z: frame.Direction(maths.ZAxis)}}
		}
	}
	v.move, v.at, v.poses = m, at, poses
	return poses
}
