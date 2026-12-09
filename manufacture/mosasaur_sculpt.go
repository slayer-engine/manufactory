package manufacture

import (
	"fmt"
	"math"
	"sync"

	"github.com/janearc/slayer/kernel/maths"
	"github.com/janearc/slayer/kernel/scene/shape"
	"github.com/janearc/slayer/kernel/scene/thing"
	"github.com/janearc/slayer/kernel/scene/voxel"
)

// The sculpt uses a 20 mm voxel lattice with a 3 mm contour
// refinement tolerance across the connected exterior.
const (
	skinSculptPitch     = .020
	skinSculptTolerance = .003
	// The profiles overlap along this authored span behind the eye.
	skinOcciputStart = 3.60
	skinOcciputEnd   = 3.96
	// The contour filter softens the lighting on the rigid upper jaw.
	skinSculptNormalSmoothing = .9
)

var skinSculptRest = sync.OnceValues(func() (skinSolid, error) {
	return buildSkinSculpt(false)
})

var skinSwimSculptRest = sync.OnceValues(func() (skinSolid, error) {
	return buildSkinSculpt(true)
})

// exteriorPieces builds the voxel-sculpted continuous exterior skin piece when requested.
func (maker skinMaker) exteriorPieces() ([]skinPiece, error) {
	options := maker.options
	if !options.VoxelSculpt {
		return nil, nil
	}
	if (options.Part != "" && options.Part != MosasaurSkinAll) || maker.detailing() {
		return nil, fmt.Errorf("mosasaur skin: voxel sculpt needs the full animal without a detail patch")
	}
	rest := skinSculptRest
	if maker.fusedPaddles {
		rest = skinSwimSculptRest
	}
	solid, err := rest()
	if err != nil {
		return nil, fmt.Errorf("mosasaur skin: contour voxel sculpt: %w", err)
	}
	// The retained rig is rigid forward of x=2.12. The same continuous
	// binding carries the shoulder and aft skin without a mesh join.
	bind := maker.axialWithLip
	if options.GularAttachment && maker.gape > .035 {
		bind = maker.gularExteriorBind
	}
	return []skinPiece{{solid: solid, bind: maker.orbitalBind(bind), closed: true,
		material: skinSculptMaterial}}, nil
}

// buildSkinSculpt contours the combined body, skull and optional fused paddles into a mesh.
func buildSkinSculpt(fusePaddles bool) (skinSolid, error) {
	low, high := maths.V(-5.90, -.70, -.64), maths.V(skinSkullTip+.10, .66, .64)
	var paddles []sculptPaddle
	if fusePaddles {
		paddles = sculptPaddles()
		low.Y, low.Z, high.Z = -1.20, -1.90, 1.90
	}
	centre := low.Add(high).Scale(.5)
	span := high.Sub(low).Scale(1 / skinSculptPitch)
	dims := maths.V(math.Ceil(span.X)+2, math.Ceil(span.Y)+2, math.Ceil(span.Z)+2)
	grid, err := voxel.New(dims, skinSculptPitch)
	if err != nil {
		return skinSolid{}, err
	}
	body := skinBodyLoft(skinBodyFront, skinBodyBack, skinBodyStep, 0, [2]float64{.05, .08})
	skull := skinSkullLoft()
	parts, err := grid.FieldSurfaceWith(func(delta maths.Vec) (float64, voxel.Voxel) {
		point := delta.Add(centre)
		distance := max(math.Abs(point.Z)-.64, -.70-point.Y, point.Y-.66)
		if distance < .08 {
			distance = sculptSkinDistance(point, body, skull)
		}
		for _, paddle := range paddles {
			distance = paddle.join(distance, point)
		}
		return distance, 1
	}, voxel.FieldFinish{Tolerance: skinSculptTolerance, Smoothing: skinSculptNormalSmoothing})
	if err != nil {
		return skinSolid{}, err
	}
	if len(parts) != 1 {
		return skinSolid{}, fmt.Errorf("expected one exterior contour, got %d", len(parts))
	}
	contour, ok := parts[0].Mesh.(*shape.Mesh)
	if !ok {
		return skinSolid{}, fmt.Errorf("expected a triangle mesh, got %T", parts[0].Mesh)
	}
	points := make([]maths.Vec, len(contour.Vertices))
	for index, point := range contour.Vertices {
		points[index] = point.Add(centre)
	}
	return skinSolid{points: points, faces: contour.Faces, normals: contour.Normals}, nil
}

// sculptSkinDistance blends the body and skull distance fields across the occiput transition.
func sculptSkinDistance(point maths.Vec, body, skull skinLoft) float64 {
	if point.X <= skinOcciputStart {
		return body.sculptDistance(point, sculptShoulder)
	}
	if point.X >= skinOcciputEnd {
		return skull.sculptDistance(point, sculptCranium)
	}
	// Continue the skull profile through the transition. Its old closed
	// rear cap would pull the profile flat behind the eye.
	skull.ends[0], skull.round[0] = skinOcciputStart, 0
	blend := skinStep(skinOcciputStart, skinOcciputEnd, point.X)
	neck := body.sculptDistance(point, sculptShoulder)
	head := skull.sculptDistance(point, sculptCranium)
	return neck + (head-neck)*blend
}

// sculptHeadNormals carries the filtered voxel normals through the skull
// rotation and the lip deformation. The neck uses its posed triangle normals.
func (solid skinSolid) sculptHeadNormals(posed, normals []maths.Vec, bind func(maths.Vec) maths.Vec) {
	const fadeEnd = 4.10
	const probe = .025
	anchor := maths.V(skinSkullTip, 0, 0)
	origin := bind(anchor)
	forward := bind(anchor.Add(maths.XAxis.Scale(probe))).Sub(origin)
	scale := forward.Len() / probe
	forward = forward.Unit()
	up := bind(anchor.Add(maths.YAxis.Scale(probe))).Sub(origin).Unit()
	across := bind(anchor.Add(maths.ZAxis.Scale(probe))).Sub(origin).Unit()
	for index, point := range solid.points {
		if point.X <= skinOcciputEnd {
			continue
		}
		rest := solid.normals[index]
		filtered := forward.Scale(rest.X).Add(up.Scale(rest.Y)).Add(across.Scale(rest.Z))
		blend := skinStep(skinOcciputEnd, fadeEnd, point.X)
		offset := point.Sub(anchor).Scale(scale)
		rigid := origin.Add(forward.Scale(offset.X)).Add(up.Scale(offset.Y)).Add(across.Scale(offset.Z))
		motion := skinStep(.001, .008, posed[index].Sub(rigid).Len())
		if motion > 0 {
			warped := skinLipNormal(point, rest, bind)
			if warped != (maths.Vec{}) {
				filtered = filtered.Scale(1 - motion).Add(warped.Scale(motion))
			}
		}
		normals[index] = normals[index].Unit().Scale(1 - blend).Add(filtered.Scale(blend))
	}
}

// skinLipNormal warps two small in-surface tangents and finds their
// perpendicular. The symmetric probes preserve the direction under shear.
func skinLipNormal(point, normal maths.Vec, bind func(maths.Vec) maths.Vec) maths.Vec {
	const probe = .002
	axis := maths.Up
	if math.Abs(normal.Dot(axis)) > .94 {
		axis = maths.XAxis
	}
	first := axis.Cross(normal).Unit()
	second := normal.Cross(first).Unit()
	first, second = first.Scale(probe), second.Scale(probe)
	across := bind(point.Add(first)).Sub(bind(point.Sub(first)))
	along := bind(point.Add(second)).Sub(bind(point.Sub(second)))
	return across.Cross(along).Unit()
}

// sculptDistance samples the same key sections as the parametric loft.
// It measures along the radial line to the superellipse, then moves the
// boundary by the sculpt's local displacement before closing the ends.
func (loft skinLoft) sculptDistance(point maths.Vec, relief func(skinSample) float64) float64 {
	low, high := min(loft.ends[0], loft.ends[1]), max(loft.ends[0], loft.ends[1])
	along := max(low, min(high, point.X))
	section := skinBlend(loft.keys, along)
	share := loft.shrink(along)
	radius := point.Sub(maths.V(point.X, section[skinKeyCentre], 0))
	vertical := section[skinKeyUp]
	if radius.Y < 0 {
		vertical = section[skinKeyDown]
	}
	power := section[skinKeyPower]
	up := math.Pow(math.Abs(radius.Y)/vertical, power)
	side := math.Pow(math.Abs(radius.Z)/section[skinKeyHalf], power)
	scaledRadius := math.Pow(up+side, 1/power)
	axial := max(low-point.X, point.X-high)
	if scaledRadius == 0 {
		return max(axial, -share*min(vertical, section[skinKeyHalf]))
	}
	reach := radius.Len()
	baseRadius := radius.Scale(share / scaledRadius)
	distance := reach - baseRadius.Len()
	// Relief has no effect on the zero set beyond this band.
	if math.Abs(distance) < .12 {
		base := baseRadius.Add(maths.V(along, section[skinKeyCentre], 0))
		distance -= share * relief(skinSample{point: base, out: radius.Scale(1 / reach), along: along})
	}
	return max(axial, distance)
}

// sculptShoulder adds authored soft tissue in metres. The neck tapers
// under the jaw hinge and the pectoral mass rises into the paddle root.
func sculptShoulder(sample skinSample) float64 {
	point := sample.point
	shoulder := maths.V((point.X-1.42)/.46, (point.Y+.14)/.24, (math.Abs(point.Z)-.40)/.20)
	neck := (point.X - 3.78) / .26
	return skinBodyForm(sample) + .034*math.Exp(-shoulder.Dot(shoulder)) -
		.033*math.Exp(-neck*neck)*skinStep(-.25, -.9, sample.out.Y)
}

// sculptCranium retains the socket and nostril landmarks and raises the brow.
func sculptCranium(sample skinSample) float64 {
	point := sample.point
	height := skinEyeY + .035
	lateral := skinSurfaceLateral(skinSkullKeys, skinEyeX, height)
	brow := maths.V((point.X-skinEyeX)/.080, (point.Y-height)/.027,
		(math.Abs(point.Z)-lateral)/.052)
	return skinSkullLandmarks(point) + .019*math.Exp(-brow.Dot(brow))
}

var skinSculptMaterial = &thing.Material{Name: "mosasaur sculpted exterior",
	Texture: skinSculptCoat{}, Colour: skinFlankColour, Gloss: skinExteriorGloss, Satin: .5}

// skinSculptCoat retains the existing material lookup in rest space.
type skinSculptCoat struct{}

// oralAt reports whether rest-space point lies on the mouth lining.
func (skinSculptCoat) oralAt(point maths.Vec) bool {
	return point.X >= skinBodyFront && (skinHeadCoat{}).oralAt(point)
}

// At returns the sculpted exterior coat colour at rest-space point.
func (skinSculptCoat) At(point maths.Vec) maths.Light {
	if point.X < skinBodyFront {
		body := (skinBodyCoat{}).At(point)
		return sculptPaddleCoat(point, body)
	}
	return (skinHeadCoat{}).At(point)
}
