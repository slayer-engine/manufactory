package cluster

import (
	"fmt"
	"math"
)

// FluxCoupling maps a radiation or particle flux signal onto a spectral shift
// (in nanometres) and intensity gain for Cherenkov-tinted or phosphor-shifted
// readouts. Pure data: no rendering imports.
type FluxCoupling struct {
	Signal     string  `yaml:"signal,omitempty"`
	BaseNm     float64 `yaml:"base-nm,omitempty"`
	ShiftNmPer float64 `yaml:"shift-nm-per,omitempty"`
	MinNm      float64 `yaml:"min-nm,omitempty"`
	MaxNm      float64 `yaml:"max-nm,omitempty"`
	GlowGain   float64 `yaml:"glow-gain,omitempty"`
}

// Validate checks that the coupling has a signal name, finite bounds with
// MinNm <= MaxNm, and a non-negative GlowGain.
func (fc FluxCoupling) Validate() error {
	if fc.Signal == "" {
		return fmt.Errorf("%w: flux coupling has no signal", ErrCluster)
	}
	if !finite(fc.BaseNm) || !finite(fc.ShiftNmPer) || !finite(fc.MinNm) || !finite(fc.MaxNm) {
		return fmt.Errorf("%w: flux coupling %q has non-finite wavelengths", ErrCluster, fc.Signal)
	}
	if fc.MinNm <= 0 || fc.MaxNm < fc.MinNm {
		return fmt.Errorf("%w: flux coupling %q wavelength bounds [%v, %v] invalid",
			ErrCluster, fc.Signal, fc.MinNm, fc.MaxNm)
	}
	if !finite(fc.GlowGain) || fc.GlowGain < 0 {
		return fmt.Errorf("%w: flux coupling %q glow gain %v must be finite and >= 0",
			ErrCluster, fc.Signal, fc.GlowGain)
	}
	return nil
}

// Evaluate returns the clamped shifted wavelength (nm) and glow multiplier at flux.
func (fc FluxCoupling) Evaluate(flux float64) (nm, gain float64) {
	if flux < 0 {
		flux = 0
	}
	nm = fc.BaseNm + fc.ShiftNmPer*flux
	if nm < fc.MinNm {
		nm = fc.MinNm
	} else if nm > fc.MaxNm {
		nm = fc.MaxNm
	}
	return nm, 1.0 + fc.GlowGain*flux
}

// SightOptics records physical parameters for multi-tube sight-glass parallax
// and meniscus refraction (in millimetres and dimensionless IOR).
type SightOptics struct {
	TubeCount  int     `yaml:"tube-count,omitempty"`
	BoreMM     float64 `yaml:"bore-mm,omitempty"`
	WallMM     float64 `yaml:"wall-mm,omitempty"`
	FluidIOR   float64 `yaml:"fluid-ior,omitempty"`
	GlassIOR   float64 `yaml:"glass-ior,omitempty"`
	MeniscusMM float64 `yaml:"meniscus-mm,omitempty"`
}

// Validate checks positive tube count, dimensions, refractive indices >= 1,
// and finite meniscus height.
func (so SightOptics) Validate() error {
	if so.TubeCount < 1 {
		return fmt.Errorf("%w: sight optics needs at least 1 tube, got %d", ErrCluster, so.TubeCount)
	}
	if !finite(so.BoreMM) || so.BoreMM <= 0 || !finite(so.WallMM) || so.WallMM < 0 {
		return fmt.Errorf("%w: sight optics bore/wall (%v, %v mm) invalid", ErrCluster, so.BoreMM, so.WallMM)
	}
	if !finite(so.FluidIOR) || so.FluidIOR < 1 || !finite(so.GlassIOR) || so.GlassIOR < 1 {
		return fmt.Errorf("%w: sight optics IORs (fluid=%v, glass=%v) must be >= 1",
			ErrCluster, so.FluidIOR, so.GlassIOR)
	}
	if !finite(so.MeniscusMM) {
		return fmt.Errorf("%w: sight optics meniscus %v must be finite", ErrCluster, so.MeniscusMM)
	}
	return nil
}

// ParallaxOffsetMM computes the apparent vertical level shift (mm) caused by
// viewing through the glass wall at incidence angleRad from normal.
func (so SightOptics) ParallaxOffsetMM(angleRad float64) float64 {
	if so.WallMM <= 0 || angleRad == 0 {
		return 0
	}
	sinI := math.Sin(angleRad)
	sinR := sinI / so.GlassIOR
	if math.Abs(sinR) >= 1 {
		return 0
	}
	return so.WallMM * (math.Tan(angleRad) - sinR/math.Sqrt(1-sinR*sinR))
}

// Interlock expresses a mechanical detent or lockout between a guard signal
// (e.g. "scram") and a target control signal (e.g. "telegraph"). When
// guardValue >= GuardAt, any targetValue > TargetMax is physically blocked.
type Interlock struct {
	ID        string  `yaml:"id,omitempty"`
	Guard     string  `yaml:"guard,omitempty"`
	GuardAt   float64 `yaml:"guard-at,omitempty"`
	Target    string  `yaml:"target,omitempty"`
	TargetMax float64 `yaml:"target-max,omitempty"`
}

// Validate checks that the interlock names both signals with finite thresholds.
func (il Interlock) Validate() error {
	if il.ID == "" {
		return fmt.Errorf("%w: interlock has no id", ErrCluster)
	}
	if il.Guard == "" || il.Target == "" {
		return fmt.Errorf("%w: interlock %q needs both guard and target signals", ErrCluster, il.ID)
	}
	if il.Guard == il.Target {
		return fmt.Errorf("%w: interlock %q cannot guard itself (%q)", ErrCluster, il.ID, il.Guard)
	}
	if !finite(il.GuardAt) || !finite(il.TargetMax) {
		return fmt.Errorf("%w: interlock %q thresholds must be finite", ErrCluster, il.ID)
	}
	return nil
}

// Permits reports whether targetValue is mechanically allowed when the guard
// signal is at guardValue.
func (il Interlock) Permits(guardValue, targetValue float64) bool {
	if guardValue >= il.GuardAt && targetValue > il.TargetMax {
		return false
	}
	return true
}
