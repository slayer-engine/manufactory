package registry

import (
	"slices"

	"github.com/slayer-engine/manufactory/manufacture"
)

// builtThing is what an entry of a built thing needs beyond its row.
type builtThing struct {
	attributes Attributes
	maker      Maker
}

// Why a built thing cannot say what a living thing can.
const (
	reasonNoEra    = "no dated source is authored for it"
	reasonNoExtent = "its size is found by building it, which the " +
		"registry does not do"
	reasonNoPowers = "what it powers is not authored"
	byJ58Powers    = "registry, first entries: the J58 is the A-12's engine"
)

// Turbine exhibit rows: the rotor blades and stator vanes of each of
// two stages, their spacing in millimetres and their finish. Picked: the
// two-stage exhibit the exhibit's own test builds.
var (
	exhibitRotorBlades = []int{11, 15}
	exhibitStatorVanes = []int{9, 13}
)

// The rest of the exhibit's description, and the name its mechanism file
// is read under.
const (
	exhibitRowSpacing = 170
	exhibitFinish     = "copper"
	exhibitFile       = "turbine-exhibit.yaml"
)

// machine is the attributes every built thing shares: a machine has no
// range and no season, and its era and size are not yet said.
func machine(powers Answer[[]string]) Attributes {
	return Attributes{
		Range:  NotApplicableAnswer[Range](),
		Era:    UnknownAnswer[Era](reasonNoEra),
		Size:   UnknownAnswer[Size](reasonNoExtent),
		Season: SeasonNotApplicable,
		Powers: powers,
	}
}

// builtThings are the built things the registry holds, by id. Each
// wraps the constructor manufactory already has, unchanged.
func builtThings() map[string]builtThing {
	unpowered := UnknownAnswer[[]string](reasonNoPowers)
	engineOfA12 := KnownAnswer([]string{shortA12},
		Provenance{Basis: Authored, By: byJ58Powers})
	return map[string]builtThing{
		"J58": {attributes: machine(engineOfA12), maker: makeJ58},
		"A12": {attributes: machine(NotApplicableAnswer[[]string]()),
			maker: makeA12},
		"V12":            {attributes: machine(unpowered), maker: makeV12},
		"TurbineExhibit": {attributes: machine(unpowered),
			maker: makeTurbineExhibit},
	}
}

// makeJ58 builds the J58 as manufactory names it.
func makeJ58(Options) (manufacture.Kind, error) {
	return manufacture.KindNamed("j58")
}

// makeA12 builds the A-12 display, in the view and with the plume asked.
func makeA12(options Options) (manufacture.Kind, error) {
	return manufacture.JetDisplayEffect(manufacture.A12DisplayKind,
		options.View, options.Afterburner)
}

// makeV12 builds the V12 from its packaged display profile.
func makeV12(Options) (manufacture.Kind, error) {
	spec, err := manufacture.ReadVEngineDisplay("wide-v12.yaml",
		manufacture.EmbeddedWideV12Profile())
	if err != nil {
		return manufacture.Kind{}, err
	}
	return manufacture.VEngineDisplay(spec)
}

// makeTurbineExhibit joins the exhibit's description, which writes a
// gadget mechanism file, to a kind: the mechanism is read as an assembly.
func makeTurbineExhibit(Options) (manufacture.Kind, error) {
	raw, err := manufacture.TurbineExhibit{
		RotorBlades: slices.Clone(exhibitRotorBlades),
		StatorVanes: slices.Clone(exhibitStatorVanes),
		RowSpacingMM: exhibitRowSpacing, Finish: exhibitFinish}.Mechanism()
	if err != nil {
		return manufacture.Kind{}, err
	}
	return manufacture.ReadGadgetAssembly(exhibitFile, raw, "")
}
