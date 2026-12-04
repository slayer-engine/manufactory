package manufacture

import (
	"math"
	"testing"

	"github.com/janearc/slayer/maths"
)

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
	lining := head.Texture.At(maths.V(4.35, -.03, 0))
	if lining != skinLiningColour {
		t.Fatalf("mottling painted the mouth lining: %v", lining)
	}
}
