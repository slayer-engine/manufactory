package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// walrusFlipperSpec says how one flipper is built along its axis: the
// palm, a flat web of skin, and five digits fanned out beyond the wrist.
// Every number is a length in metres, chosen for this body.
type walrusFlipperSpec struct {
	arm, wrist   float64
	palmCentre   float64
	palmHalf     maths.Vec
	digitStart   float64
	digitCentre  float64
	digitHalf    float64
	digitSpread  float64
	digitLengths [5]float64
}

// walrusDigitCount is the number of digits on every flipper.
const walrusDigitCount = 5

// walrusForeFlipper is the shape of a fore flipper: a long, narrow paddle.
var walrusForeFlipper = walrusFlipperSpec{
	arm: .12, wrist: .26, palmCentre: .42,
	palmHalf:   maths.V(.17, .04, .14),
	digitStart: .26, digitCentre: .20, digitHalf: .15, digitSpread: .14,
	digitLengths: [5]float64{.80, .95, 1, .95, .75},
}

// walrusHindFlipper is the shape of a hind flipper: shorter and broader,
// with the digits spread wider.
var walrusHindFlipper = walrusFlipperSpec{
	arm: .10, wrist: .20, palmCentre: .38,
	palmHalf:   maths.V(.20, .045, .17),
	digitStart: .20, digitCentre: .20, digitHalf: .17, digitSpread: .17,
	digitLengths: [5]float64{.75, .92, 1, .92, .72},
}

// walrusFlipper is the masses of one flipper running from root along
// direction: an arm that merges with the body, a flat palm and five digits.
func walrusFlipper(root, direction maths.Vec, spec walrusFlipperSpec) []walrusMass {
	axis := direction.Unit()
	masses := []walrusMass{
		walrusBlob(root.Add(axis.Scale(spec.arm)), maths.V(.20, .15, .16), .95),
		walrusPaddle(root.Add(axis.Scale(spec.palmCentre)), axis, spec.palmHalf, 1),
	}
	for digit := 0; digit < walrusDigitCount; digit++ {
		angle := (float64(digit) - 2) * spec.digitSpread
		cos, sin := math.Cos(angle), math.Sin(angle)
		fan := maths.V(axis.X*cos-axis.Z*sin, axis.Y, axis.X*sin+axis.Z*cos)
		reach := spec.digitCentre * spec.digitLengths[digit]
		centre := root.Add(axis.Scale(spec.digitStart)).Add(fan.Scale(reach))
		half := spec.digitHalf * spec.digitLengths[digit]
		masses = append(masses,
			walrusPaddle(centre, fan, maths.V(half, .026, .026), 1))
	}
	return masses
}

// walrusLimb is one flipper's root and direction in the rest pose. Fore
// flippers lie out to the side and a little back; hind flippers are turned
// forward under the rump, as a walrus holds them on land.
type walrusLimb struct {
	root, direction maths.Vec
	spec            walrusFlipperSpec
	hind            bool
}

// walrusLimbs is the four flippers, left side first.
func walrusLimbs() []walrusLimb {
	limbs := make([]walrusLimb, 0, 4)
	for _, side := range []float64{-1, 1} {
		limbs = append(limbs,
			walrusLimb{
				root:      maths.V(.43, -.26, side*.40),
				direction: maths.V(-.60, -.10, side*.80),
				spec:      walrusForeFlipper,
			},
			walrusLimb{
				root:      maths.V(-1.40, -.30, side*.26),
				direction: maths.V(.80, -.05, side*.60),
				spec:      walrusHindFlipper,
				hind:      true,
			})
	}
	return limbs
}

// walrusLimbSet is walrusLimbs made once, for the field to read at every
// point it is asked about.
var walrusLimbSet = walrusLimbs()

// walrusTrunk is the great barrel of the body, the rump, the tail and the
// web of skin that joins the tail to the hind flippers.
func walrusTrunk() []walrusMass {
	return []walrusMass{
		walrusBlob(maths.V(-.92, 0, 0), maths.V(.53, .42, .43), 1),
		walrusBlob(maths.V(-.28, 0, 0), maths.V(.61, .42, .45), 1),
		walrusBlob(maths.V(.42, 0, 0), maths.V(.56, .41, .43), 1),
		// The belly sags, so its lowest part is broad.
		walrusBlob(maths.V(-.20, -.30, 0), maths.V(.70, .14, .45), .8),
		walrusBlob(maths.V(-1.42, -.08, 0), maths.V(.30, .27, .30), .9),
		walrusBlob(maths.V(-1.74, -.14, 0), maths.V(.14, .07, .055), 1),
		walrusBlob(maths.V(-1.66, -.28, 0), maths.V(.22, .035, .26), .9),
	}
}

// walrusHead is the shoulders, neck and head, from the hump behind the
// neck to the broad muzzle pads, with brow ridges over the eyes.
func walrusHead() []walrusMass {
	masses := []walrusMass{
		walrusBlob(maths.V(.70, .07, 0), maths.V(.44, .38, .45), .9),
		walrusBlob(maths.V(.92, .10, 0), maths.V(.36, .31, .33), .85),
		walrusBlob(maths.V(1.20, .20, 0), maths.V(.25, .21, .24), 1),
		walrusBlob(maths.V(1.58, .19, 0), maths.V(.18, .09, .10), .9),
		walrusBlob(maths.V(1.40, -.06, 0), maths.V(.22, .09, .14), .85),
	}
	for _, side := range []float64{-1, 1} {
		masses = append(masses,
			walrusBlob(maths.V(1.36, .10, side*.14), maths.V(.22, .16, .17), .95),
			walrusBlob(maths.V(1.26, .30, side*.18), maths.V(.10, .05, .07), .8),
			walrusBlob(maths.V(1.60, .10, side*.12), maths.V(.22, .17, .15), 1))
	}
	return masses
}

// walrusLipCollars is the ring of lip that rises round each tusk where it
// leaves the upper jaw.
func walrusLipCollars() []walrusMass {
	const (
		ring   = 10
		radius = .064
		size   = .028
		exit   = .28
	)
	masses := make([]walrusMass, 0, 2*ring)
	for _, side := range []float64{-1, 1} {
		centre := walrusTuskPath(side, exit)
		for i := 0; i < ring; i++ {
			angle := 2 * math.Pi * float64(i) / ring
			offset := maths.V(radius*math.Cos(angle), 0, radius*math.Sin(angle))
			masses = append(masses, walrusBlob(centre.Add(offset),
				maths.V(size, size, size), 1))
		}
	}
	return masses
}

// walrusMasses is every mass of the body.
func walrusMasses() []walrusMass {
	masses := append(walrusTrunk(), walrusHead()...)
	masses = append(masses, walrusLipCollars()...)
	for _, limb := range walrusLimbSet {
		masses = append(masses, walrusFlipper(limb.root, limb.direction, limb.spec)...)
	}
	return masses
}
