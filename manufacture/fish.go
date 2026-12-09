package manufacture

import (
	"time"

	"github.com/janearc/slayer/kernel/scene/shape"
	"github.com/janearc/slayer/manufactory/manufacture/animals/vertebrates/fishes"
)

var fishRaw = fishes.Embedded()

type fishRow struct{ recipe *fishes.Recipe }

// owner is the package that builds the fishes.
func (fishRow) owner() string { return packagePath[fishes.Recipe]() }

// made builds the selected fish form from the validated seed.
func (row fishRow) made(from seed) (good, error) {
	return row.madeAtTime(from, "", 0)
}

// madeAtTime builds the selected fish form from seed at scene time at.
func (row fishRow) madeAtTime(from seed, _ string, at time.Duration) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	if row.recipe == nil {
		return good{}, errKind
	}
	result, err := row.recipe.BuildAt(from, at)
	if err != nil {
		return good{}, err
	}
	if len(result.Groups) > 0 {
		made := good{dressed: looks{}, groups: map[slot]*shape.MeshGroup{}}
		for i, group := range result.Groups {
			made.groups[slot(i)] = group.Mesh
			made.dressed[slot(i)] = group.Material
		}
		return made, nil
	}
	made := good{native: result.Things}
	if result.HasBounds {
		made.extent = &result.Bounds
	}
	return made, nil
}
