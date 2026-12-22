// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cluster

import (
	"errors"
	"math"
	"testing"
)

// TestClusterGapsValidAndEvaluate
//
//	tests: FluxCoupling.Validate, FluxCoupling.Evaluate, SightOptics.Validate, SightOptics.ParallaxOffsetMM, Interlock.Validate, Interlock.Permits
//	behaviour: valid flux shift, sight-glass parallax, and scram interlock evaluate deterministically
//	ft:id=cluster.gaps.cluster_gaps_valid_and_evaluate
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestClusterGapsValidAndEvaluate(t *testing.T) {
	fc := FluxCoupling{
		Signal: "core-flux", BaseNm: 540, ShiftNmPer: -20,
		MinNm: 420, MaxNm: 620, GlowGain: 0.5,
	}
	if err := fc.Validate(); err != nil {
		t.Fatalf("FluxCoupling.Validate: %v", err)
	}
	if nm, gain := fc.Evaluate(3); nm != 480 || gain != 2.5 {
		t.Fatalf("Evaluate(3) = (%v, %v), want (480, 2.5)", nm, gain)
	}
	if nm, _ := fc.Evaluate(20); nm != 420 {
		t.Fatalf("Evaluate(20) clamp nm = %v, want 420", nm)
	}

	so := SightOptics{TubeCount: 3, BoreMM: 18, WallMM: 6, FluidIOR: 1.33, GlassIOR: 1.5, MeniscusMM: 1.8}
	if err := so.Validate(); err != nil {
		t.Fatalf("SightOptics.Validate: %v", err)
	}
	if off := so.ParallaxOffsetMM(0.25); !(off > 0) || math.IsNaN(off) {
		t.Fatalf("ParallaxOffsetMM(0.25) = %v, want > 0", off)
	}

	il := Interlock{ID: "scram-blocks-flank", Guard: "scram", GuardAt: 1, Target: "telegraph", TargetMax: 0}
	if err := il.Validate(); err != nil {
		t.Fatalf("Interlock.Validate: %v", err)
	}
	if !il.Permits(0, 1) {
		t.Fatalf("expected FLANK permitted when scram is off")
	}
	if il.Permits(1, 1) {
		t.Fatalf("expected FLANK blocked when scram is active")
	}
}

// TestClusterGapsRefuseInvalidSpecs
//
//	tests: FluxCoupling.Validate, SightOptics.Validate, Interlock.Validate
//	behaviour: invalid flux, sight optics, and self-guarding interlock wrap ErrCluster
//	anti-test of: TestClusterGapsValidAndEvaluate
//	ft:id=cluster.gaps.cluster_gaps_refuse_invalid_specs
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestClusterGapsRefuseInvalidSpecs(t *testing.T) {
	if err := (FluxCoupling{BaseNm: 500, MinNm: 600, MaxNm: 400}).Validate(); !errors.Is(err, ErrCluster) {
		t.Fatalf("expected ErrCluster for bad FluxCoupling, got %v", err)
	}
	if err := (SightOptics{TubeCount: 0, BoreMM: 10, FluidIOR: 0.9, GlassIOR: 1.5}).Validate(); !errors.Is(err, ErrCluster) {
		t.Fatalf("expected ErrCluster for bad SightOptics, got %v", err)
	}
	if err := (Interlock{ID: "self", Guard: "scram", Target: "scram"}).Validate(); !errors.Is(err, ErrCluster) {
		t.Fatalf("expected ErrCluster for self-guarding Interlock, got %v", err)
	}
}
