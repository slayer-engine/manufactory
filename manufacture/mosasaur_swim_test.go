// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestMosasaurSwimSpreadsRecoveryBendAlongBlade
//
//	tests: mosasaurSkeleton.posed, mosasaurPaddleRig.bindPaddle
//	behaviour: in recovery the paddle's trailing edge turns at most 0.14 rad a step and stretches within limits
//	ft:id=manufacture.mosasaur_swim.mosasaur_swim_spreads_recovery_bend_along_blade
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSwimSpreadsRecoveryBendAlongBlade(t *testing.T) {
	rig, err := mosasaurRestRig()
	if err != nil {
		t.Fatal(err)
	}
	paddle := rig.paddles[0][1]
	pose := MosasaurSkinPose{Phase: 1.5 * math.Pi, Amplitude: .4, Stroke: MosasaurPectoralStroke}
	frames := rig.posed(pose)
	previousPoint, previousEdge := maths.Vec{}, maths.Vec{}
	maxTurn, minStretch, maxStretch := 0., math.Inf(1), 0.
	const step = .03
	for index := range 25 {
		rest := paddle.space.origin.Add(paddle.space.ex.Scale(.30 + step*float64(index))).
			Sub(paddle.space.ey.Scale(.28))
		point := paddle.bindPaddle(rest, frames)
		if index > 0 {
			edge := point.Sub(previousPoint)
			stretch := edge.Len() / step
			minStretch, maxStretch = min(minStretch, stretch), max(maxStretch, stretch)
			if index > 1 {
				turn := math.Acos(max(-1, min(1, edge.Unit().Dot(previousEdge.Unit()))))
				maxTurn = max(maxTurn, turn)
			}
			previousEdge = edge
		}
		previousPoint = point
	}
	t.Logf("recovery trailing edge: max tangent change %.3f rad, length ratio %.3f–%.3f", maxTurn, minStretch, maxStretch)
	if maxTurn > .14 || minStretch < .72 || maxStretch > 1.30 {
		t.Fatal("recovery bends or stretches the trailing edge too sharply")
	}
}

// TestMosasaurSwimSeparatesInsideAndOutsideRearTrim
//
//	tests: mosasaurSkeleton.posed, mosasaurPaddleRig.bindPaddle
//	behaviour: in a turn the inside rear paddle's tip goes down and the outside one's goes up
//	ft:id=manufacture.mosasaur_swim.mosasaur_swim_separates_inside_and_outside_rear_trim
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSwimSeparatesInsideAndOutsideRearTrim(t *testing.T) {
	rig, err := mosasaurRestRig()
	if err != nil {
		t.Fatal(err)
	}
	pose := MosasaurSkinPose{Phase: 1.12, Amplitude: .4, Stroke: MosasaurPectoralStroke}
	level := rig.posed(pose)
	for _, steer := range []float64{-.75, .75} {
		pose.Steer = steer
		turn := rig.posed(pose)
		for index, paddle := range rig.paddles[1] {
			tip := paddle.space.origin.Add(paddle.space.ex.Scale(paddle.stalk + 1.33*paddle.span))
			delta := paddle.bindPaddle(tip, turn).Sub(paddle.bindPaddle(tip, level))
			inside := float64(2*index-1)*steer > 0
			t.Logf("steer %.2f, inside %v: rear tip displacement %v", steer, inside, delta)
			if (inside && delta.Y > -.19) || (!inside && delta.Y < .15) {
				t.Errorf("rear trim does not differentiate the raised and lowered paddles")
			}
		}
	}
}

// TestMosasaurSwimSocketKeepsTheTrailingBladeWithItsBones
//
//	tests: mosasaurSkeleton.posed, mosasaurSkeleton.bindSwimmingBody, mosasaurPaddleRig.bindPaddle
//	behaviour: the body binding follows each paddle's trailing blade within 15 mm and has no jump at the socket
//	ft:id=manufacture.mosasaur_swim.mosasaur_swim_socket_keeps_the_trailing_blade_with_its_bones
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSwimSocketKeepsTheTrailingBladeWithItsBones(t *testing.T) {
	rig, err := mosasaurRestRig()
	if err != nil {
		t.Fatal(err)
	}
	frames := rig.posed(MosasaurSkinPose{Phase: 1.5 * math.Pi, Amplitude: .4, Stroke: MosasaurPectoralStroke, Steer: .62})
	for _, limbs := range rig.paddles {
		for _, paddle := range limbs {
			rest := paddle.space.origin.Add(paddle.space.ex.Scale(paddle.stalk + .64*paddle.span)).
				Sub(paddle.space.ey.Scale(.37 * paddle.span))
			if slip := rig.bindSwimmingBody(rest, frames, true).Sub(paddle.bindPaddle(rest, frames)).Len(); slip > .015 {
				t.Errorf("joined trailing blade slips %.3f m at %v", slip, rest)
			}
			// The old chord cutoff was hard at .49 of the blade scale.
			edge := paddle.space.origin.Add(paddle.space.ex.Scale(paddle.stalk + .42*paddle.span)).
				Sub(paddle.space.ey.Scale(.49 * paddle.span))
			a := edge.Add(paddle.space.ey.Scale(.0001))
			b := edge.Sub(paddle.space.ey.Scale(.0001))
			if jump := rig.bindSwimmingBody(a, frames, true).Sub(rig.bindSwimmingBody(b, frames, true)).Len(); jump > .002 {
				t.Errorf("socket bind jumps %.3f m across neighbouring points", jump)
			}
		}
	}
}

// TestMosasaurSwimFollowsThroughBehindThePaddles
//
//	tests: mosasaurAxialSwimAngle
//	behaviour: in the pectoral stroke the hip stays nearly still and the fluke swings a little, late in the cycle
//	ft:id=manufacture.mosasaur_swim.mosasaur_swim_follows_through_behind_the_paddles
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSwimFollowsThroughBehindThePaddles(t *testing.T) {
	pose := MosasaurSkinPose{Amplitude: .4, Stroke: MosasaurPectoralStroke}
	const hip, fluke = -2.8, -6.4
	var hipPeak, flukePeak float64
	flukePhase := 0.
	for sample := range 128 {
		pose.Phase = 2 * math.Pi * float64(sample) / 128
		hipPeak = max(hipPeak, math.Abs(mosasaurAxialSwimAngle(hip, pose)))
		if angle := mosasaurAxialSwimAngle(fluke, pose); angle > flukePeak {
			flukePeak, flukePhase = angle, pose.Phase
		}
	}
	t.Logf("pectoral axial sweep: %.3f rad at hip, %.3f at fluke; fluke peak at phase %.3f", hipPeak, flukePeak, flukePhase)
	if hipPeak > .04 || flukePeak < .13 || flukePeak > .20 || flukePhase < 4.35 {
		t.Fatal("pectoral stroke lacks a steady hip or restrained, delayed follow-through")
	}
}
