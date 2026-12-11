package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
	yaml "gopkg.in/yaml.v3"
)

const (
	// cavitationRounding is the number of steps in one metre of a written
	// sphere coordinate: three decimal places.
	cavitationRounding = 1000
	// cavitationSphereMaterial is the material every written sphere names.
	cavitationSphereMaterial = "air-bubble"
	// cavitationSource is the source every written block names: chosen by
	// eye, not measured.
	cavitationSource = "eye"
	// cavitationSphereNote heads a written sphere block.
	cavitationSphereNote = "# Authored scene geometry; this distribution " +
		"is not a fluid simulation.\n"
	// propellerFieldNote heads a written vapor-cavity block.
	propellerFieldNote = "# Propeller-tip density field; authored visual " +
		"onset, not a cavitation prediction.\n"
	// propellerFieldName is the key the written vapor field has.
	propellerFieldName = "main-screw"
	// propellerFragmentSeedLimit is the largest fragment seed a scene file
	// can hold exactly: two to the fifty-third.
	propellerFragmentSeedLimit = 1 << 53
	// propellerFragmentScaleLeast is the smallest fragment scale, metres.
	propellerFragmentScaleLeast = 0.001
)

// propellerFieldColour is the linear colour of the written vapor.
var propellerFieldColour = [3]float64{0.82, 0.84, 0.86}

// PropellerFieldConfig holds the choices for one propeller-tip vapor field.
// Origin and axis are in map coordinates (east, north, up). The numbers are
// chosen shot controls; they do not establish cavitation onset.
type PropellerFieldConfig struct {
	Blades            int     `yaml:"blades"`
	FragmentScaleM    float64 `yaml:"fragment-scale-m"`
	FragmentContrast  float64 `yaml:"fragment-contrast"`
	FragmentSeed      uint64  `yaml:"fragment-seed"`
	EastM             float64 `yaml:"east-m"`
	NorthM            float64 `yaml:"north-m"`
	UpM               float64 `yaml:"up-m"`
	AxisEast          float64 `yaml:"axis-east"`
	AxisNorth         float64 `yaml:"axis-north"`
	AxisUp            float64 `yaml:"axis-up"`
	TipRadiusM        float64 `yaml:"tip-radius-m"`
	RPM               float64 `yaml:"rpm"`
	SlipstreamMPS     float64 `yaml:"slipstream-mps"`
	LengthM           float64 `yaml:"length-m"`
	CoreRadiusM       float64 `yaml:"core-radius-m"`
	DensityPerM       float64 `yaml:"density-per-m"`
	PressureDeficitPa float64 `yaml:"pressure-deficit-pa"`
	RecoveryPaPerM    float64 `yaml:"recovery-pa-per-m"`
}

// CavitationSphereBlock returns the scene `spheres:` block for the seeded
// trail the config and pose describe, headed by a comment.
func CavitationSphereBlock(config CavitationConfig, pose CavitationPose) (string, error) {
	particles, err := NewCavitationCloud(config, pose)
	if err != nil {
		return "", err
	}
	type row struct {
		Material string     `yaml:"material"`
		Middle   [3]float64 `yaml:"middle"`
		Radius   float64    `yaml:"radius"`
		Source   string     `yaml:"source"`
	}
	spheres := make(map[string]row, len(particles))
	for index, particle := range particles {
		spheres[fmt.Sprintf("cavitation-%02d", index+1)] = row{
			Material: cavitationSphereMaterial,
			Middle: [3]float64{roundCavitation(particle.EastM),
				roundCavitation(particle.NorthM), roundCavitation(particle.UpM)},
			Radius: roundCavitation(particle.RadiusM),
			Source: cavitationSource,
		}
	}
	raw, err := yaml.Marshal(map[string]map[string]row{"spheres": spheres})
	if err != nil {
		return "", err
	}
	return cavitationSphereNote + string(raw), nil
}

// PropellerFieldBlock returns the scene `vapor-cavities:` block for one
// propeller, headed by a comment. The medium refuses a field out of its
// contract; so does this.
func PropellerFieldBlock(config PropellerFieldConfig) (string, error) {
	if config.FragmentSeed > propellerFragmentSeedLimit {
		return "", errors.New("fragment-seed takes a whole number from 0 to 2^53")
	}
	if config.FragmentScaleM < propellerFragmentScaleLeast {
		return "", errors.New("fragment-scale-m takes a number from 0.001 to 20 m")
	}
	_, err := medium.NewPropellerCavitation(medium.PropellerCavitationConfig{
		Blades:           config.Blades,
		FragmentScaleM:   config.FragmentScaleM,
		FragmentContrast: config.FragmentContrast,
		FragmentSeed:     config.FragmentSeed,
		Origin:           maths.V(config.EastM, config.UpM, -config.NorthM),
		Axis:             maths.V(config.AxisEast, config.AxisUp, -config.AxisNorth),
		TipRadius:        config.TipRadiusM, RPM: config.RPM,
		SlipstreamMPS: config.SlipstreamMPS, LengthM: config.LengthM,
		CoreRadiusM: config.CoreRadiusM, DensityPerM: config.DensityPerM,
		PressureDeficitPa: config.PressureDeficitPa,
		RecoveryPaPerM:    config.RecoveryPaPerM, VisualOnset: true,
	})
	if err != nil {
		return "", err
	}
	raw, err := yaml.Marshal(map[string]map[string]propellerFieldRow{
		"vapor-cavities": {propellerFieldName: newPropellerFieldRow(config)}})
	if err != nil {
		return "", err
	}
	return propellerFieldNote + string(raw), nil
}

// propellerFieldRow is the written form of one vapor field: the scene
// file's keys.
type propellerFieldRow struct {
	Blades           int     `yaml:"blades"`
	FragmentScale    float64 `yaml:"fragment-scale-m"`
	FragmentContrast float64 `yaml:"fragment-contrast"`
	FragmentSeed     uint64  `yaml:"fragment-seed"`
	Colour           struct {
		SrgbLinear [3]float64 `yaml:"srgb_linear"`
	} `yaml:"colour"`
	Origin          [3]float64 `yaml:"origin"`
	Axis            [3]float64 `yaml:"axis"`
	TipRadius       float64    `yaml:"tip-radius"`
	RPM             float64    `yaml:"rpm"`
	Slipstream      float64    `yaml:"slipstream-mps"`
	Length          float64    `yaml:"length-m"`
	CoreRadius      float64    `yaml:"core-radius-m"`
	Density         float64    `yaml:"density-per-m"`
	PressureDeficit float64    `yaml:"pressure-deficit-pa"`
	Recovery        float64    `yaml:"recovery-pa-per-m"`
	VisualOnset     bool       `yaml:"visual-onset"`
	ClearWater      bool       `yaml:"clear-water"`
	Source          string     `yaml:"source"`
}

// newPropellerFieldRow lays the config out as the scene file's keys.
func newPropellerFieldRow(config PropellerFieldConfig) propellerFieldRow {
	row := propellerFieldRow{
		Blades:           config.Blades,
		FragmentScale:    config.FragmentScaleM,
		FragmentContrast: config.FragmentContrast,
		FragmentSeed:     config.FragmentSeed,
		Origin:           [3]float64{config.EastM, config.NorthM, config.UpM},
		Axis:             [3]float64{config.AxisEast, config.AxisNorth, config.AxisUp},
		TipRadius:        config.TipRadiusM, RPM: config.RPM,
		Slipstream: config.SlipstreamMPS, Length: config.LengthM,
		CoreRadius: config.CoreRadiusM, Density: config.DensityPerM,
		PressureDeficit: config.PressureDeficitPa,
		Recovery:        config.RecoveryPaPerM, VisualOnset: true,
		ClearWater: true, Source: cavitationSource}
	row.Colour.SrgbLinear = propellerFieldColour
	return row
}

// roundCavitation rounds value to three decimal places.
func roundCavitation(value float64) float64 {
	return math.Round(value*cavitationRounding) / cavitationRounding
}
