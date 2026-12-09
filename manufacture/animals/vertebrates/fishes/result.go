package fishes

import (
	"math"
	"sync"
	"time"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/shape"
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/manufactory/manufacture/branching"
)

// Group is one school prototype shared by its placements.
type Group struct {
	Mesh     *shape.MeshGroup
	Material *thing.Material
}

// Result holds a single fish's native parts, or ordered school groups.
type Result struct {
	Things    []thing.Thing
	Bounds    maths.Box
	HasBounds bool
	Groups    []Group
}

// Recipe owns the checked species and its requested representation.
type Recipe struct {
	name      string
	profile   fishSpecies
	options   FishOptions
	voxelLock sync.Mutex
	voxelFrom branching.Seed
	voxelFish []*fishBody
}

// Build constructs this fish from the caller's repeatable seed.
func (row *Recipe) Build(from branching.Seed) (Result, error) {
	return row.BuildAt(from, 0)
}

// BuildAt constructs a new pose from the same seed at scene time at.
func (row *Recipe) BuildAt(from branching.Seed, at time.Duration) (Result, error) {
	if row.options.School > 0 {
		return row.buildSchool(from, at)
	}
	var body *fishBody
	var err error
	if row.options.VoxelSculpt {
		var fish []*fishBody
		fish, err = row.voxelBodies(from, 1)
		if err == nil {
			body = fish[0]
		}
	} else {
		body, err = buildFish(fishPlan{name: row.name, species: row.profile, from: from})
	}
	if err != nil {
		return Result{}, err
	}
	if row.options.Bones {
		return body.bonesGood()
	}
	pose := body.strokeAt(body.plan.figure("amplitude"), at)
	if row.options.Glide {
		pose = body.stroke(body.plan.figure("glide"))
	}
	return body.fleshGood(pose, true)
}

const (
	picking = 0
	growing = 1
)

type fishRange struct{ least, most float64 }

// pick interpolates an authored scalar range by the supplied unit share.
func (of fishRange) pick(share float64) float64 { return of.least + (of.most-of.least)*share }

// count picks an integer from an inclusive authored range.
func (of fishRange) count(share float64) int {
	wide := of.most - of.least + 1
	return int(of.least + math.Min(math.Floor(share*wide), wide-1))
}

// positive checks whether a profile measurement is finite and above zero.
func positive(n float64) bool { return n > 0 && !math.IsInf(n, 0) }

// share checks whether a profile share lies in the closed unit interval.
func share(n float64) bool { return n >= 0 && n <= 1 }

// shares checks the three normalized channels of an authored colour.
func shares(v []float64) bool { return len(v) == 3 && share(v[0]) && share(v[1]) && share(v[2]) }

// Embedded returns an independent copy of the default species book.
func Embedded() []byte { return append([]byte(nil), fishRaw...) }
