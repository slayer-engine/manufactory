package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
)

// HarborSealPose describes the bend used to build the detailed rig's trunk.
type HarborSealPose struct {
	Stroke float64
}

// sealEase is a share clamped to nought to one and eased, so that it has
// no slope at either end.
func sealEase(value float64) float64 {
	value = math.Max(0, math.Min(1, value))
	return value * value * (3 - 2*value)
}

// sealSection locates an elliptical cross section along the seal's X axis.
// Dimensions are artistic choices in metres for a roughly 1.7 m animal.
type sealSection struct{ x, y, width, height float64 }

var harborSealProfile = []sealSection{
	{-0.84, -0.020, 0.029, 0.038},
	{-0.75, -0.010, 0.060, 0.066},
	{-0.63, -0.003, 0.112, 0.105},
	{-0.48, 0.002, 0.174, 0.159},
	{-0.28, 0.007, 0.224, 0.205},
	{-0.06, 0.019, 0.242, 0.222},
	{0.14, 0.039, 0.223, 0.205},
	{0.30, 0.052, 0.179, 0.172},
	{0.43, 0.060, 0.130, 0.134},
	{0.54, 0.082, 0.127, 0.130},
	{0.64, 0.084, 0.114, 0.110},
	{0.73, 0.056, 0.089, 0.075},
	{0.79, 0.048, 0.066, 0.051},
	{0.82, 0.049, 0.027, 0.028},
	{0.83, 0.053, 0.005, 0.008},
}

// sealPiece is one part of the seal: rings lofted into a smooth skin in a
// material, set at a place. It returns the error of the shading.
func sealPiece(rings [][]maths.Vec, material *thing.Material, at maths.Subspace) (thing.Thing, error) {
	loft := alfaLoft{rings: rings}
	skin := loft.skin(cut{})
	solid, err := skin.shaded(loft.normals(skin))
	return thing.Thing{Shape: solid, Material: material, Motion: thing.Still(at)}, err
}

// bend moves a point of the body as the pose's Stroke bends it: sideways
// and turned, more the further aft of the shoulders, which stay settled.
func (pose HarborSealPose) bend(point maths.Vec) maths.Vec {
	// The shoulders stay settled. Lateral excursion builds down the
	// lumbar spine, and each cross section stays square to the spine.
	aft := math.Max(0, (0.27-point.X)/1.11)
	lateral := pose.Stroke * 0.19 * aft * aft
	yaw := math.Atan(pose.Stroke * 0.38 * aft / 1.11)
	return maths.V(point.X+point.Z*math.Sin(yaw), point.Y,
		lateral+point.Z*math.Cos(yaw))
}

// body is the rings of the body: the profile subdivided, then bent by the
// pose.
func (pose HarborSealPose) body() [][]maths.Vec {
	const subdivisions = 4
	profile := harborSealProfile
	rings := make([][]maths.Vec, 0, (len(profile)-1)*subdivisions+1)
	for index := 0; index < len(profile)-1; index++ {
		before := profile[max(0, index-1)]
		low, high := profile[index], profile[index+1]
		after := profile[min(len(profile)-1, index+2)]
		for step := range subdivisions {
			share := float64(step) / subdivisions
			section := sealSection{
				x:      low.x + (high.x-low.x)*share,
				y:      alfaHermite(before.y, low.y, high.y, after.y, share),
				width:  alfaHermite(before.width, low.width, high.width, after.width, share),
				height: alfaHermite(before.height, low.height, high.height, after.height, share),
			}
			rings = append(rings, pose.bodyRing(section))
		}
	}
	return append(rings, pose.bodyRing(profile[len(profile)-1]))
}

// bodyRing is the ring round the body at one section, bent by the pose.
func (pose HarborSealPose) bodyRing(section sealSection) []maths.Vec {
	return sealRing(maths.V(section.x, section.y, 0), maths.V(0, section.height, 0),
		maths.V(0, 0, section.width), pose.bend)
}

// sealRing is a ring of corners round an ellipse at a centre, with up and
// across its semi-axes, each corner moved by bend.
func sealRing(centre, up, across maths.Vec, bend func(maths.Vec) maths.Vec) []maths.Vec {
	const corners = 24
	ring := make([]maths.Vec, corners)
	for index := range ring {
		sine, cosine := math.Sincos(2 * math.Pi * float64(index) / corners)
		ring[index] = bend(centre.Add(up.Scale(cosine)).Add(across.Scale(sine)))
	}
	return ring
}
