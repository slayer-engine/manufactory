// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestMosasaurSpeechRoundsAndSpreadsTheLipCorners
//
//	tests: skinMaker.headWithLip
//	behaviour: rounding brings the lip corner forward and in, spreading takes it back and out, hinge unmoved
//	ft:id=manufacture.mosasaur_speech.mosasaur_speech_rounds_and_spreads_the_lip_corners
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSpeechRoundsAndSpreadsTheLipCorners(t *testing.T) {
	corner := maths.V(4.22, -.018, -.211)
	hinge := maths.V(skinHingeX, skinHingeY, 0)
	neutral := speechMaker(t, .33, MosasaurSpeechPose{})
	round := speechMaker(t, .33, MosasaurSpeechPose{LipRound: 1})
	spread := speechMaker(t, .33, MosasaurSpeechPose{LipSpread: 1})

	base := neutral.headWithLip(corner)
	rounded, widened := round.headWithLip(corner), spread.headWithLip(corner)
	if rounded.X <= base.X+.004 || math.Abs(rounded.Z) >= math.Abs(base.Z)-.004 {
		t.Errorf("round lip corner = %v; neutral = %v", rounded, base)
	}
	if widened.X >= base.X-.004 || math.Abs(widened.Z) <= math.Abs(base.Z)+.004 {
		t.Errorf("spread lip corner = %v; neutral = %v", widened, base)
	}
	if round.jaw(hinge) != neutral.jaw(hinge) || spread.head(hinge) != neutral.head(hinge) {
		t.Fatal("speech moved a rigid hinge or skull attachment")
	}
}

// TestMosasaurSpeechTongueReachesAndLiftsInTheJaw
//
//	tests: newSkinMaker, skinMaker.headPieces
//	behaviour: tongue reach moves the tip 0.34 m forward and lift raises it, while the root stays put
//	ft:id=manufacture.mosasaur_speech.mosasaur_speech_tongue_reaches_and_lifts_in_the_jaw
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSpeechTongueReachesAndLiftsInTheJaw(t *testing.T) {
	neutral := speechMaker(t, .30, MosasaurSpeechPose{})
	reach := speechMaker(t, .30, MosasaurSpeechPose{TongueReach: 1})
	lift := speechMaker(t, .30, MosasaurSpeechPose{TongueLift: 1})
	rest := maths.V(4.48, -.032, 0)
	root := maths.V(4.04, -.032, 0)
	base := speechTonguePoint(t, neutral, rest)
	forward := speechTonguePoint(t, reach, rest)
	raised := speechTonguePoint(t, lift, rest)
	if forward.Sub(base).Len() < .34 || forward.X <= base.X {
		t.Errorf("tongue reach = %v; neutral = %v", forward, base)
	}
	if raised.Y <= base.Y+.055 {
		t.Errorf("tongue lift = %v; neutral = %v", raised, base)
	}
	if speechTonguePoint(t, reach, root) != speechTonguePoint(t, neutral, root) {
		t.Fatal("tongue reach moved its root")
	}
}

// TestMosasaurSpeechPreservesShutCoverageAndRejectsInvalidWeights
//
//	tests: skinMaker.headWithLip, skinMaker.jawWithLip, MosasaurSkinPose.check
//	behaviour: speech leaves a shut mouth unchanged, and NaN, infinite or out of range weights are refused
//	ft:id=manufacture.mosasaur_speech.mosasaur_speech_preserves_shut_coverage_and_rejects_invalid_weights
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSpeechPreservesShutCoverageAndRejectsInvalidWeights(t *testing.T) {
	neutral := speechMaker(t, 0, MosasaurSpeechPose{})
	spoken := speechMaker(t, 0, MosasaurSpeechPose{
		LipRound: .9, LipSpread: .9, TongueReach: 1, TongueLift: 1, Exaggeration: 1,
	})
	lip := maths.V(4.24, -.04, .194)
	tip := maths.V(4.48, -.032, 0)
	if neutral.headWithLip(lip) != spoken.headWithLip(lip) ||
		neutral.jawWithLip(lip) != spoken.jawWithLip(lip) ||
		speechTonguePoint(t, neutral, tip) != speechTonguePoint(t, spoken, tip) {
		t.Fatal("speech broke the fully closed lip or tongue pose")
	}
	for _, bad := range []MosasaurSpeechPose{
		{LipRound: math.NaN()}, {LipSpread: -.1}, {TongueReach: 1.01}, {TongueLift: math.Inf(1)}, {Exaggeration: 1.01},
	} {
		pose := MosasaurSkinPose{Gape: .32, Speech: bad}
		if pose.check() == nil {
			t.Errorf("invalid speech weights were accepted: %+v", bad)
		}
	}
}

func speechMaker(t *testing.T, gape float64, speech MosasaurSpeechPose) skinMaker {
	t.Helper()
	maker, err := newSkinMaker(MosasaurSkinPose{Gape: gape, Speech: speech},
		MosasaurSkinOptions{Part: MosasaurSkinHead, Skeleton: true})
	if err != nil {
		t.Fatal(err)
	}
	return maker
}

func speechTonguePoint(t *testing.T, maker skinMaker, point maths.Vec) maths.Vec {
	t.Helper()
	for _, piece := range maker.headPieces() {
		if piece.material == skinTongueMaterial {
			return piece.bind(point)
		}
	}
	t.Fatal("head contains no tongue")
	return maths.Vec{}
}

// TestMosasaurSpeechExaggerationOpensTheRim
//
//	tests: skinMaker.headWithLip
//	behaviour: exaggeration raises the lip corner and tongue tip well past the same cue without it
//	ft:id=manufacture.mosasaur_speech.mosasaur_speech_exaggeration_opens_the_rim
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSpeechExaggerationOpensTheRim(t *testing.T) {
	const gape = .58
	corner := maths.V(4.22, -.018, -.211)
	tip := maths.V(4.48, -.032, 0)
	for _, cue := range []MosasaurSpeechPose{
		{LipRound: 1, TongueReach: 1, TongueLift: 1},
		{LipSpread: 1, TongueReach: 1, TongueLift: 1},
	} {
		ordinary := speechMaker(t, gape, cue)
		cue.Exaggeration = 1
		sung := speechMaker(t, gape, cue)
		before, after := ordinary.headWithLip(corner), sung.headWithLip(corner)
		sideTravel := after.Z - before.Z
		if cue.LipSpread == 1 {
			sideTravel = -sideTravel
		}
		if after.Y-before.Y < .065 || sideTravel < .025 {
			t.Errorf("exaggerated corner %v barely moves from %v for %+v", after, before, cue)
		}
		ordinaryTip := speechTonguePoint(t, ordinary, tip)
		sungTip := speechTonguePoint(t, sung, tip)
		if sungTip.Sub(ordinaryTip).Len() < .22 || sungTip.Y-ordinaryTip.Y < .07 {
			t.Errorf("exaggerated tongue tip %v barely rises from %v", sungTip, ordinaryTip)
		}
	}
}

// TestMosasaurSpeechExaggerationKeepsTongueClearOfCrowns
//
//	tests: speechMaker, skinTongue, skinTeeth
//	behaviour: exaggerated speech tongue poses keep positive clearance from tooth crowns
//	added: 2026-12-20
//
//	ft:id=manufacture.mosasaur_speech.mosasaur_speech_exaggeration_keeps_tongue_clear_of_crowns
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic;short-gated
//	ft:objective=none
func TestMosasaurSpeechExaggerationKeepsTongueClearOfCrowns(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		ref := speechMaker(t, .40, MosasaurSpeechPose{})
		raised := speechMaker(t, .40, MosasaurSpeechPose{TongueLift: 1, Exaggeration: 1})
		tip := skinTongue().points[0]
		if ref.tongueWithSpeech(tip) == raised.tongueWithSpeech(tip) {
			t.Fatal("speech exaggeration did not displace tongue point")
		}
		return
	}
	upper, lower := skinTeeth(true), skinTeeth(false)
	tongue := skinTongue()
	for _, gape := range []float64{.08, .14, .20, .26, .32, .38, .44, .52, .65, .80, .90} {
		reference := speechMaker(t, gape, MosasaurSpeechPose{})
		crownUpper, err := upper.mesh(reference.head, true, false)
		if err != nil {
			t.Fatal(err)
		}
		crownLower, err := lower.mesh(reference.jaw, true, false)
		if err != nil {
			t.Fatal(err)
		}
		minimum := math.Inf(1)
		for _, reach := range []float64{0, .5, 1} {
			for _, lift := range []float64{0, .5, 1} {
				maker := speechMaker(t, gape, MosasaurSpeechPose{
					TongueReach: reach, TongueLift: lift, Exaggeration: 1,
				})
				for _, rest := range tongue.points {
					point := maker.tongueWithSpeech(rest)
					clearance := min(crownUpper.Distance(point), crownLower.Distance(point))
					minimum = min(minimum, clearance)
					if clearance < .001 {
						t.Fatalf("gape %.2f, reach %.2f, lift %.2f: tongue clearance %.1f mm at %v", gape, reach, lift, 1000*clearance, rest)
					}
				}
			}
		}
		t.Logf("gape %.2f: minimum sampled tongue-to-enamel clearance %.1f mm", gape, 1000*minimum)
	}
}

// TestMosasaurSpeechCanCarryFixedMarginsOnTheHinge
//
//	tests: newSkinMaker, skinMaker.headWithLip, skinMaker.jawWithLip, skinMaker.tongueWithSpeech
//	behaviour: with fixed margins, speech leaves lips to the rigid hinge while the tongue still moves at a gape
//	ft:id=manufacture.mosasaur_speech.mosasaur_speech_can_carry_fixed_margins_on_the_hinge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSpeechCanCarryFixedMarginsOnTheHinge(t *testing.T) {
	options := MosasaurSkinOptions{Part: MosasaurSkinHead, Skeleton: true}
	neutral := MosasaurSkinPose{HeadPitch: .08, HeadYaw: -.11}
	rest, err := newSkinMaker(neutral, options)
	if err != nil {
		t.Fatal(err)
	}
	cue := MosasaurSpeechPose{LipRound: .7, LipSpread: .2, TongueReach: .35, TongueLift: .40, Exaggeration: 1}
	hinge := maths.V(skinHingeX, skinHingeY, 0)
	for _, gape := range []float64{0, .06, .15, .30, .56, .85} {
		pose := neutral
		pose.Gape, pose.FixedLipMargins, pose.Speech = gape, true, cue
		maker, err := newSkinMaker(pose, options)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range []float64{4.12, 4.29, 4.56, 4.83, 5.07} {
			for _, z := range []float64{-.19, -.07, .07, .19} {
				upper, lower := maths.V(x, -.042, z), maths.V(x, -.071, z)
				if maker.headWithLip(upper) != rest.headWithLip(upper) ||
					maker.axialWithLip(upper) != rest.axialWithLip(upper) {
					t.Fatalf("gape %.2f changed upper lip surface at %v", gape, upper)
				}
				if maker.jawWithLip(lower) != maker.jaw(skinLowerLip(lower, 0)) ||
					gape == 0 && maker.jawWithLip(lower) != rest.jawWithLip(lower) {
					t.Fatalf("gape %.2f changed lower lip apart from the rigid hinge at %v", gape, lower)
				}
			}
		}
		if maker.head(hinge).Sub(maker.jaw(hinge)).Len() > 1e-9 {
			t.Fatalf("gape %.2f lost its hinge", gape)
		}
		tip := maths.V(4.48, -.032, 0)
		tongueTravel := maker.tongueWithSpeech(tip).Sub(maker.jaw(tip)).Len()
		if gape == 0 && tongueTravel != 0 || gape >= .30 && tongueTravel < .08 {
			t.Fatalf("gape %.2f produced %.3f m of independent tongue travel", gape, tongueTravel)
		}
	}
}
