package manufacture

import (
	"math"
	"strings"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

// A wing folded on a standing bird lies back along the flank, its feathers
// pointing back and a little down, and the trunk is pitched nose up about
// the hips, which lowers everything behind them. For most birds the tips
// stay well above the toes.
//
// A frigatebird's legs are a few centimetres long and its folded wings
// reach most of a metre past the hips, so the pitch would put the tips
// below its toes, through the ground it stands on. A perched frigatebird
// carries its folded wings up and crossed over its tail, the tips well
// above its feet.
//
// So a standing bird whose folded wing would hang below its toes has the
// feathers of that wing raised until none does. A bird whose wing clears
// its toes is not changed, and no bird is lifted off its toes.

// birdRiseMargin is the share more than the least rise a wing is raised
// by. The rise is worked as if a feather's tip lifted by its length times
// the slope, which is a little more than it does; picked.
const birdRiseMargin = 1.25

// wingRise is the slope, a share of each feather's length, by which the
// feathers of the folded wing in pose must rise so that none hangs lower
// than the toes: the greatest, over the feathers of the wing, of how far
// it hangs below the toes over its length, times birdRiseMargin. Nought
// when no feather hangs below them.
func (body *birdBody) wingRise(pose skeleton.Pose) float64 {
	frames := body.bones.Frames(pose)
	ground := body.toeLow(frames)
	rise := 0.0
	for _, feather := range body.feathers {
		if !birdOnWing(feather.group) {
			continue
		}
		piece := birdPiece{bone: feather.name, form: body.forms[feather.name]}
		at, _ := body.bones.Find(feather.name)
		hang := ground - body.lowestOf(piece, frames)
		rise = math.Max(rise, hang/body.bones.Bone(at).Length())
	}
	return rise * birdRiseMargin
}

// toeLow is the lowest point of the toes carried by frames.
func (body *birdBody) toeLow(frames []skeleton.Frame) float64 {
	low := math.Inf(1)
	for _, piece := range body.legPieces() {
		if strings.HasPrefix(piece.bone, "toe") {
			low = math.Min(low, body.lowestOf(piece, frames))
		}
	}
	return low
}

// lowestOf is the lowest point of the corners of piece carried by frames.
func (body *birdBody) lowestOf(piece birdPiece,
	frames []skeleton.Frame) float64 {
	at, _ := body.bones.Find(piece.bone)
	corners, _ := piece.form.Build([]maths.Vec{}, [][3]int{},
		frames[at].Apply)
	low := math.Inf(1)
	for _, corner := range corners {
		low = math.Min(low, corner.Y)
	}
	return low
}
