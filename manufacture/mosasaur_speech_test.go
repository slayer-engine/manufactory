package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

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

func TestMosasaurSpeechPreservesShutCoverageAndRejectsInvalidWeights(t *testing.T) {
	neutral := speechMaker(t, 0, MosasaurSpeechPose{})
	spoken := speechMaker(t, 0, MosasaurSpeechPose{
		LipRound: .9, LipSpread: .9, TongueReach: 1, TongueLift: 1,
	})
	lip := maths.V(4.24, -.04, .194)
	tip := maths.V(4.48, -.032, 0)
	if neutral.headWithLip(lip) != spoken.headWithLip(lip) ||
		neutral.jawWithLip(lip) != spoken.jawWithLip(lip) ||
		speechTonguePoint(t, neutral, tip) != speechTonguePoint(t, spoken, tip) {
		t.Fatal("speech broke the fully closed lip or tongue pose")
	}
	for _, bad := range []MosasaurSpeechPose{
		{LipRound: math.NaN()}, {LipSpread: -.1}, {TongueReach: 1.01}, {TongueLift: math.Inf(1)},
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
