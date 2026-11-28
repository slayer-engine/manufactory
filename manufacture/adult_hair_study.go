package manufacture

import (
	"github.com/janearc/slayer/manufacture/animals/vertebrates/mammals/primates"
	"github.com/janearc/slayer/materials/fibre"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/noise"
	"github.com/janearc/slayer/scene/thing"
)

// hairStyle gives the scalp and body study populations independent
// materials and draws. The ordinary human references omit body hair.
func (row adultHumanStudy) hairStyle(from seed) (primates.HumanHair, error) {
	var style primates.HumanHair
	if !row.bareScalp {
		material, err := row.scalpMaterial()
		if err != nil {
			return primates.HumanHair{}, err
		}
		style.Scalp = &primates.ScalpHair{
			Seed: from.number, Length: longestStudyStrand, Material: material,
			Line: primates.Hairline{FrontRise: .003, TempleRecession: .005, Peak: .0015, Asymmetry: .002},
			Part: -.018, Curl: .22,
		}
		if row.mediumScalp {
			style.Scalp.Style = primates.PartedMedium
			style.Scalp.Length = 0
			style.Scalp.Curl = .39
			style.Scalp.MediumSweep = .94
			style.Scalp.CrownLift = row.crownLift
			style.Scalp.ScalpField = row.scalpField
			if row.fieldWisps {
				style.Scalp.FieldWisps = &primates.ScalpWispShape{}
			}
		}
	}
	if row.bodyHair {
		model, err := fibre.New(fibre.Optics{
			Index: 1.55, Absorption: maths.RGB(.50, .87, 1.33),
			Longitudinal: .36, Azimuthal: .43, Cuticle: .04,
		})
		if err != nil {
			return primates.HumanHair{}, err
		}
		style.Body = &primates.BodyHair{
			Seed:    noise.Mix(from.number ^ 0x626f64792d686169),
			Density: 65_000, Length: .014, Radius: .000071,
			Regions:  primates.BodyHairRegions{Arms: .80, Legs: .70},
			Material: &thing.Material{Name: "forearm and shin fibres", Fibre: model},
		}
	}
	return style, nil
}
