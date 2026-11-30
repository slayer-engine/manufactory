package manufacture

import (
	"fmt"
	"maps"
	"math"
	"time"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/manufacture/geometry"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

func (solid mechanismSolid) validate() error {
	if _, known := mechanismFinishes[solid.Finish]; !known {
		return fmt.Errorf("unknown finish %q", solid.Finish)
	}
	positive := func(v float64) bool { return v >= .00001 && v <= 1000 }
	switch solid.Kind {
	case "box", "blade":
		if positive(solid.Size[0]) && positive(solid.Size[1]) && positive(solid.Size[2]) &&
			solid.Radius == 0 && solid.Bore == 0 && solid.Length == 0 && solid.SweepDeg == 0 {
			if solid.Kind == "box" && solid.Taper == 0 || solid.Kind == "blade" && solid.Taper >= .1 && solid.Taper <= 1 {
				return nil
			}
		}
	case "cylinder", "ring":
		if positive(solid.Radius) && positive(solid.Length) && solid.Size == [3]float64{} && solid.Taper == 0 {
			if solid.Kind == "cylinder" && solid.Bore == 0 && solid.SweepDeg == 0 ||
				solid.Kind == "ring" && positive(solid.Bore) && solid.Bore < solid.Radius-.00001 &&
					(solid.SweepDeg == 0 || solid.SweepDeg >= 1 && solid.SweepDeg <= 359) {
				return nil
			}
		}
	}
	return fmt.Errorf("invalid %q dimensions", solid.Kind)
}

func (solid mechanismSolid) skin(fine cut) surface {
	switch solid.Kind {
	case "box":
		x, y, z := solid.Size[0], solid.Size[1], solid.Size[2]
		return boxShape(x, y, z).skin(fine).placed(gadgetAt(0, -y/2, 0))
	case "blade":
		// The blade spans local +Y. Two closed foil sections allow taper
		// without introducing a separate constructor for a fan or prop.
		thick, span, chord := solid.Size[0], solid.Size[1], solid.Size[2]
		profile := [][2]float64{{0, -.5}, {.40, -.34}, {.5, -.10}, {.28, .28}, {0, .5}, {-.28, .28}, {-.5, -.10}, {-.40, -.34}}
		rings := make([][]maths.Vec, 2)
		for _, pt := range profile {
			rings[0] = append(rings[0], maths.V(pt[0]*thick, 0, pt[1]*chord))
			rings[1] = append(rings[1], maths.V(pt[0]*thick*solid.Taper, span, pt[1]*chord*solid.Taper))
		}
		return outwardMechanismSkin(geometry.Loft[face](rings))
	case "cylinder":
		r, z := solid.Radius, solid.Length/2
		profile := [][2]float64{{0, -z}, {r, -z}, {r, z}, {0, z}}
		return (roundProfile{turnedProfile{points: profile}}).skin(fine).
			placed(maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, math.Pi/2), 1))
	default:
		return solid.ring(fine)
	}
}

// ring builds a closed annular prism. A full ring shares its seam vertices;
// a cutaway sector has two independently closed radial ends.
func (solid mechanismSolid) ring(fine cut) surface {
	var skin surface
	count, sweep := fine.around, fullTurn
	cutaway := solid.SweepDeg != 0
	if cutaway {
		sweep = solid.SweepDeg * maths.Degree
	}
	if count < 12 {
		count = 12
	}
	corners := func(i int) [4]maths.Vec {
		if !cutaway && i == count {
			i = 0
		}
		angle := sweep * float64(i) / float64(count)
		sin, cos := math.Sincos(angle)
		outer := maths.V(solid.Radius*cos, solid.Radius*sin, -solid.Length/2)
		inner := maths.V(solid.Bore*cos, solid.Bore*sin, -solid.Length/2)
		deep := maths.V(0, 0, solid.Length)
		return [4]maths.Vec{outer, inner, inner.Add(deep), outer.Add(deep)}
	}
	for i := range count {
		p, q := corners(i), corners(i+1)
		for j := range p {
			next := (j + 1) % len(p)
			skin = geometry.Quad(skin, p[j], q[j], q[next], p[next])
		}
	}
	if cutaway {
		a, b := corners(0), corners(count)
		skin = geometry.Quad(skin, a[0], a[1], a[2], a[3])
		skin = geometry.Quad(skin, b[3], b[2], b[1], b[0])
	}
	return outwardMechanismSkin(skin)
}

func outwardMechanismSkin(skin surface) surface {
	if geometry.Volume(skin) < 0 {
		for i := range skin {
			skin[i][1], skin[i][2] = skin[i][2], skin[i][1]
		}
	}
	return skin
}

func mechanismBoxCorners(box maths.Box) [8]maths.Vec {
	var corners [8]maths.Vec
	for i := range corners {
		c := box.Min
		if i&1 != 0 {
			c.X = box.Max.X
		}
		if i&2 != 0 {
			c.Y = box.Max.Y
		}
		if i&4 != 0 {
			c.Z = box.Max.Z
		}
		corners[i] = c
	}
	return corners
}

func (part mechanismPart) swept() maths.Box {
	solid := part.solid
	radius := maths.V(solid.Radius, solid.Radius, solid.Length/2)
	switch solid.Kind {
	case "box", "blade":
		radius = mechanismVec(solid.Size).Scale(.5)
	}
	box := maths.NewBox(radius.Scale(-1), radius)
	if solid.Kind == "blade" {
		box.Min.Y = 0
		box.Max.Y *= 2
	}
	for i := len(part.frames) - 1; i >= 0; i-- {
		placement := part.frames[i]
		switch placement.joint.(type) {
		case assembly.Spin:
			// A local +Z spin preserves the axial interval.
			x := max(math.Abs(box.Min.X), math.Abs(box.Max.X))
			y := max(math.Abs(box.Min.Y), math.Abs(box.Max.Y))
			radius := math.Hypot(x, y)
			box = maths.NewBox(maths.V(-radius, -radius, box.Min.Z),
				maths.V(radius, radius, box.Max.Z))
		case assembly.SliderCrank:
			var radius float64
			for _, corner := range mechanismBoxCorners(box) {
				radius = max(radius, corner.Len())
			}
			radius += placement.travel
			high := maths.V(radius, radius, radius)
			box = maths.NewBox(high.Scale(-1), high)
		}
		box = transformed(box, placement.trans)
	}
	return box
}

func (view mechanismView) extent(seed) (maths.Box, error) { return view.bounds, nil }

func (view mechanismView) made(from seed) (good, error) { return view.madeAt(from, "quick") }

func (view mechanismView) madeAt(from seed, detail string) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	fine := cut{around: int(spacecraftValue("sides-" + detail))}
	finishes := gadgetFinishes()
	prototypes := map[mechanismSolid]shape.Shape{}
	made := good{extent: &view.bounds, native: make([]thing.Thing, 0, len(view.parts))}
	for _, part := range view.parts {
		mesh := prototypes[part.solid]
		if mesh == nil {
			skin := part.solid.skin(fine)
			formed, err := skin.shaded(geometry.Creased(skin))
			if err != nil {
				return good{}, fmt.Errorf("%s/%s: %w", view.name, part.path, err)
			}
			mesh = formed
			prototypes[part.solid] = mesh
		}
		made.native = append(made.native, thing.Thing{Shape: mesh, Material: finishes[mechanismFinishes[part.solid.Finish]], Motion: part.motion})
	}
	return made, nil
}

// PoseAt yields the same leaf poses used by the normal staging path.
func (view mechanismView) PoseAt(t time.Duration) (assembly.SolvedPose, error) {
	solved := assembly.SolvedPose{Time: t, Parts: make([]assembly.PosedPart, 0, len(view.parts))}
	for _, part := range view.parts {
		solved.Parts = append(solved.Parts, assembly.PosedPart{MeshID: part.path, Pose: part.motion.At(t)})
	}
	return solved, nil
}

func (view mechanismView) MountsAndBounds(t0, t1 time.Duration) (assembly.MountAndBounds, error) {
	if t0 > t1 {
		return assembly.MountAndBounds{}, fmt.Errorf("reversed assembly interval")
	}
	return assembly.MountAndBounds{Mounts: maps.Clone(view.mounts),
		Bounds: view.bounds, BoundKnown: true}, nil
}
