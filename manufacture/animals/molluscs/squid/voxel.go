package squid

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// buildVoxelRest samples the same mantle, fins and arms into one contour.
// The repose cage and rest-space chromatophore paint remain shared.
func buildVoxelRest(anatomy Anatomy) (*shape.Mesh, error) {
	const pitch = .032
	grid, err := voxel.New(maths.V(122, 38, 46), pitch)
	if err != nil {
		return nil, err
	}
	field := restField(anatomy)
	parts, err := grid.FieldSurface(func(point maths.Vec) (float64, voxel.Voxel) {
		return field(point), 1
	}, 0)
	if err != nil {
		return nil, err
	}
	if len(parts) != 1 {
		return nil, fmt.Errorf("squid: expected one painted voxel contour")
	}
	raw, ok := parts[0].Mesh.(*shape.Mesh)
	if !ok {
		return nil, fmt.Errorf("squid: expected an indexed voxel contour")
	}
	closed, err := shape.NewMesh(raw.Vertices, raw.Faces, raw.Normals, true)
	if err != nil {
		return nil, err
	}
	if !closed.Closed() {
		return nil, fmt.Errorf("squid: voxel contour is open")
	}
	return closed, nil
}
