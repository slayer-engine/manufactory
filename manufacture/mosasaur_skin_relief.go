package manufacture

import (
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// Surface relief for the mosasaur skin: scales, and folds at the joints.
//
// Sources. The body scale sizes are from Lindgren, Caldwell, Konishi and
// Chiappe (2010), PLoS ONE 5(8): e11998, a Platecarpus, specimen LACM
// 128319: rhomboidal, well imbricated, rows diagonally offset, no keels,
// 3.6 x 3.3 to 4.4 x 4.4 mm (width x length) on the neck, 4.3 x 3.9 to
// 4.8 x 3.1 mm on the trunk, 4.4 x 4.6 to 5.5 x 4.0 mm at the tail base,
// with no marked size gradient.
//
// The head scales are from the same paper: up to 20 mm long and
// rhomboidal along the jaws, about 10 mm and not overlapping at the
// snout tip, shallow hexagonal depressions of about 7 mm on the top of
// the skull.
//
// The gently vaulted shape of a scale is from Lindgren et al. (2011),
// PLoS ONE 6(11): e27343, an Ectenosaurus, specimen FHSM VP-401; its
// central keel is not used, since the Platecarpus body scales have none.
// Both animals are relatives of the one modelled, not the same species:
// the figures are applied by relation. The relief depths and the fold
// depths are authored; neither paper gives one.

// The relief of the scales, in metres unless said otherwise.
const (
	// skinBodyScaleDepth is how high a body scale stands above the groove
	// between scales: authored, a fifth of a scale's length.
	skinBodyScaleDepth = .0012
	// skinBodyScaleLean is how much of that height is a ramp rising
	// toward each scale's free rear edge, so the scales overlap.
	skinBodyScaleLean = .6
	// skinScaleJitter is the share of a scale's height that varies from
	// scale to scale: authored.
	skinScaleJitter = .15
	// skinNeckScale is the neck scale, length then width: the middle of
	// the Platecarpus neck range.
	skinNeckScaleLength, skinNeckScaleWidth = .00385, .0040
	// skinTrunkScale is the trunk scale: the middle of the Platecarpus
	// trunk range.
	skinTrunkScaleLength, skinTrunkScaleWidth = .0038, .0046
	// skinTailScale is the tail-base scale: the middle of the Platecarpus
	// tail-base range.
	skinTailScaleLength, skinTailScaleWidth = .0043, .0050
	// skinNeckEdge is the place behind which the trunk scales begin.
	skinNeckEdge = 1.8
	// skinTrunkEdge is the place behind which the tail scales begin.
	skinTrunkEdge = -3.0
)

// The head scales, Platecarpus: length then width where a scale has both.
const (
	// skinJawScaleLength is the long jaw scale, the paper's up to 20 mm.
	skinJawScaleLength = .020
	// skinJawScaleWidth is the jaw scale's width: authored, three fifths
	// of its length.
	skinJawScaleWidth = .012
	// skinJawScaleDepth is its height: authored, a tenth of its length.
	skinJawScaleDepth = .0016
	// skinSnoutScale is the non-overlapping snout-tip scale, the paper's
	// 10 mm across.
	skinSnoutScale = .010
	// skinSnoutScaleDepth is its height: authored.
	skinSnoutScaleDepth = .0012
	// skinCrownScale is the shallow hexagonal depression on top of the
	// skull, the paper's 7 mm.
	skinCrownScale = .007
	// skinCrownScaleDepth is how deep that depression is: authored.
	skinCrownScaleDepth = -.0007
	// skinCrownFrom is how far up the outward direction must point, as
	// a share of straight up, for a point to be on top of the skull.
	skinCrownFrom = .75
)

// skinStep is zero below low, one above high, and smooth between.
func skinStep(low, high, at float64) float64 {
	share := math.Max(0, math.Min(1, (at-low)/(high-low)))
	return share * share * (3 - 2*share)
}

// skinHash is a repeatable number from zero to just under one for a
// scale's row and column.
func skinHash(row, column float64) float64 {
	raw := math.Sin(row*12.9898+column*78.233) * 43758.5453
	return raw - math.Floor(raw)
}

// skinScale is the height of a field of overlapping scales at a place.
// along runs forward, around runs round the ring. Rows lie across the
// body and each row is shifted half a scale from the last, so the
// pattern is the alternating, diagonally offset one the fossils show.
// Each scale is vaulted across its width, and rises toward its rear
// edge by lean, which is how a free edge lies over the scale behind it.
func skinScale(along, around, length, width, lean, depth float64) float64 {
	rows := along / length
	row := math.Floor(rows)
	rear := rows - row
	shifted := around/width + .5*float64(int64(row)&1)
	column := math.Floor(shifted)
	across := shifted - column
	vault := math.Sqrt(4 * across * (1 - across))
	ramp := 1 - lean*rear
	jitter := 1 - skinScaleJitter + skinScaleJitter*skinHash(row, column)
	return depth * vault * ramp * jitter
}

// skinBodyScale is the scale length and width on the body at a place.
func skinBodyScale(along float64) (length, width float64) {
	if along > skinNeckEdge {
		return skinNeckScaleLength, skinNeckScaleWidth
	}
	if along > skinTrunkEdge {
		return skinTrunkScaleLength, skinTrunkScaleWidth
	}
	return skinTailScaleLength, skinTailScaleWidth
}

// skinBodyRelief is the scales of the body at a sample.
func skinBodyRelief(sample skinSample) float64 {
	length, width := skinBodyScale(sample.along)
	return skinScale(sample.along, sample.around, length, width,
		skinBodyScaleLean, skinBodyScaleDepth)
}

// skinHeadRelief is the scales of the head at a sample: depressions on
// top, round separate scales at the snout tip, long overlapping rhombs
// along the jaws. snoutFrom is where the snout-tip scales begin; crown
// is whether the top of the part is the top of the skull.
func skinHeadRelief(sample skinSample, snoutFrom float64,
	crown bool) float64 {
	switch {
	case sample.along > snoutFrom:
		return skinScale(sample.along, sample.around, skinSnoutScale,
			skinSnoutScale, 0, skinSnoutScaleDepth)
	case crown && sample.out.Y > skinCrownFrom:
		return skinScale(sample.along, sample.around, skinCrownScale,
			skinCrownScale, 0, skinCrownScaleDepth)
	}
	return skinScale(sample.along, sample.around, skinJawScaleLength,
		skinJawScaleWidth, skinBodyScaleLean, skinJawScaleDepth)
}

// The folds, all authored: no fossil gives their place or depth. The
// skin is stiff over the trunk, from the crossed fibre layers in the
// Ectenosaurus (2011), so the folds are shallow.
const (
	// skinFoldDepth is how deep a fold is.
	skinFoldDepth = .0025
	// skinFoldWave is the distance between folds.
	skinFoldWave = .05
	// skinFoldReach is how far from a limb root the folds die away.
	skinFoldReach = .26
	// skinTailFoldFrom and skinTailFoldTo are the ends of the run of
	// folds across the tail base.
	skinTailFoldFrom, skinTailFoldTo = -3.85, -3.3
)

// skinFolds is the fold relief at a rest point: rings round each limb
// root, and folds across the flanks of the tail base.
func skinFolds(point maths.Vec, roots []maths.Vec) float64 {
	total := 0.
	for _, root := range roots {
		gap := point.Sub(root).Len()
		if gap < skinFoldReach {
			total -= skinFoldDepth * math.Cos(2*math.Pi*gap/skinFoldWave) *
				(1 - gap/skinFoldReach)
		}
	}
	if point.X > skinTailFoldFrom && point.X < skinTailFoldTo {
		window := math.Sin(math.Pi * (point.X - skinTailFoldFrom) /
			(skinTailFoldTo - skinTailFoldFrom))
		total -= skinFoldDepth * window *
			math.Cos(2*math.Pi*point.X/skinFoldWave)
	}
	return total
}
