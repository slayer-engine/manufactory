package manufacture

import "testing"

func TestPreparedReportsItsPipelineFacts(t *testing.T) {
	kind, err := KindNamed("spitzer")
	if err != nil {
		t.Fatal(err)
	}
	made, err := MakeWithComplexity(kind, Sow(1), "quick")
	if err != nil {
		t.Fatal(err)
	}
	ready, err := made.Prepare()
	if err != nil {
		t.Fatal(err)
	}
	profile := ready.Resources()
	if !profile.RetainLocalGeometry || !profile.IndependentPlacement || !profile.NeedsNativeMeasurement || !profile.SharedMaterials || !profile.NeedsFrameStateSnapshot || profile.Geometry.StoredFaces == 0 {
		t.Fatal("incorrect pipeline facts", profile)
	}
}
