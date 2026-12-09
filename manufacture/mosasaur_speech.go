package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/kernel/maths"
)

// MosasaurSpeechPose holds independently interpolated weights from zero
// to one. The jaw angle is still MosasaurSkinPose.Gape.
type MosasaurSpeechPose struct {
	// LipRound draws the mouth corners forward and inward.
	LipRound float64
	// LipSpread draws the corners back and outward.
	LipSpread float64
	// TongueReach extends the tip along the lower jaw.
	TongueReach float64
	// TongueLift raises the front of the tongue within the open mouth.
	TongueLift float64
	// Exaggeration widens the lip opening and amplifies the current cues.
	// Zero keeps the original speech motion.
	Exaggeration float64
}

// check validates that all speech pose weights lie within 0 to 1.
func (speech MosasaurSpeechPose) check() error {
	for _, field := range []struct {
		name  string
		value float64
	}{
		{"lip round", speech.LipRound}, {"lip spread", speech.LipSpread},
		{"tongue reach", speech.TongueReach}, {"tongue lift", speech.TongueLift},
		{"exaggeration", speech.Exaggeration},
	} {
		if !(field.value >= 0 && field.value <= 1) {
			return fmt.Errorf("mosasaur skin: %s %g outside 0 to 1", field.name, field.value)
		}
	}
	return nil
}

// withOpening eases out articulation as the jaw seats, preserving the
// same occlusion even when a held cue overlaps the end of a syllable.
func (speech MosasaurSpeechPose) withOpening(gape float64) MosasaurSpeechPose {
	lip := skinStep(.025, .19, gape)
	tongue := skinStep(.042, .23, gape)
	return MosasaurSpeechPose{
		LipRound: speech.LipRound * lip, LipSpread: speech.LipSpread * lip,
		TongueReach: speech.TongueReach * tongue, TongueLift: speech.TongueLift * tongue,
		Exaggeration: speech.Exaggeration * skinStep(.075, .34, gape),
	}
}

// lip deforms the upper or lower lip rim in rest space for rounding, spread and exaggeration.
func (speech MosasaurSpeechPose) lip(point maths.Vec, keys []skinKey, intoMouth float64) maths.Vec {
	x := point.X
	if (speech.LipRound == 0 && speech.LipSpread == 0 && speech.Exaggeration == 0) ||
		x <= skinLipStart || x >= 4.95 || (x >= 4.62 && speech.Exaggeration == 0) {
		return point
	}
	section := skinBlend(keys, point.X)
	lateral := skinStep(.60, .88, math.Abs(point.Z)/section[skinKeyHalf])
	edge := skinStep(-.012, .031, intoMouth*(point.Y-section[skinKeyCentre]))
	span := skinStep(skinLipStart, 4.19, point.X) * (1 - skinStep(4.31, 4.62, point.X))
	weight := lateral * edge * span
	point.X += weight * (.021*speech.LipRound - .018*speech.LipSpread)
	point.Y += weight * intoMouth * (.013*speech.LipRound - .006*speech.LipSpread)
	point.Z += math.Copysign(weight, point.Z) * (.024*speech.LipSpread - .023*speech.LipRound)
	if speech.Exaggeration != 0 {
		// Carry the wider opening farther along the rim while keeping
		// the hinge, snout tip and inner lining out of the warp.
		show := speech.Exaggeration * lateral * edge *
			skinStep(skinLipStart, 4.19, x) * (1 - skinStep(4.38, 4.95, x))
		point.X += show * (.057*speech.LipRound - .045*speech.LipSpread)
		point.Y -= show * intoMouth * (.083 + .024*speech.LipSpread)
		point.Z += math.Copysign(show, point.Z) * (.045*speech.LipSpread - .036*speech.LipRound)
	}
	return point
}

// tongueWithSpeech extends and lifts the tongue in rest space before applying the jaw transform.
func (maker skinMaker) tongueWithSpeech(point maths.Vec) maths.Vec {
	speech := maker.speech
	if speech.TongueReach == 0 && speech.TongueLift == 0 {
		return maker.jaw(point)
	}
	front := skinStep(skinTongueCentre-skinTongueHalfLength, skinTongueCentre+skinTongueHalfLength, point.X)
	// The extra lift needs room under the upper dentition before it
	// ramps in. The central tongue stays inside the lower tooth rows.
	style := speech.Exaggeration * skinStep(.19, .47, maker.gape)
	point.X += (.43 + .145*style) * speech.TongueReach * front
	point.Y += (.101 + .195*style) * speech.TongueLift * front * front
	point.Z *= 1 - .20*speech.TongueReach*front
	return maker.jaw(point)
}
