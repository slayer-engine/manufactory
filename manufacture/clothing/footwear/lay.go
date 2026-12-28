package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// How a print is laid on a shoe. All picked.
const (
	spineFrom = .045 // metres along the foot that the cloth is laid from
	spineTo   = .80  // and the share of the foot it is laid to
	fallen    = .80  // of each metre down a side is a metre of the cloth
)

// apart is how far along the cloth from the cap each other part is cut, in
// metres, so that no flower runs on across a seam. The sole's wall is the
// upper's own cloth, run on down. Picked, to miss each other in any print.
var apart = map[string]pattern.Flat{
	"upper": {.170, -.110}, "sole": {.170, -.110}, "stay": {-.130, .210},
	"counter": {.290, .080}, "tongue": {.060, .290},
}

// unrolled is a place on the shoe as a place on flat cloth. A printed one is
// laid along the middle of the foot and smoothed down off it all round, so
// that nothing is torn at the toe or the heel. How high it is goes along with
// it, for a colour that fades up the side.
func (shoe *Shoe) unrolled(at maths.Vec, printed bool) maths.Vec {
	across, along, up := shoe.foot.flat(at)
	if !printed {
		// the cloth of an upper runs along it, and over from side to side
		return maths.V(across+math.Copysign(up, across), along, up)
	}
	foot := shoe.foot
	spine := min(max(along, spineFrom), spineTo*foot.long)
	middle := foot.at(foot.middle, spine)
	x, y := across-middle, along-spine
	far := math.Hypot(x, y)
	if far < 1e-9 {
		return maths.V(middle, spine, 0)
	}
	run := (far + fallen*(foot.at(shoe.tops, spine)-up)) / far
	return maths.V(middle+x*run, spine+y*run, 0)
}

// lay is how far along the cloth a part was cut from. A file's cut is the
// place in the print that comes to the middle of the toe.
func (shoe *Shoe) lay(part Part) pattern.Flat {
	cut := part.Stuff.Cut.Left
	if shoe.Right {
		cut = part.Stuff.Cut.Right
	}
	foot, off := shoe.foot, apart[part.Name]
	spine := spineTo * foot.long
	return pattern.Flat{cut[0]*millimetre + off[0] - foot.at(foot.middle, spine), cut[1]*millimetre + off[1] - spine}
}
