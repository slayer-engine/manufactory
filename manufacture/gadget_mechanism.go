package manufacture

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"regexp"
	"strings"

	"github.com/janearc/slayer/gadgets/assembly"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/scene/thing"
	yaml "gopkg.in/yaml.v3"
)

const mechanismVersion = "gadget-assembly/v1"

var mechanismName = regexp.MustCompile("^[a-z][a-z0-9-]*$")

type mechanismSpec struct {
	Version       string                    `yaml:"version"`
	Name          string                    `yaml:"name"`
	Title         string                    `yaml:"title"`
	Sources       []string                  `yaml:"sources"`
	GeometryNotes string                    `yaml:"geometry-notes"`
	Drives        map[string]assembly.Drive `yaml:"drives"`
	Mounts        map[string]mechanismMount `yaml:"mounts,omitempty"`
	Parts         []mechanismNode           `yaml:"parts"`
}

type mechanismMount struct {
	At     [3]float64 `yaml:"at"`
	Rotate [3]float64 `yaml:"rotate-deg,omitempty"`
}

type mechanismNode struct {
	ID     string           `yaml:"id"`
	At     [3]float64       `yaml:"at,omitempty"`
	Rotate [3]float64       `yaml:"rotate-deg,omitempty"`
	Spread [3]float64       `yaml:"explode,omitempty"`
	Cover  bool             `yaml:"cover,omitempty"`
	Joint  *mechanismJoint  `yaml:"joint,omitempty"`
	Repeat *mechanismRepeat `yaml:"repeat,omitempty"`
	Solid  *mechanismSolid  `yaml:"solid,omitempty"`
	Parts  []mechanismNode  `yaml:"parts,omitempty"`
}

type mechanismJoint struct {
	Kind     string   `yaml:"kind"`
	Drive    string   `yaml:"drive"`
	Ratio    *float64 `yaml:"ratio,omitempty"`
	PhaseDeg float64  `yaml:"phase-deg,omitempty"`
	BoreDeg  float64  `yaml:"bore-deg,omitempty"`
	ThrowM   float64  `yaml:"throw-m,omitempty"`
	RodM     float64  `yaml:"rod-m,omitempty"`
}

type mechanismRepeat struct {
	Count   int        `yaml:"count"`
	Step    [3]float64 `yaml:"step,omitempty"`
	TurnDeg float64    `yaml:"turn-deg,omitempty"`
}

type mechanismSolid struct {
	Kind     string     `yaml:"kind"`
	Finish   string     `yaml:"finish"`
	Size     [3]float64 `yaml:"size,omitempty"`
	Radius   float64    `yaml:"radius,omitempty"`
	Bore     float64    `yaml:"bore,omitempty"`
	Length   float64    `yaml:"length,omitempty"`
	SweepDeg float64    `yaml:"sweep-deg,omitempty"`
	Taper    float64    `yaml:"taper,omitempty"`
}

type mechanismPart struct {
	path     string
	solid    mechanismSolid
	motion   thing.Motion
	frames   []mechanismFrame
	animated bool
}

type mechanismFrame struct {
	trans  maths.Subspace
	joint  thing.Motion
	travel float64
}

type mechanismMaker struct {
	count int
	parts []mechanismPart
}

type mechanismView struct {
	name   string
	notes  string
	parts  []mechanismPart
	bounds maths.Box
	mounts map[string]maths.Subspace
}

var mechanismFinishes = map[string]slot{
	"casting": gadgetCasting, "paint": gadgetCover, "steel": gadgetHardware,
	"hot": gadgetExhaust, "dark": gadgetBlack, "fin": gadgetFin,
	"blade": gadgetBlade, "brass": gadgetTip,
}

// ReadGadgetAssembly compiles a versioned YAML mechanism into a maker for
// ordinary set staging. Named paths select subassemblies in installed space.
func ReadGadgetAssembly(file string, raw []byte, component string) (Kind, error) {
	spec, err := readMechanism(raw)
	if err == nil {
		var view mechanismView
		view, err = mechanismSelection(spec, component)
		if err == nil {
			return kind{name: view.name, how: view}, nil
		}
	}
	return Kind{}, fmt.Errorf("%s: gadget assembly: %w", file, err)
}

func readMechanism(raw []byte) (mechanismSpec, error) {
	var spec mechanismSpec
	if len(raw) > 1<<20 {
		return spec, fmt.Errorf("profile exceeds 1 MiB")
	}
	reading := yaml.NewDecoder(bytes.NewReader(raw))
	reading.KnownFields(true)
	if err := reading.Decode(&spec); err != nil {
		return spec, err
	}
	if err := reading.Decode(new(any)); err != io.EOF {
		return spec, fmt.Errorf("expected one YAML document")
	}
	if spec.Version != mechanismVersion || !mechanismName.MatchString(spec.Name) ||
		spec.Title == "" || spec.GeometryNotes == "" || len(spec.Sources) == 0 ||
		len(spec.Parts) == 0 || len(spec.Drives) == 0 {
		return spec, fmt.Errorf("version, name, title, sources, geometry notes, drives and parts are required")
	}
	for name, drive := range spec.Drives {
		if !mechanismName.MatchString(name) {
			return spec, fmt.Errorf("invalid drive name %q", name)
		}
		if err := drive.Validate(); err != nil {
			return spec, fmt.Errorf("drive %q: %w", name, err)
		}
	}
	for _, source := range spec.Sources {
		if !strings.HasPrefix(source, "https://") || len(source) <= len("https://") {
			return spec, fmt.Errorf("invalid source %q", source)
		}
	}
	return spec, nil
}

func mechanismSelection(spec mechanismSpec, component string) (mechanismView, error) {
	full := component == "" || component == "assembled" || component == "exploded" || component == "cutaway"
	build := mechanismMaker{}
	if err := build.expand(spec.Parts, spec.Drives, "", nil, false, component, 0); err != nil {
		return mechanismView{}, err
	}
	view := mechanismView{name: spec.Name, notes: spec.GeometryNotes, mounts: map[string]maths.Subspace{"mount": maths.Local()}}
	for name, mounted := range spec.Mounts {
		if !mechanismName.MatchString(name) || !mechanismVector(mounted.At) || !mechanismVector(mounted.Rotate) {
			return mechanismView{}, fmt.Errorf("invalid mounting frame %q", name)
		}
		view.mounts[name] = maths.NewSubspace(mechanismVec(mounted.At), mechanismRotation(mounted.Rotate), 1)
	}
	if component != "" && component != "assembled" {
		view.name += "-" + strings.ReplaceAll(component, "/", "-")
	}
	for _, part := range build.parts {
		if full || part.path == component || strings.HasPrefix(part.path, component+"/") {
			bounds := part.swept()
			if len(view.parts) == 0 {
				view.bounds = bounds
			} else {
				view.bounds = enclosing(view.bounds, bounds)
			}
			view.parts = append(view.parts, part)
		}
	}
	if len(view.parts) == 0 {
		return view, fmt.Errorf("component %q has no parts", component)
	}
	return view, nil
}

func (build *mechanismMaker) expand(nodes []mechanismNode, drives map[string]assembly.Drive,
	prefix string, frames []mechanismFrame, animated bool, view string, depth int,
) error {
	if depth >= 16 {
		return fmt.Errorf("assembly exceeds 16 nested levels at %s", prefix)
	}
	names := map[string]bool{}
	for _, node := range nodes {
		if !mechanismName.MatchString(node.ID) || (node.Solid == nil) == (len(node.Parts) == 0) {
			return fmt.Errorf("%s%s needs a valid id and either a solid or child parts", prefix, node.ID)
		}
		if !mechanismVector(node.At) || !mechanismVector(node.Rotate) || !mechanismVector(node.Spread) {
			return fmt.Errorf("%s%s has an invalid placement", prefix, node.ID)
		}
		frame, err := node.jointFrame(drives)
		if err != nil {
			return fmt.Errorf("%s%s: %w", prefix, node.ID, err)
		}
		repeat := mechanismRepeat{Count: 1}
		if node.Repeat != nil {
			repeat = *node.Repeat
			if repeat.Count < 2 || repeat.Count > 256 || !mechanismVector(repeat.Step) || !mechanismNumber(repeat.TurnDeg) ||
				(repeat.Step == [3]float64{} && (repeat.TurnDeg == 0 || math.Abs(repeat.TurnDeg)*float64(repeat.Count-1) >= 360)) {
				return fmt.Errorf("%s%s has an invalid repeat", prefix, node.ID)
			}
		}
		if node.Solid != nil {
			if err := node.Solid.validate(); err != nil {
				return fmt.Errorf("%s%s: %w", prefix, node.ID, err)
			}
		}
		for i := range repeat.Count {
			id := node.ID
			if node.Repeat != nil {
				id = fmt.Sprintf("%s-%d", id, i+1)
			}
			if names[id] {
				return fmt.Errorf("duplicate assembly id %s%s", prefix, id)
			}
			names[id] = true
			path := prefix + id
			frame.trans = node.placement(repeat, i, view)
			chain := append(append([]mechanismFrame(nil), frames...), frame)
			moves := animated || frame.joint != nil
			if node.Solid == nil {
				childView := view
				if node.Cover && view == "cutaway" {
					childView = "hidden"
				}
				if err := build.expand(node.Parts, drives, path+"/", chain, moves, childView, depth+1); err != nil {
					return err
				}
				continue
			}
			build.count++
			if build.count > 12_000 {
				return fmt.Errorf("assembly exceeds 12000 solid instances")
			}
			if view == "hidden" || view == "cutaway" && node.Cover {
				continue
			}
			var motion thing.Motion
			for _, placement := range chain {
				step := thing.PlaceMotion(placement.joint, placement.trans)
				motion = thing.WithinMotion(step, motion)
			}
			build.parts = append(build.parts, mechanismPart{path, *node.Solid, motion, chain, moves})
		}
	}
	return nil
}

func mechanismNumber(value float64) bool { return math.Abs(value) <= 100_000 }

func mechanismVector(v [3]float64) bool {
	return mechanismNumber(v[0]) && mechanismNumber(v[1]) && mechanismNumber(v[2])
}

func mechanismVec(v [3]float64) maths.Vec { return maths.V(v[0], v[1], v[2]) }

func (node mechanismNode) placement(repeat mechanismRepeat, index int, view string) maths.Subspace {
	orientation := mechanismRotation(node.Rotate)
	at := mechanismVec(node.At)
	if view == "exploded" {
		at = at.Add(mechanismVec(node.Spread))
	}
	spin := maths.Rotation(maths.ZAxis, repeat.TurnDeg*float64(index)*maths.Degree)
	outside := maths.NewSubspace(mechanismVec(repeat.Step).Scale(float64(index)), spin, 1)
	return maths.NewSubspace(at, orientation, 1).Within(outside)
}

func mechanismRotation(degrees [3]float64) maths.Orientation {
	angle := mechanismVec(degrees).Scale(maths.Degree)
	return maths.Rotation(maths.ZAxis, angle.Z).
		Then(maths.Rotation(maths.YAxis, angle.Y)).
		Then(maths.Rotation(maths.XAxis, angle.X))
}

func (node mechanismNode) jointFrame(drives map[string]assembly.Drive) (mechanismFrame, error) {
	joint := node.Joint
	if joint == nil {
		return mechanismFrame{}, nil
	}
	drive, known := drives[joint.Drive]
	if !known || !mechanismNumber(joint.PhaseDeg) {
		return mechanismFrame{}, fmt.Errorf("unknown drive or invalid phase")
	}
	switch joint.Kind {
	case "spin":
		ratio := 1.0
		if joint.Ratio != nil {
			ratio = *joint.Ratio
		}
		if ratio == 0 || !mechanismNumber(ratio) || joint.ThrowM != 0 || joint.RodM != 0 || joint.BoreDeg != 0 {
			return mechanismFrame{}, fmt.Errorf("invalid spin parameters")
		}
		return mechanismFrame{joint: assembly.Spin{Drive: drive, Ratio: ratio, PhaseDeg: joint.PhaseDeg}}, nil
	case "rod", "piston":
		if joint.Ratio != nil || !mechanismNumber(joint.ThrowM) || !mechanismNumber(joint.RodM) || !mechanismNumber(joint.BoreDeg) {
			return mechanismFrame{}, fmt.Errorf("invalid slider-crank parameters")
		}
		slider := assembly.SliderCrank{Drive: drive, ThrowM: joint.ThrowM, LengthM: joint.RodM,
			PhaseDeg: joint.PhaseDeg, BoreDeg: joint.BoreDeg, Rod: joint.Kind == "rod"}
		if err := slider.Validate(); err != nil {
			return mechanismFrame{}, err
		}
		travel := joint.ThrowM
		if !slider.Rod {
			travel += joint.RodM
		}
		return mechanismFrame{joint: slider, travel: travel}, nil
	default:
		return mechanismFrame{}, fmt.Errorf("unknown joint %q", joint.Kind)
	}
}
