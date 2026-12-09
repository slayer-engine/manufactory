package fishes

import (
	"fmt"
	"math"
	"reflect"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/maths/noise"
	"github.com/janearc/slayer/kernel/scene/shape"
	"github.com/janearc/slayer/kernel/scene/voxel"
	"github.com/janearc/slayer/manufactory/bioforms/skeleton"
	"github.com/janearc/slayer/manufactory/manufacture/branching"
)

type fishVoxelSkin struct {
	points  []maths.Vec
	faces   [][3]int
	weights [][]skeleton.Influence
	paint   fishVoxelPaint
}

// voxelBodies caches the last seeded batch for this recipe. Rendering
// shares each prototype and contours it only once, even as poses change.
func (row *Recipe) voxelBodies(from branching.Seed, count int) ([]*fishBody, error) {
	cacheable := reflect.ValueOf(from).Comparable()
	if cacheable {
		row.voxelLock.Lock()
		defer row.voxelLock.Unlock()
		if row.voxelFrom == from && len(row.voxelFish) == count {
			return row.voxelFish, nil
		}
	}
	bodies := make([]*fishBody, count)
	for index := range bodies {
		seed := from
		if row.options.School != 0 {
			seed = from.Sprout(growing, index)
		}
		body, err := buildFish(fishPlan{name: row.name, species: row.profile, from: seed})
		if err != nil {
			return nil, err
		}
		body.voxelSkin, err = body.contourSkin(row.options.School != 0)
		if err != nil {
			return nil, fmt.Errorf("%s voxel skin: %w", row.name, err)
		}
		bodies[index] = body
	}
	if cacheable {
		row.voxelFrom, row.voxelFish = from, bodies
	}
	return bodies, nil
}

// contourSkin extracts a voxel-contoured body mesh and binds it to the fish skeleton.
func (body *fishBody) contourSkin(school bool) (*fishVoxelSkin, error) {
	outline := body.outline
	pitch := outline.length / 64
	if school {
		pitch = outline.length / 42
	}
	// Sample a thin caudal stalk without increasing the resolution of all
	// thick-bodied species. The cap also bounds work for custom profiles.
	pitch = max(outline.length/110, min(pitch, .61*outline.stalkWidth))
	front, back := outline.x(0), outline.x(outline.tailAt+fishEnd)
	centre := maths.V(.5*(front+back), 0, 0)
	halfZ := .52*outline.width + fishKeelSize*outline.stalk
	dimensions := maths.V(math.Ceil((front-back)/pitch)+4,
		math.Ceil(outline.depth/pitch)+4, math.Ceil(2*halfZ/pitch)+4)
	grid, err := voxel.New(dimensions, pitch)
	if err != nil {
		return nil, err
	}
	cut, err := grid.FieldSurface(func(local maths.Vec) (float64, voxel.Voxel) {
		return outline.voxelDistance(local.Add(centre), front, back), 1
	}, 0)
	if err != nil {
		return nil, err
	}
	if len(cut) != 1 {
		return nil, fmt.Errorf("expected one painted contour, got %d", len(cut))
	}
	surface, ok := cut[0].Mesh.(*shape.Mesh)
	if !ok {
		return nil, fmt.Errorf("expected a triangle mesh from the voxel contour")
	}
	painted := fishVoxelPaint{base: body.plan.paint(),
		seed: uint64(body.plan.from.Draw(8, 0, 0) * (1 << 53))}
	skin := &fishVoxelSkin{
		points: make([]maths.Vec, len(surface.Vertices)), faces: surface.Faces,
		weights: make([][]skeleton.Influence, len(surface.Vertices)), paint: painted,
	}
	holders := body.holders()
	for index, point := range surface.Vertices {
		rest := point.Add(centre)
		skin.points[index] = rest
		skin.weights[index] = skeleton.Nearness(rest, holders)
	}
	return skin, nil
}

// voxelDistance evaluates the body's rounded cross section and keels at
// each voxel. The caudal cap retains the attachment for the ray-driven fin.
func (outline fishOutline) voxelDistance(point maths.Vec, front, back float64) float64 {
	share := outline.shareAt(point.X)
	ring := max(.0001, min(share, outline.tailAt))
	cap := max(.002, min(1, (outline.tailAt+fishEnd-share)/fishEnd))
	depth, width := outline.halfDepth(ring)*cap, outline.halfWidth(ring)*cap
	y := point.Y - (1-cap)*outline.spineY(outline.tailAt)
	z := max(0, math.Abs(point.Z)-outline.keel(ring, y)*cap)
	profile := math.Pow(math.Pow(math.Abs(y)/depth, fishRound)+math.Pow(z/width, fishRound), 1/fishRound)
	return max(point.X-front, back-point.X, (profile-1)*min(depth, width))
}

// pose deforms the rest-pose voxel skin vertices through the posed skeleton frames.
func (skin *fishVoxelSkin) pose(frames []skeleton.Frame) fishPart {
	moved := make([]maths.Vec, len(skin.points))
	for index, rest := range skin.points {
		moved[index] = skeleton.Carry(rest, frames, skin.weights[index])
	}
	return fishPart{look: "body", points: moved, rest: skin.points, faces: skin.faces, smooth: true}
}

// fishVoxelPaint preserves the species markings and adds individual
// countershading variation on the saved rest coordinates.
type fishVoxelPaint struct {
	base fishPaint
	seed uint64
}

// At returns the individually varied countershaded colour at rest-space point.
func (paint fishVoxelPaint) At(point maths.Vec) maths.Light {
	local := point.Scale(1 / paint.base.outline.length)
	tint := .94 + .12*noise.Stirred(paint.seed)
	low := noise.Gradient(paint.seed, 9*local.X, 15*local.Y, 17*local.Z)
	high := noise.Gradient(paint.seed+1, 52*local.X, 64*local.Y, 70*local.Z)
	return paint.base.At(point).Scale(tint * (1 + .075*low + .024*high))
}
