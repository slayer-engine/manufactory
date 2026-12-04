package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/maths"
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
}

func (speech MosasaurSpeechPose) check() error {
	for _, field := range []struct {
		name  string
		value float64
	}{
		{"lip round", speech.LipRound}, {"lip spread", speech.LipSpread},
		{"tongue reach", speech.TongueReach}, {"tongue lift", speech.TongueLift},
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
	}
}

func (speech MosasaurSpeechPose) lip(point maths.Vec, keys []skinKey, intoMouth float64) maths.Vec {
	if (speech.LipRound == 0 && speech.LipSpread == 0) || point.X <= skinLipStart || point.X >= 4.62 {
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
	return point
}

func (maker skinMaker) tongueWithSpeech(point maths.Vec) maths.Vec {
	speech := maker.speech
	if speech.TongueReach == 0 && speech.TongueLift == 0 {
		return maker.jaw(point)
	}
	front := skinStep(skinTongueCentre-skinTongueHalfLength, skinTongueCentre+skinTongueHalfLength, point.X)
	point.X += .43 * speech.TongueReach * front
	point.Y += .101 * speech.TongueLift * front * front
	point.Z *= 1 - .20*speech.TongueReach*front
	return maker.jaw(point)
}
