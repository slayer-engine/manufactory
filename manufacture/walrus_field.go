package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

const (
	// walrusSocketRadius is the width of the pit in the upper jaw that
	// each tusk stands in, a little wider than the tusk.
	walrusSocketRadius = .048
	// walrusSocketStart and walrusSocketDepth are where along the tusk's
	// length, as shares of it, the pit begins, just inside the bone's
	// edge, and ends, out past the lip.
	walrusSocketStart = .15
	walrusSocketDepth = .36
	// walrusSocketSamples is how many straight pieces stand for the tusk's
	// curve when the pit is cut.
	walrusSocketSamples = 5
	// walrusCarve is how hard a pit cuts, in field units; enough to open
	// the hide to the air.
	walrusCarve = .9
)

// walrusEyeSocket is where the hide dips round each eye: over the orbit,
// at the narrow waist of the skull behind the cheek arch, high on the side
// of the head. Placed in the skull's frame; chosen.
func walrusEyeSocket(side float64) maths.Vec {
	return walrusFrame.at(.47, side*.205, -.05)
}

// walrusNostril is where each nostril opens on the top of the muzzle,
// over the front of the premaxilla.
func walrusNostril(side float64) maths.Vec {
	return walrusFrame.at(1.02, side*.045, -.06)
}

// walrusEar is the pit where an ear would open, behind the eye over the
// braincase; the walrus has no pinna.
func walrusEar(side float64) maths.Vec {
	return walrusFrame.at(.12, side*.20, -.03)
}

// walrusPit is a round dip of the given width and depth at centre.
func walrusPit(p, centre maths.Vec, width, depth float64) float64 {
	far := p.Sub(centre).Len() / width
	return depth * math.Exp(-far*far)
}

// walrusSockets cuts the pits the tusks stand in. Each pit follows the
// curve of its tusk from inside the jaw out to where the lip folds round.
func walrusSockets(p maths.Vec) float64 {
	const (
		nearT, reachZ = .40, .30
	)
	if t, _, _ := walrusFrame.local(p); t < nearT || math.Abs(p.Z) > reachZ {
		return 0
	}
	side := 1.
	if p.Z < 0 {
		side = -1
	}
	nearest := math.Inf(1)
	last := walrusTuskPath(side, walrusSocketStart)
	for i := 1; i <= walrusSocketSamples; i++ {
		share := float64(i) / walrusSocketSamples
		next := walrusTuskPath(side,
			walrusSocketStart+(walrusSocketDepth-walrusSocketStart)*share)
		nearest = math.Min(nearest, walrusSegmentDistance(p, last, next))
		last = next
	}
	far := nearest / walrusSocketRadius
	return walrusCarve * math.Exp(-far*far)
}

// walrusMouth cuts the line of the mouth between the upper lip pads and
// the lower lip, from the corner of the mouth forward under the pads, in
// the skull's frame.
func walrusMouth(p maths.Vec) float64 {
	const (
		start, end  = .70, 1.40
		drop, width = .205, .014
		half, depth = .25, .20
	)
	t, side, down := walrusFrame.local(p)
	if t < start || t > end || math.Abs(side) > half {
		return 0
	}
	off := (down - drop) / width
	return depth * math.Exp(-off*off)
}

// walrusCleft cuts the shallow groove down the middle of the muzzle that
// divides the two upper lip pads, in the skull's frame.
func walrusCleft(p maths.Vec) float64 {
	const (
		start, width, depth = .85, .014, .12
		high, low           = -.08, .21
	)
	t, side, down := walrusFrame.local(p)
	if t < start || down < high || down > low {
		return 0
	}
	off := side / width
	return depth * math.Exp(-off*off)
}

// walrusFace is every pit and dip of the head: sockets, the mouth, the
// hollows round the eyes, the nostrils and the ear pits. Nothing behind
// the back of the skull is cut.
func walrusFace(p maths.Vec) float64 {
	const (
		eyeWidth, eyeDepth         = .06, .12
		nostrilWidth, nostrilDepth = .022, .5
		earWidth, earDepth         = .018, .25
		behind                     = -.25
	)
	if t, _, _ := walrusFrame.local(p); t < behind {
		return 0
	}
	total := walrusSockets(p) + walrusMouth(p) + walrusCleft(p)
	for _, side := range []float64{-1, 1} {
		total += walrusPit(p, walrusEyeSocket(side), eyeWidth, eyeDepth)
		total += walrusPit(p, walrusNostril(side), nostrilWidth, nostrilDepth)
		total += walrusPit(p, walrusEar(side), earWidth, earDepth)
	}
	return total
}

// walrusDensity is the summed density of every mass at p.
func walrusDensity(masses []walrusMass, p maths.Vec) float64 {
	density := 0.
	for _, mass := range masses {
		density += mass.density(p)
	}
	return density
}

// walrusVolumeField is the field of the masses alone, flattened on the
// ground: no folds, no face cut, no bosses. It shows the volumes the bones
// carry, before any detail is cut into them.
func walrusVolumeField(masses []walrusMass) func(maths.Vec) float64 {
	return func(p maths.Vec) float64 {
		hide := walrusThreshold - walrusDensity(masses, p)
		return walrusSoftMax(hide, (walrusFloor-p.Y)*walrusPlaneScale,
			walrusFloorRound)
	}
}

// walrusSoftMax is the larger of two numbers with the corner between them
// rounded over round.
func walrusSoftMax(a, b, round float64) float64 {
	return .5 * (a + b + math.Sqrt((a-b)*(a-b)+round*round))
}

// walrusField is the signed distance-like field whose zero is the hide:
// negative inside. It sums the masses, cuts the folds and the pits and
// raises the bosses; on the ground, it flattens the underside where the
// body's weight rests.
func walrusField(masses []walrusMass, ground bool) func(maths.Vec) float64 {
	return func(p maths.Vec) float64 {
		hide := walrusThreshold - walrusDensity(masses, p)
		hide += walrusFolds(p) + walrusFace(p)
		hide -= walrusBossLift * walrusBoss(p)
		if !ground {
			return hide
		}
		return walrusSoftMax(hide, (walrusFloor-p.Y)*walrusPlaneScale,
			walrusFloorRound)
	}
}
