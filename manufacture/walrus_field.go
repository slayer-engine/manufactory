package manufacture

import (
	"math"

	"github.com/janearc/slayer/maths"
)

const (
	// walrusSocketRadius is the width of the pit in the upper jaw that
	// each tusk stands in, a little wider than the tusk.
	walrusSocketRadius = .048
	// walrusSocketDepth is how far along the tusk's length, as a share of
	// it, the pit is cut. The pit begins inside the jaw.
	walrusSocketDepth = .42
	// walrusSocketSamples is how many straight pieces stand for the tusk's
	// curve when the pit is cut.
	walrusSocketSamples = 5
	// walrusCarve is how hard a pit cuts, in field units; enough to open
	// the hide to the air.
	walrusCarve = .9
)

// walrusEyeSocket is where the hide dips round each eye, ahead of the
// ear and a little above the line of the mouth. Chosen.
func walrusEyeSocket(side float64) maths.Vec {
	return maths.V(1.20, .24, side*.255)
}

// walrusNostril is where each nostril opens on the top of the muzzle.
func walrusNostril(side float64) maths.Vec {
	return maths.V(1.66, .28, side*.05)
}

// walrusEar is the pit where an ear would open; the walrus has no pinna.
func walrusEar(side float64) maths.Vec {
	return maths.V(1.08, .22, side*.28)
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
		nearX, nearTop = 1.35, .45
		reachZ         = .30
	)
	if p.X < nearX || p.Y > nearTop || math.Abs(p.Z) > reachZ {
		return 0
	}
	side := 1.
	if p.Z < 0 {
		side = -1
	}
	nearest := math.Inf(1)
	last := walrusTuskPath(side, 0)
	for i := 1; i <= walrusSocketSamples; i++ {
		next := walrusTuskPath(side, walrusSocketDepth*float64(i)/walrusSocketSamples)
		nearest = math.Min(nearest, walrusSegmentDistance(p, last, next))
		last = next
	}
	far := nearest / walrusSocketRadius
	return walrusCarve * math.Exp(-far*far)
}

// walrusMouth cuts the line of the mouth between the upper lip pad and
// the lower jaw, where the tusks come out.
func walrusMouth(p maths.Vec) float64 {
	const (
		start, end    = 1.45, 1.80
		height, width = -.02, .014
		half, depth   = .25, .20
	)
	if p.X < start || p.X > end || math.Abs(p.Z) > half {
		return 0
	}
	off := (p.Y - height) / width
	return depth * math.Exp(-off*off)
}

// walrusCleft cuts the shallow groove down the middle of the muzzle that
// divides the two upper lip pads.
func walrusCleft(p maths.Vec) float64 {
	const (
		start, width, depth = 1.52, .014, .12
		low, high           = -.08, .26
	)
	if p.X < start || p.Y < low || p.Y > high {
		return 0
	}
	off := p.Z / width
	return depth * math.Exp(-off*off)
}

// walrusFace is every pit and dip of the head: sockets, the mouth, the
// hollows round the eyes, the nostrils and the ear pits.
func walrusFace(p maths.Vec) float64 {
	const (
		eyeWidth, eyeDepth         = .06, .12
		nostrilWidth, nostrilDepth = .022, .5
		earWidth, earDepth         = .018, .25
	)
	if p.X < 1.0 {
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

// walrusSoftMax is the larger of two numbers with the corner between them
// rounded over round.
func walrusSoftMax(a, b, round float64) float64 {
	return .5 * (a + b + math.Sqrt((a-b)*(a-b)+round*round))
}

// walrusField is the signed distance-like field whose zero is the hide:
// negative inside. It sums the masses, cuts the folds and the pits, raises
// the bosses and flattens the underside where the body lies on the ground.
func walrusField(masses []walrusMass) func(maths.Vec) float64 {
	return func(p maths.Vec) float64 {
		density := 0.
		for _, mass := range masses {
			density += mass.density(p)
		}
		hide := walrusThreshold - density
		hide += walrusFolds(p) + walrusFace(p)
		hide -= walrusBossLift * walrusBoss(p)
		return walrusSoftMax(hide, (walrusFloor-p.Y)*walrusPlaneScale,
			walrusFloorRound)
	}
}
