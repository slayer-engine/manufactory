// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package manufacture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestMosasaurSkeletalBinding
//
//	tests: mosasaurSkeleton.posed, mosasaurSkeleton.carryAxial
//	behaviour: the rig is still at rest, and swimming opens the jaw without parting hinge, vertebrae or skin
//	ft:id=manufacture.mosasaur_skin_rig.mosasaur_skeletal_binding
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSkeletalBinding(t *testing.T) {
	rig, err := mosasaurRestRig()
	if err != nil {
		t.Fatal(err)
	}
	rest := rig.posed(MosasaurSkinPose{})
	for i := range rig.bones.Len() {
		bone := rig.bones.Bone(i)
		if moved := rest[i].Apply(bone.Tail()).Sub(bone.Tail()).Len(); moved > 1e-8 {
			t.Errorf("%s moves in rest pose by %g", bone.Name(), moved)
		}
	}
	pose := MosasaurSkinPose{Phase: 1.30, Amplitude: .4, Gape: .45}
	swim := rig.posed(pose)
	hinge := rig.bones.Bone(rig.jaw).Head()
	if gap := swim[rig.jaw].Apply(hinge).Sub(swim[rig.skull].Apply(hinge)).Len(); gap > 1e-8 {
		t.Fatalf("mandible separated at the hinge by %g m", gap)
	}
	if drop := swim[rig.jaw].Apply(maths.V(4.60, -.07, 0)).Y + .07; drop >= -.25 {
		t.Fatalf("mandible tip did not open, drop = %g m", drop)
	}
	for _, index := range rig.axial {
		bone := rig.bones.Bone(index)
		parent := rig.bones.Bone(bone.Parent())
		if parent.Name() == "skull" {
			continue
		}
		gap := swim[index].Apply(bone.Head()).Sub(swim[bone.Parent()].Apply(parent.Tail())).Len()
		if gap > 1e-8 {
			t.Errorf("separated vertebra %s by %g m", bone.Name(), gap)
		}
	}
	for _, station := range rig.centres {
		a := rig.carryAxial(maths.V(station-1e-5, .17, .2), swim)
		b := rig.carryAxial(maths.V(station+1e-5, .17, .2), swim)
		if delta := a.Sub(b).Len(); math.IsNaN(delta) || delta > 8e-5 {
			t.Errorf("binding is discontinuous across axial station %g: delta %g", station, delta)
		}
	}
}

// TestMosasaurSeededPaintStaysOnRestSkin
//
//	tests: paintedMosasaurMaterial
//	behaviour: one seed paints neck and skull alike and repeats, another differs, and the mouth is unpainted
//	ft:id=manufacture.mosasaur_skin_rig.mosasaur_seeded_paint_stays_on_rest_skin
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurSeededPaintStaysOnRestSkin(t *testing.T) {
	p := maths.V(3.93, .045, .13)
	body := paintedMosasaurMaterial(skinBodyMaterial, 41)
	head := paintedMosasaurMaterial(skinSkullMaterial, 41)
	other := paintedMosasaurMaterial(skinBodyMaterial, 77)
	if body.Texture.At(p) != head.Texture.At(p) || body.Texture.At(p) == other.Texture.At(p) {
		t.Fatal("individual paint either breaks the neck join or ignores its seed")
	}
	again := paintedMosasaurMaterial(skinBodyMaterial, 41)
	if body.Texture.At(p) != again.Texture.At(p) {
		t.Fatal("same seed did not reproduce the coat")
	}
	oralPoint := maths.V(4.35, -.03, 0)
	lining := head.Texture.At(oralPoint)
	if want := skinSkullMaterial.Texture.At(oralPoint); lining != want {
		t.Fatalf("mottling painted the mouth lining: %v want %v", lining, want)
	}
}

// TestMosasaurPectoralsSweepFoldAndFeather
//
//	tests: skinPaddle, mosasaurSkeleton.posed, mosasaurPaddleRig.bindPaddle
//	behaviour: the front paddles sweep 0.7 m and feather on recovery, and the rear ones trim 0.3 m in turns
//	ft:id=manufacture.mosasaur_skin_rig.mosasaur_pectorals_sweep_fold_and_feather
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurPectoralsSweepFoldAndFeather(t *testing.T) {
	rig, err := mosasaurRestRig()
	if err != nil {
		t.Fatal(err)
	}
	paddle := rig.paddles[0][1]
	view := skinPaddle(skinLimbs[0], 1)
	tip := view.points[0]
	reach := func(at maths.Vec) float64 { return at.Sub(paddle.space.origin).Dot(paddle.space.ex) }
	for _, point := range view.points[1:] {
		if reach(point) > reach(tip) {
			tip = point
		}
	}
	if reach(tip) < 1.60 {
		t.Fatalf("pectoral skin reaches only %g m along the paddle rig", reach(tip))
	}
	edge := tip.Add(paddle.space.ey.Scale(.18))
	controls := MosasaurSkinPose{Amplitude: .4, Stroke: MosasaurPectoralStroke}
	front := rig.posed(controls)
	controls.Phase = math.Pi
	back := rig.posed(controls)
	if sweep := math.Abs(paddle.bindPaddle(tip, front).X - paddle.bindPaddle(tip, back).X); sweep < .7 {
		t.Errorf("front paddle sweeps only %g m", sweep)
	}
	controls.Phase = 3 * math.Pi / 2
	recovery := rig.posed(controls)
	feathered := paddle.bindPaddle(edge, recovery).Sub(paddle.bindPaddle(tip, recovery)).Unit()
	rootOnly := recovery[paddle.root].Direction(paddle.space.ey)
	if angle := math.Acos(min(1, feathered.Dot(rootOnly))); angle < .35 {
		t.Errorf("recovery failed to feather the paddle relative to the shoulder: %g rad", angle)
	}

	controls.Steer = -.7
	turnLeft := rig.posed(controls)
	controls.Steer = .7
	turnRight := rig.posed(controls)
	rear := rig.paddles[1][1]
	rearTip := rear.space.origin.Add(rear.space.ex.Scale(rear.span))
	if span := rear.bindPaddle(rearTip, turnLeft).Sub(rear.bindPaddle(rearTip, turnRight)).Len(); span < .30 {
		t.Errorf("rear paddle failed to trim during a turn: %g m", span)
	}
}

// TestMosasaurFinishFiltersRestSpaceScales
//
//	tests: mosasaurFinish.FinishAt
//	behaviour: scale relief is there and repeats at a 0.001 footprint, and is gone at 0.12
//	ft:id=manufacture.mosasaur_skin_rig.mosasaur_finish_filters_rest_space_scales
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurFinishFiltersRestSpaceScales(t *testing.T) {
	finish := mosasaurFinish{seed: 41, base: skinSculptMaterial}
	rest := maths.V(1.42, .20, -.47)
	close, gloss := finish.FinishAt(rest, .001)
	replay, replayGloss := finish.FinishAt(rest, .001)
	if close == (maths.Vec{}) || close != replay || gloss != replayGloss {
		t.Fatal("close relief must be present and deterministic")
	}
	far, _ := finish.FinishAt(rest, .12)
	if far != (maths.Vec{}) {
		t.Fatal("unresolvable relief should be filtered out")
	}
}

// TestMosasaurHeadTurnsAtTheNeckAndCarriesTheHinge
//
//	tests: newSkinMaker
//	behaviour: turning the head moves the nose and jaw hinge together and barely moves the torso
//	ft:id=manufacture.mosasaur_skin_rig.mosasaur_head_turns_at_the_neck_and_carries_the_hinge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-04
func TestMosasaurHeadTurnsAtTheNeckAndCarriesTheHinge(t *testing.T) {
	options := MosasaurSkinOptions{Skeleton: true, VoxelSculpt: true}
	pose := MosasaurSkinPose{Phase: .35, Amplitude: .4, Gape: .22}
	rest, err := newSkinMaker(pose, options)
	if err != nil {
		t.Fatal(err)
	}
	pose.HeadPitch, pose.HeadYaw = .09, -.13
	turned, err := newSkinMaker(pose, options)
	if err != nil {
		t.Fatal(err)
	}
	nose := maths.V(skinSkullTip, 0, 0)
	if turned.head(nose).Sub(rest.head(nose)).Len() < .12 {
		t.Fatal("the skull did not turn at the neck")
	}
	if turned.rig(nose).Sub(turned.head(nose)).Len() > 1e-8 {
		t.Fatal("the sculpted skull separates from the head rig")
	}
	hinge := maths.V(skinHingeX, skinHingeY, 0)
	if turned.head(hinge).Sub(turned.jaw(hinge)).Len() > 1e-8 {
		t.Fatal("the mandible lost the skull hinge")
	}
	back := maths.V(-2, 0, 0)
	if turned.rig(back).Sub(rest.rig(back)).Len() > .045 {
		t.Fatal("the head turn pulled the entire torso")
	}
}
