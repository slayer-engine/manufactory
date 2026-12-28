package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// How the leg's outline is taken, in metres. All picked.
const (
	reaches   = 48    // ways round it is measured in
	outlineAt = .030  // the lowest level cut, under the ankle bones
	outlines  = 28    // and how many there are, legStep apart
	soft      = .0010 // how far two ways' reaches run into each other
	bend      = .040  // the usual roundness of a leg, for what that adds
	faint     = 8     // softs under the most, past which a way adds nothing
	tapers    = .9    // how fast it draws in under the lowest cut
)

// outline is how far the leg reaches each way round at each level, from the
// ankle. An oval of the same size leaves the ankle bones outside it.
type outline [outlines][reaches]float64

// reachWays are the ways a leg is measured in: across, and along.
var reachWays = func() (all [reaches][2]float64) {
	for k := range all {
		sine, cosine := math.Sincos(2 * math.Pi * float64(k) / reaches)
		all[k] = [2]float64{cosine, sine}
	}
	return all
}()

// outlined measures the leg's outline from the skin near the ankle.
func (foot *Foot) outlined(near []maths.Vec) {
	for k := range foot.outline {
		for n := range reaches {
			foot.outline[k][n] = math.Inf(-1)
		}
	}
	for _, at := range near {
		across, along, up := foot.flat(at)
		k := int((up - outlineAt) / legStep)
		if up < outlineAt || k >= outlines || along > foot.ankle+soleHigh*1.6 {
			continue
		}
		for n, way := range reachWays {
			foot.outline[k][n] = max(foot.outline[k][n], across*way[0]+(along-foot.ankle)*way[1])
		}
	}
	line := make([]float64, outlines)
	for n := range reaches {
		for k := range line {
			line[k] = foot.outline[k][n]
		}
		mended(line)
		for k := range line {
			foot.outline[k][n] = line[k]
		}
	}
}

// reached is how far a place is out of the leg at a height, less than nought
// inside it: by the way it is farthest out in, and evenly from one such way
// to the next.
func (foot *Foot) reached(x, y, z float64) float64 {
	from := min(max((z-outlineAt)/legStep-.5, 0), outlines-1)
	k := min(int(from), outlines-2)
	share := from - float64(k)
	low, high := &foot.outline[k], &foot.outline[k+1]
	y -= foot.ankle
	var far [reaches]float64
	most := math.Inf(-1)
	for n, way := range reachWays {
		far[n] = x*way[0] + y*way[1] - low[n]*(1-share) - high[n]*share
		most = max(most, far[n])
	}
	sum := 0.0
	for _, one := range far {
		if off := (one - most) / soft; off > -faint {
			sum += math.Exp(off)
		}
	}
	// under the ankle bones the foot is the last's to say, and not the leg's
	return most + soft*(math.Log(sum)-usualSum) + tapers*max(outlineAt+legStep/2-z, 0)
}

// usualSum is what the ways beside the farthest add on a leg's usual bend.
var usualSum = math.Log(math.Sqrt(2*math.Pi*soft/bend) / (2 * math.Pi / reaches))
