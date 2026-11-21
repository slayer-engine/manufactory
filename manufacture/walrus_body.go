package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

// walrusDigitCount is the number of digits on every flipper.
const walrusDigitCount = 5

// walrusRest is the walrus skeleton at rest, laid out once. The hide is
// built over it, and the face's landmarks are placed in its skull's frame.
var walrusRest = walrusSkeleton()

// walrusFrame is the skull's frame at rest.
var walrusFrame = walrusSkullOf(walrusRest)

// walrusSkullOf is the frame of the skull of the skeleton given.
func walrusSkullOf(body *skeleton) walrusSkullFrame {
	skull, _ := body.bones[body.index["skull"]].form.(walrusCranium)
	return skull.frame
}

// walrusCanineOf is the tusk on one side of the skeleton at rest.
func walrusCanineOf(side float64) walrusCanine {
	canine, _ := walrusRest.bones[walrusRest.index["tusk "+walrusSideName(side)]].form.(walrusCanine)
	return canine
}

// walrusHeadMasses is the soft parts of the head laid in the skull's
// frame: the two broad muzzle pads below the nostrils and their cheeks,
// the bridge of the nose, the brow over each eye and the lower lip and
// chin under the pads. Sizes chosen.
func walrusHeadMasses(frame walrusSkullFrame) []walrusMass {
	masses := []walrusMass{
		walrusBlob(frame.at(.92, 0, -.04), maths.V(.14, .06, .09), .85),
		walrusBlob(frame.at(.72, 0, .24), maths.V(.13, .05, .09), .85),
	}
	for _, side := range []float64{-1, 1} {
		masses = append(masses,
			walrusBlob(frame.at(.98, side*.085, .10), maths.V(.10, .11, .10), 1),
			walrusBlob(frame.at(.88, side*.12, .12), maths.V(.12, .10, .10), .9),
			walrusBlob(frame.at(.47, side*.15, -.10), maths.V(.07, .04, .06), .8))
	}
	masses = append(masses, walrusLids()...)
	return append(masses, walrusLipCollars()...)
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

// walrusMasses is every mass of the body: the volume swept along the
// axis, the flesh of the four flippers on their bones, and the head's.
func walrusMasses() []walrusMass {
	masses := walrusAxialMasses(walrusStations(walrusRest))
	masses = append(masses, walrusLimbMasses(walrusRest)...)
	return append(masses, walrusHeadMasses(walrusFrame)...)
}

// walrusRayLines is the middle line of every ray of every flipper at
// rest, from the base of its palm or sole bone to the web's rim: four
// flippers, fore then hind on the left, then the right.
var walrusRayLines = walrusFlipperRays(walrusRest)

// walrusFlipperRays is the rays of the four flippers of the skeleton.
func walrusFlipperRays(body *skeleton) [][walrusDigitCount][]maths.Vec {
	var flippers [][walrusDigitCount][]maths.Vec
	for _, side := range []float64{-1, 1} {
		name := walrusSideName(side)
		flippers = append(flippers,
			walrusRayLinesOf(body, "metacarpal", "fore", name, walrusForeDigits),
			walrusRayLinesOf(body, "metatarsal", "hind", name, walrusHindDigits))
	}
	return flippers
}

// walrusRayLinesOf is the five rays of one flipper as lines of points.
func walrusRayLinesOf(body *skeleton, palm, kind, side string,
	digits [walrusDigitCount][]float64) [walrusDigitCount][]maths.Vec {
	var rays [walrusDigitCount][]maths.Vec
	for ray := 1; ray <= walrusDigitCount; ray++ {
		for _, name := range walrusRayNames(palm, kind, side, ray, digits) {
			from, to := walrusBoneLine(body, name)
			if len(rays[ray-1]) == 0 {
				rays[ray-1] = append(rays[ray-1], from)
			}
			rays[ray-1] = append(rays[ray-1], to)
		}
		line := rays[ray-1]
		end, before := line[len(line)-1], line[len(line)-2]
		rays[ray-1] = append(line, end.Add(end.Sub(before).Unit().Scale(walrusWebRim)))
	}
	return rays
}

// walrusLineDistance is how far p lies from a line of points.
func walrusLineDistance(p maths.Vec, line []maths.Vec) float64 {
	nearest := math.Inf(1)
	for i := 1; i < len(line); i++ {
		nearest = math.Min(nearest, walrusSegmentDistance(p, line[i-1], line[i]))
	}
	return nearest
}

// walrusLimbShare is how much of a flipper's own skin there is at p: one
// on and between its rays, nought on the body away from them. The hide's
// colour uses it to darken the flippers.
func walrusLimbShare(p maths.Vec) float64 {
	const near, far = .05, .11
	nearest := math.Inf(1)
	for _, flipper := range walrusRayLines {
		for _, ray := range flipper {
			nearest = math.Min(nearest, walrusLineDistance(p, ray))
		}
	}
	return 1 - maths.Smooth(near, far, nearest)
}
