package registry

import (
	"errors"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture"
)

// builtThing is what an entry of a built thing needs beyond its row.
type builtThing struct {
	attributes Attributes
	maker      Maker
	// file is what it is made from, under manufacture.
	file string
	// sort and source are those of an engine: see Entry.
	sort   string
	source func(Options) (Source, error)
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
		"J58": {attributes: machine(engineOfA12), maker: makeJ58, file: "j58.yaml"},
		"A12": {attributes: machine(NotApplicableAnswer[[]string]()),
			maker: makeA12, file: "a12_display.go"},
		"V12": {attributes: machine(unpowered), maker: makeV12, file: "wide-v12.yaml",
			sort: sortEngine, source: sourceV12},
		"TurbineExhibit": {attributes: machine(unpowered),
			maker: makeTurbineExhibit, file: "turbine_exhibit.go"},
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

// v12File is the name the V12's packaged display profile is read under,
// and the label of its identity.
const v12File = "wide-v12.yaml"

// makeV12 builds the V12 from its packaged display profile: the whole
// engine, or the part the options name, with a bank and cylinder for a
// piston.
func makeV12(options Options) (manufacture.Kind, error) {
	spec, err := manufacture.ReadVEngineDisplay(v12File,
		manufacture.EmbeddedWideV12Profile())
	if err != nil {
		return manufacture.Kind{}, err
	}
	if options.Component == "" {
		if options.Bank != "" || options.Cylinder != 0 {
			return manufacture.Kind{}, errPistonNeedsComponent
		}
		return manufacture.VEngineDisplay(spec)
	}
	kind, _, err := manufacture.VEngineComponent(spec, options.Component,
		options.Bank, options.Cylinder)
	return kind, err
}

// errPistonNeedsComponent is the refusal of a bank or cylinder with no
// component to take it.
var errPistonNeedsComponent = errors.New("bank and cylinder require an " +
	"engine component")

// sourceV12 is the V12's packaged profile, which a recipe takes its
// identity from. The V12 reads no library.
func sourceV12(Options) (Source, error) {
	return Source{Label: v12File, Raw: manufacture.EmbeddedWideV12Profile()},
		nil
}

// makeTurbineExhibit joins the exhibit's description, which writes a
// gadget mechanism file, to a kind: the mechanism is read as an assembly.
func makeTurbineExhibit(Options) (manufacture.Kind, error) {
	raw, err := manufacture.TurbineExhibit{
		RotorBlades:  slices.Clone(exhibitRotorBlades),
		StatorVanes:  slices.Clone(exhibitStatorVanes),
		RowSpacingMM: exhibitRowSpacing, Finish: exhibitFinish}.Mechanism()
	if err != nil {
		return manufacture.Kind{}, err
	}
	return manufacture.ReadGadgetAssembly(exhibitFile, raw, "")
}
