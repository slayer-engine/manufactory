package manufacture

import (
	_ "embed"
	"fmt"
	"math"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/maths"
)

const (
	// WideV12Kind names the catalogue's built-in V12 specimen.
	WideV12Kind = "wide-v12"
	// VEngineDisplayKind names a display built from a custom recipe.
	VEngineDisplayKind = "v-engine-display"
)

// VEngineDisplaySpec describes a static two-bank display model. Counts and
// bore, stroke and angle are recipe inputs. Accessory geometry is authored
// relative to the bore and does not specify operating parameters.
type VEngineDisplaySpec struct {
	Cylinders                int     `yaml:"cylinders"`
	BankAngleDeg             float64 `yaml:"bank-angle-deg"`
	BoreMM                   float64 `yaml:"bore-mm"`
	StrokeMM                 float64 `yaml:"stroke-mm"`
	ValvesPerCylinder        int     `yaml:"valves-per-cylinder"`
	PlugsPerCylinder         int     `yaml:"plugs-per-cylinder"`
	DirectInjection          bool    `yaml:"direct-injection"`
	HydraulicValvetrain      bool    `yaml:"hydraulic-valvetrain"`
	CrankSupercharger        bool    `yaml:"crank-centrifugal-supercharger"`
	HotVTwinTurbos           bool    `yaml:"hot-v-twin-turbos"`
	StructuralIntercoolers   bool    `yaml:"structural-air-water-intercoolers"`
	CrankGenerator           bool    `yaml:"crank-generator"`
	ElectricDrySump          bool    `yaml:"electric-dry-sump"`
	ExhaustInjectionDisplays bool    `yaml:"exhaust-injection-displays"`
	ExplodedCylinderBank     bool    `yaml:"exploded-cylinder-bank"`
}

//go:embed wide-v12.yaml
var wideV12Raw []byte

//go:embed v-engine-display.schema.json
var vEngineSchemaRaw []byte

var vEngineSchema, vEngineSchemaError = yamlfile.NewSchema("v-engine-display.schema.json", vEngineSchemaRaw)
var wideV12Spec, wideV12Error = ReadVEngineDisplay("wide-v12.yaml", wideV12Raw)

// ReadVEngineDisplay checks a Puzzlemouth YAML or JSON recipe.
func ReadVEngineDisplay(file string, raw []byte) (VEngineDisplaySpec, error) {
	if vEngineSchemaError != nil {
		return VEngineDisplaySpec{}, vEngineSchemaError
	}
	node, err := vEngineSchema.Read(file, raw)
	if err != nil {
		return VEngineDisplaySpec{}, err
	}
	var spec VEngineDisplaySpec
	if err := node.Decode(&spec); err != nil {
		return VEngineDisplaySpec{}, err
	}
	if err := spec.check(); err != nil {
		return VEngineDisplaySpec{}, fmt.Errorf("%s: %w", file, err)
	}
	return spec, nil
}

func (spec VEngineDisplaySpec) check() error {
	bounded := func(x, low, high float64) bool { return x >= low && x <= high }
	if spec.Cylinders < 4 || spec.Cylinders > 16 || spec.Cylinders%2 != 0 {
		return fmt.Errorf("engine display needs an even cylinder count from 4 through 16")
	}
	if !bounded(spec.BankAngleDeg, 60, 150) || !bounded(spec.BoreMM, 20, 300) ||
		!bounded(spec.StrokeMM, 10, 450) {
		return fmt.Errorf("engine display angle, bore or stroke outside its geometry range")
	}
	if spec.ValvesPerCylinder < 2 || spec.ValvesPerCylinder > 6 ||
		spec.PlugsPerCylinder < 0 || spec.PlugsPerCylinder > 3 {
		return fmt.Errorf("engine display supports 2–6 valve and 0–3 plug figures per cylinder")
	}
	if (spec.StructuralIntercoolers || spec.ExhaustInjectionDisplays) && !spec.HotVTwinTurbos {
		return fmt.Errorf("engine display needs the paired turbos for these cooler or exhaust fittings")
	}
	if spec.ElectricDrySump && !spec.CrankGenerator {
		return fmt.Errorf("engine display needs the generator for the electric dry-sump module")
	}
	return nil
}

// DisplacementLitres is swept cylinder volume in litres (one litre is one
// million cubic millimetres).
func (spec VEngineDisplaySpec) DisplacementLitres() float64 {
	return math.Pi * spec.BoreMM * spec.BoreMM * spec.StrokeMM * float64(spec.Cylinders) / 4e6
}

// VEngineDisplay returns a placeable engine from a checked display recipe.
func VEngineDisplay(spec VEngineDisplaySpec) (Kind, error) {
	if err := spec.check(); err != nil {
		return Kind{}, err
	}
	layout := vEngineLayout{spec: spec, bore: spec.BoreMM / 1000, stroke: spec.StrokeMM / 1000}
	b := layout.bore
	half := layout.length() / 2
	return kind{name: VEngineDisplayKind, how: engineGadget{
		halfWidth: 4.65*b + layout.stroke, height: 5.8*b + layout.stroke,
		front: -half - 3.1*b, rear: half + 2.25*b, build: layout.build,
	}}, nil
}

type vEngineLayout struct {
	spec         VEngineDisplaySpec
	bore, stroke float64
}

func (e vEngineLayout) pitch() float64  { return 1.28 * e.bore }
func (e vEngineLayout) length() float64 { return float64(e.spec.Cylinders/2) * e.pitch() }
func (e vEngineLayout) station(i int) float64 {
	return (float64(i) - float64(e.spec.Cylinders/2-1)/2) * e.pitch()
}

func (e vEngineLayout) bank(side float64) maths.Subspace {
	return vBankPose(side, e.spec.BankAngleDeg, maths.V(side*.54*e.bore, 1.56*e.bore, 0))
}

func vBankPose(side, angle float64, origin maths.Vec) maths.Subspace {
	return maths.NewSubspace(origin, maths.Rotation(maths.ZAxis, -side*(angle/2)*maths.Degree), 1)
}
