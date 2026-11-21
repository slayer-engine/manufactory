package manufacture

import (
	"fmt"
	"math"
	"sync"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/mesh"
	"github.com/janearc/slayer/scene/thing"
)

// The vertebral column by region. Counts: seven cervicals (the rule for
// mammals, and the seven the Idaho Virtual Museum's killer whale specimen
// shows as Cervical 1 to 7), ten thoracics and twelve lumbars (that
// specimen's Thoracic 1 to 10 and Lumbar 1 to 12, and its ten ribs a
// side), and caudals to make 53 in all, the total Buchholtz and Schur
// (2004, figure 7) give for Orcinus orca AMNH 34276. The caudal count is
// derived, not read. The relative lengths are chosen: short fused-looking
// cervicals, the lumbars and first caudals longest, the fluke caudals
// small.
var orcaRegions = []skeleton.Region{
	skeleton.NewRegion("C", 7, .022, .022),
	skeleton.NewRegion("T", 10, .070, .085),
	skeleton.NewRegion("L", 12, .110, .120),
	skeleton.NewRegion("Ca", 24, .125, .035),
}

// Where the column runs, chosen: from the occipital condyle at the back
// of the skull to the last caudal at the flukes' notch, high in the body
// as a whale's spine is, falling to the middle of the tail stock.
const (
	orcaCondyleX     = 1.85  // x of the occipital condyle
	orcaColumnEnd    = -2.58 // x where the last caudal ends
	orcaSpineHigh    = .30   // spine's height in the chest, in half heights
	orcaSpineLow     = .04   // its height in the tail stock, in half heights
	orcaSpineFall    = -.60  // x behind which the spine begins to fall
	orcaSpineLowest  = -2.40 // x where it has fallen
	orcaCentrumShare = .12   // a vertebral body's half thickness, of trunk's
	orcaCentrumLeast = .008  // the thinnest a vertebral body is drawn
)

// orcaSpinePath is the column's path: the point a share of the way from
// the condyle to the last caudal, and a vertebral body's half thickness.
func orcaSpinePath(share float64) (maths.Vec, float64) {
	x := orcaCondyleX + share*(orcaColumnEnd-orcaCondyleX)
	s := orcaTrunkProfile().at(x)
	lift := orcaSpineLow + (orcaSpineHigh-orcaSpineLow)*
		orcaStep(orcaSpineLowest, orcaSpineFall, x)
	thick := math.Max(orcaCentrumShare*math.Min(s.high, s.wide),
		orcaCentrumLeast)
	return maths.V(x, s.centre+lift*s.high, 0), thick
}

// The skull, chosen: a condylobasal length of 1.14 m, under a fifth of
// the body, with the braincase behind and the rostrum and the paired
// mandibles before it, so that the eye lies at the side of the
// braincase, in its orbit, above the gape's corner and ahead of the
// mandible's joint. No skull length from a source was reachable.
const (
	orcaCraniumFront = 2.30 // x where the braincase gives way to the rostrum
	orcaCraniumThick = .16  // half thickness of the braincase at the back
	orcaRostrumTip   = 2.99 // x of the rostrum's tip
	orcaRostrumRoot  = .05  // height of the rostrum's root
	orcaRostrumLow   = -.07 // height of its tip
	orcaRostrumThick = .08  // its half thickness at the root
	orcaJawBack      = 1.98 // x of the mandible's joint
	orcaJawLow       = -.20 // height of the mandible's joint
	orcaJawApart     = .26  // distance of each joint from the midline
	orcaJawTipLow    = -.12 // height of the mandibles' tips
	orcaJawTipApart  = .03  // distance of each tip from the midline
	orcaJawThick     = .05  // half thickness of a mandible at its joint
	orcaFineThick    = .02  // half thickness of a slender bone's tip
)

// orcaSkull adds the braincase, at the root of the skeleton, and the
// rostrum and the two mandibles jointed to it.
func orcaSkull(bones *skeleton.Skeleton) error {
	condyle, _ := orcaSpinePath(0)
	front := maths.V(orcaCraniumFront, condyle.Y, 0)
	if err := bones.Add("cranium", "", condyle, front, orcaCraniumThick,
		.8*orcaCraniumThick); err != nil {
		return err
	}
	if err := bones.Add("rostrum", "cranium",
		maths.V(orcaCraniumFront-.02, orcaRostrumRoot, 0),
		maths.V(orcaRostrumTip, orcaRostrumLow, 0), orcaRostrumThick,
		orcaFineThick); err != nil {
		return err
	}
	for _, side := range orcaSides {
		err := bones.Add("mandible-"+side.name, "cranium",
			maths.V(orcaJawBack, orcaJawLow, side.sign*orcaJawApart),
			maths.V(orcaRostrumTip-.02, orcaJawTipLow,
				side.sign*orcaJawTipApart), orcaJawThick, orcaFineThick)
		if err != nil {
			return err
		}
	}
	return nil
}

// The teeth in the bone: twelve in each half of each jaw, within the
// "10-12 large, recurved teeth in each half of both jaws" of the
// OBIS-SEAMAP species page and the 10 to 14 a quadrant of Heyning and
// Dahlheim (1988). Their spacing, length and lean are chosen.
const (
	orcaToothCount  = 12   // teeth in each half of each jaw
	orcaToothFirst  = .22  // share of the jaw's length to the rearmost tooth
	orcaToothLast   = .92  // share to the foremost
	orcaToothLong   = .055 // length of a tooth's crown and root together
	orcaToothThick  = .011 // half thickness of a tooth at its root
	orcaToothCurve  = .30  // how far a tooth leans back, of its length
	orcaToothOutset = .7   // how far out on the jaw a row lies, of its thickness
)

// orcaToothRow adds a row of teeth along jaw on side, each set into the
// bone's outer edge and pointing toward rise (up for the lower row,
// down for the upper), named after the side and row, as
// right-lower-tooth-3.
func orcaToothRow(bones *skeleton.Skeleton, jaw, row string,
	side orcaSide, rise float64,
) error {
	out := maths.V(0, 0, side.sign)
	bone := bones.Bone(orcaMust(bones, jaw))
	way := bone.Tail().Sub(bone.Head())
	for n := 0; n < orcaToothCount; n++ {
		share := orcaToothFirst + (orcaToothLast-orcaToothFirst)*
			float64(n)/float64(orcaToothCount-1)
		head, tail := bone.Thickness()
		thick := head + share*(tail-head)
		root := bone.Head().Add(way.Scale(share)).
			Add(out.Scale(orcaToothOutset * thick)).
			Add(maths.V(0, rise*thick, 0))
		tip := root.Add(maths.V(-orcaToothCurve*orcaToothLong,
			rise*orcaToothLong, 0))
		name := fmt.Sprintf("%s-%s-tooth-%d", side.name, row, n+1)
		if err := bones.Add(name, jaw, root, tip, orcaToothThick,
			orcaToothThick/3); err != nil {
			return err
		}
	}
	return nil
}

// orcaToothRows adds the four rows: up from each mandible, down from
// each side of the rostrum.
func orcaToothRows(bones *skeleton.Skeleton) error {
	for _, side := range orcaSides {
		if err := orcaToothRow(bones, "mandible-"+side.name, "lower", side,
			1); err != nil {
			return err
		}
		if err := orcaToothRow(bones, "rostrum", "upper", side,
			-1); err != nil {
			return err
		}
	}
	return nil
}

// orcaSide is one side of the animal: its name and the sign of z there.
type orcaSide struct {
	name string
	sign float64
}

// orcaSides are the right (z positive) and the left.
var orcaSides = []orcaSide{{"right", 1}, {"left", -1}}

// orcaSkeletonOnce builds the rest skeleton once; it is shared after.
var (
	orcaSkeletonOnce   sync.Once
	orcaSkeletonShared *skeleton.Skeleton
	orcaSkeletonErr    error
)

// orcaSkeleton is the animal's rest skeleton: skull, column, the
// processes of the vertebrae, ribs and sternum, the flippers' bones and
// the pelvic vestiges. There is no hind limb, and no bone in the dorsal
// fin or the flukes, which are fibrous.
func orcaSkeleton() (*skeleton.Skeleton, error) {
	orcaSkeletonOnce.Do(func() {
		bones := skeleton.New()
		for _, add := range []func(*skeleton.Skeleton) error{orcaSkull,
			orcaToothRows, orcaColumn, orcaProcesses, orcaRibs,
			orcaFlippers, orcaPelvis} {
			if err := add(bones); err != nil {
				orcaSkeletonErr = fmt.Errorf("orca skeleton: %w", err)
				return
			}
		}
		orcaSkeletonShared = bones
	})
	return orcaSkeletonShared, orcaSkeletonErr
}

// orcaColumn adds the vertebrae, the first jointed to the skull.
func orcaColumn(bones *skeleton.Skeleton) error {
	return bones.Column("cranium", orcaRegions, orcaSpinePath)
}

// orcaBoneMaterial is dry bone: pale, matte, its colour chosen.
func orcaBoneMaterial() *thing.Material {
	return &thing.Material{Name: "orca bone",
		Colour: maths.RGB(.62, .58, .50)}
}

// OrcaClean05Bones is the animal's skeleton alone, at rest, every bone
// a closed spindle of its own: a study of what the skin lies over.
func OrcaClean05Bones(at maths.Subspace) ([]thing.Thing, error) {
	bones, err := orcaSkeleton()
	if err != nil {
		return nil, err
	}
	points, faces := bones.Mesh(bones.Frames(skeleton.Pose{}))
	normals := orcaVertexNormals(points, faces)
	drawn, err := mesh.New(points, faces, normals, true)
	if err != nil {
		return nil, err
	}
	return []thing.Thing{{Shape: drawn, Material: orcaBoneMaterial(),
		Motion: thing.Still(at)}}, nil
}
