package manufacture

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"time"

	"github.com/slayer-engine/manufactory/cluster"
	valued "github.com/slayer-engine/manufactory/cluster/joint"
	"github.com/slayer-engine/manufactory/cluster/scale"
	reading "github.com/slayer-engine/manufactory/cluster/signal"
	"github.com/slayer-engine/scrith/scene/thing"
)

// gaugeMostSeconds is the most seconds a profile may write for a time,
// either side of nought. Picked by the cluster work, 2026-12-15: about
// thirty one years, which is far beyond any run and far below what a
// duration holds, so that no time written here can overflow.
const gaugeMostSeconds = 1e9

// gaugeMostSolids is how many solids an assembly may have. It is the
// limit expand holds every solid and every instrument's solid to, and it
// is defined by that: the two must agree.
const gaugeMostSolids = 12_000

// mechanismSignal is one signal as a profile writes it: exactly one
// of its fields, each holding what the type of package signal it is
// named for holds, with times in seconds. A map, a sum and a lag
// name other signals of the same profile, or ones bound from
// outside.
type mechanismSignal struct {
	Const  *float64         `yaml:"const,omitempty"`
	Ramp   *mechanismRamp   `yaml:"ramp,omitempty"`
	Table  *mechanismTable  `yaml:"table,omitempty"`
	Map    *mechanismMap    `yaml:"map,omitempty"`
	Sum    []string         `yaml:"sum,omitempty"`
	Wobble *mechanismWobble `yaml:"wobble,omitempty"`
	Lag    *mechanismLag    `yaml:"lag,omitempty"`
}

// mechanismRamp is package signal's Ramp as a profile writes it.
type mechanismRamp struct {
	From   float64 `yaml:"from"`
	To     float64 `yaml:"to"`
	StartS float64 `yaml:"start-s,omitempty"`
	OverS  float64 `yaml:"over-s,omitempty"`
}

// mechanismTable is package signal's Table as a profile writes it.
type mechanismTable struct {
	TimesS []float64 `yaml:"times-s"`
	Values []float64 `yaml:"values"`
}

// mechanismMap is package signal's Map as a profile writes it. It clamps
// when it gives a least or a most, and then must give both.
type mechanismMap struct {
	Of     string   `yaml:"of"`
	Scale  float64  `yaml:"scale"`
	Offset float64  `yaml:"offset,omitempty"`
	Least  *float64 `yaml:"least,omitempty"`
	Most   *float64 `yaml:"most,omitempty"`
}

// mechanismWobble is package signal's Wobble as a profile writes it.
type mechanismWobble struct {
	Amplitude float64 `yaml:"amplitude"`
	Hz        float64 `yaml:"hz"`
	Seed      uint64  `yaml:"seed,omitempty"`
}

// mechanismLag is package signal's Lag as a profile writes it.
type mechanismLag struct {
	Of     string  `yaml:"of"`
	TauS   float64 `yaml:"tau-s"`
	StartS float64 `yaml:"start-s,omitempty"`
	StepS  float64 `yaml:"step-s,omitempty"`
}

// mechanismGauge is the part of a joint only a gauge's joint has:
// the signal or the attitude it follows, by name, and what its kind
// needs. A turn and a slide need a signal and a scale. A roll needs
// a signal and a step, and may give a place and a count of faces.
//
// A flap needs a signal and a count of faces, and may give how many
// seconds it takes to fall. A ball needs an attitude, and may give a
// pitch gain.
type mechanismGauge struct {
	Signal    string       `yaml:"signal,omitempty"`
	Attitude  string       `yaml:"attitude,omitempty"`
	Scale     *scale.Scale `yaml:"scale,omitempty"`
	Step      float64      `yaml:"step,omitempty"`
	Place     int          `yaml:"place,omitempty"`
	Faces     int          `yaml:"faces,omitempty"`
	SnapS     float64      `yaml:"snap-s,omitempty"`
	PitchGain float64      `yaml:"pitch-gain,omitempty"`
}

// The kinds of joint that follow a signal and not a drive.
const (
	jointTurn  = "turn"
	jointSlide = "slide"
	jointRoll  = "roll"
	jointFlap  = "flap"
	jointBall  = "ball"
)

// followsSignal is whether a kind of joint follows a signal or an attitude
// and not a drive: a turn, a slide, a roll, a flap or a ball.
func followsSignal(kind string) bool {
	return slices.Contains([]string{jointTurn, jointSlide, jointRoll,
		jointFlap, jointBall}, kind)
}

// givesGauge is whether a joint gives any field only a gauge's joint
// has.
func (joint mechanismJoint) givesGauge() bool {
	return joint.Gauge != mechanismGauge{}
}

// refuseGauge is an error when a joint that follows a drive gives a
// field only a joint that follows a signal has, so that such a field is
// never ignored. A node with no joint, and a joint that gives none, are
// not at fault.
func (joint *mechanismJoint) refuseGauge() error {
	if joint == nil || !joint.givesGauge() {
		return nil
	}
	return fmt.Errorf("a %q joint follows a drive, and takes no signal, "+
		"attitude, scale, step, place, faces, snap or pitch gain",
		joint.Kind)
}

// givesDrive is whether a joint gives any field only a joint that
// follows a drive takes.
func (joint mechanismJoint) givesDrive() bool {
	return joint.Drive != "" || joint.Ratio != nil || joint.PhaseDeg != 0 ||
		joint.BoreDeg != 0 || joint.ThrowM != 0 || joint.RodM != 0 ||
		joint.MasterM != 0 || joint.MasterDeg != 0 ||
		joint.ArticulateM != 0 || joint.TravelM != 0 ||
		joint.WidthDeg != 0 || joint.SunTeeth != 0 ||
		joint.PlanetTeeth != 0 || joint.RingTeeth != 0
}

// gaugeClock turns seconds a profile writes into durations, keeping the
// first time that is not one it can read.
type gaugeClock struct {
	err error
}

// seconds is a time a profile writes, in seconds, as a duration. A time
// that is not a number, or is further from nought than gaugeMostSeconds,
// is kept as the clock's fault, naming the field, and every time after
// it is nought.
func (clock *gaugeClock) seconds(field string, seconds float64) time.Duration {
	if clock.err != nil {
		return 0
	}
	if math.IsNaN(seconds) || math.Abs(seconds) > gaugeMostSeconds {
		clock.err = fmt.Errorf("%s is %v seconds, which is not a "+
			"number of at most %v either way", field, seconds,
			gaugeMostSeconds)
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

// gaugeJoint is a joint of package joint, as a gauge's frame carries
// it: a motion that can say whether it validates.
type gaugeJoint interface {
	thing.Motion
	Validate() error
}

// ReadGadgetAssemblyWithSignals is ReadGadgetAssemblyWithLibraries
// with signals and attitudes given from outside, as a set file, a
// cue sheet or a recorded run gives them. A signal bound here stands
// in for one of the same name the profile writes, and a name a joint
// or an instrument reads that is neither written nor bound is an
// error saying which.
func ReadGadgetAssemblyWithSignals(file string, raw []byte,
	component string, load func(string) ([]byte, error),
	bound cluster.Bound) (Kind, error) {
	spec, err := readMechanism(raw)
	if err == nil {
		spec.bound = bound
		err = spec.loadLibraries(load)
	}
	if err == nil {
		var view mechanismView
		view, err = mechanismSelection(spec, component)
		if err == nil {
			return kind{name: view.name, how: view}, nil
		}
	}
	return Kind{}, fmt.Errorf("%s: gadget assembly: %w", file, err)
}

// signalBuilder is the signals of a profile under way: those written,
// those made so far, which start as the ones bound from outside, and
// those being made now, which is how a signal that names itself is
// found.
type signalBuilder struct {
	written map[string]mechanismSignal
	made    map[string]reading.Signal
	making  map[string]bool
}

// resolve is the signal of a name, made if it has not been. A name that
// is bound or made is the signal it was. A name that is neither written
// nor bound, or that is being made already, is an error.
func (build signalBuilder) resolve(name string) (reading.Signal, error) {
	if made, ok := build.made[name]; ok {
		return made, nil
	}
	spec, ok := build.written[name]
	if !ok {
		return nil, fmt.Errorf("signal %q is neither written nor bound",
			name)
	}
	if build.making[name] {
		return nil, fmt.Errorf("signal %q names itself, straight or "+
			"through others", name)
	}
	build.making[name] = true
	made, err := build.form(spec)
	delete(build.making, name)
	if err != nil {
		return nil, fmt.Errorf("signal %q: %w", name, err)
	}
	build.made[name] = made
	return made, nil
}

// count is how many forms a written signal gives.
func (spec mechanismSignal) count() int {
	count := 0
	for _, given := range []bool{spec.Const != nil, spec.Ramp != nil,
		spec.Table != nil, spec.Map != nil, len(spec.Sum) > 0,
		spec.Wobble != nil, spec.Lag != nil} {
		if given {
			count++
		}
	}
	return count
}

// form is the signal one written signal gives, made and validated. It
// is an error when the signal gives no form or more than one.
func (build signalBuilder) form(spec mechanismSignal) (reading.Signal,
	error) {
	if count := spec.count(); count != 1 {
		return nil, fmt.Errorf("a signal gives exactly one form, "+
			"and this gives %d", count)
	}
	var made reading.Signal
	var err error
	switch {
	case spec.Const != nil:
		made, err = constSignal(*spec.Const)
	case spec.Ramp != nil:
		made, err = spec.Ramp.signal()
	case spec.Table != nil:
		made, err = spec.Table.signal()
	case spec.Map != nil:
		made, err = build.mapped(*spec.Map)
	case len(spec.Sum) > 0:
		made, err = build.summed(spec.Sum)
	case spec.Wobble != nil:
		made = reading.Wobble{Amplitude: spec.Wobble.Amplitude,
			Hz: spec.Wobble.Hz, Seed: spec.Wobble.Seed}
	default:
		made, err = build.lagged(*spec.Lag)
	}
	if err != nil {
		return nil, err
	}
	if checked, ok := made.(interface{ Validate() error }); ok {
		if err := checked.Validate(); err != nil {
			return nil, err
		}
	}
	return made, nil
}

// constSignal is a constant signal, when the number is one.
func constSignal(number float64) (reading.Signal, error) {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return nil, fmt.Errorf("const %v is not a finite number",
			number)
	}
	return reading.Const(number), nil
}

// signal is a ramp as a package signal's Ramp.
func (ramp mechanismRamp) signal() (reading.Signal, error) {
	var clock gaugeClock
	made := reading.Ramp{From: ramp.From, To: ramp.To,
		Start: clock.seconds("ramp start-s", ramp.StartS),
		Over:  clock.seconds("ramp over-s", ramp.OverS)}
	return made, clock.err
}

// signal is a table as a package signal's Table.
func (table mechanismTable) signal() (reading.Signal, error) {
	var clock gaugeClock
	times := make([]time.Duration, len(table.TimesS))
	for place, seconds := range table.TimesS {
		times[place] = clock.seconds(
			fmt.Sprintf("table times-s[%d]", place), seconds)
	}
	return reading.Table{Times: times,
		Values: slices.Clone(table.Values)}, clock.err
}

// mapped is a map as a package signal's Map of the signal it names.
// It clamps when it gives a least or a most, and must then give both.
func (build signalBuilder) mapped(spec mechanismMap) (reading.Signal, error) {
	of, err := build.resolve(spec.Of)
	if err != nil {
		return nil, err
	}
	if (spec.Least == nil) != (spec.Most == nil) {
		return nil, fmt.Errorf("map gives a least or a most and not " +
			"both, and a map that clamps gives both")
	}
	made := reading.Map{Of: of, Scale: spec.Scale, Offset: spec.Offset}
	if spec.Least != nil {
		made.Clamp, made.Least = true, *spec.Least
		made.Most = *spec.Most
	}
	return made, nil
}

// summed is a sum as a package signal's Sum of the signals it names.
func (build signalBuilder) summed(names []string) (reading.Signal, error) {
	members := make(reading.Sum, 0, len(names))
	for _, name := range names {
		of, err := build.resolve(name)
		if err != nil {
			return nil, err
		}
		members = append(members, of)
	}
	return members, nil
}

// lagged is a lag as a package signal's Lag of the signal it names.
func (build signalBuilder) lagged(spec mechanismLag) (reading.Signal, error) {
	of, err := build.resolve(spec.Of)
	if err != nil {
		return nil, err
	}
	var clock gaugeClock
	made := reading.Lag{Of: of,
		Tau:   clock.seconds("lag tau-s", spec.TauS),
		Start: clock.seconds("lag start-s", spec.StartS),
		Step:  clock.seconds("lag step-s", spec.StepS)}
	return made, clock.err
}

// profileSignals is a profile's signals ready to read: each one
// written, made into its type of package signal and validated, and
// each one bound from outside, which wins over a written one of its
// name. A map, a sum or a lag naming a signal that is neither written
// nor bound is an error, and so is one that names itself, straight
// or through others.
//
// A signal's name is a mechanism's name: lower case letters, digits and
// hyphens. A written signal with no field, or with more than one, is an
// error.
func profileSignals(written map[string]mechanismSignal,
	bound map[string]reading.Signal) (map[string]reading.Signal, error) {
	made := make(map[string]reading.Signal, len(written)+len(bound))
	maps.Copy(made, bound)
	build := signalBuilder{written: written, made: made,
		making: map[string]bool{}}
	for _, name := range slices.Sorted(maps.Keys(written)) {
		if !mechanismName.MatchString(name) {
			return nil, fmt.Errorf("invalid signal name %q", name)
		}
		if _, err := build.resolve(name); err != nil {
			return nil, err
		}
	}
	return made, nil
}

// valueFrame is the frame a gauge's joint gives a node: the joint of
// package joint its kind names, following the signal or the attitude
// it names, validated. The joint must give what its kind needs and
// nothing a drive's joint takes: no drive, ratio, phase, throw, rod,
// bore, travel, width or teeth. An unknown name, a missing scale or
// a joint that does not validate is an error.
func (node mechanismNode) valueFrame(signals map[string]reading.Signal,
	attitudes map[string]reading.AttitudeSignal) (mechanismFrame, error) {
	joint := node.Joint
	if joint.givesDrive() {
		return mechanismFrame{}, fmt.Errorf("a %q joint follows a "+
			"signal, and takes no drive, ratio, phase, throw, "+
			"rod, bore, travel, width, teeth or linkage",
			joint.Kind)
	}
	made, err := joint.Gauge.motion(joint.Kind, signals, attitudes)
	if err != nil {
		return mechanismFrame{}, fmt.Errorf("%s joint: %w",
			joint.Kind, err)
	}
	return mechanismFrame{joint: made}, nil
}

// motion is the joint of package joint a kind of joint names, following
// the signal or the attitude the gauge names, and validated. A kind that
// follows neither, a scale a turn or a slide needs and is not given, and
// a name nobody gives are errors.
func (gauge mechanismGauge) motion(kind string,
	signals map[string]reading.Signal,
	attitudes map[string]reading.AttitudeSignal) (gaugeJoint, error) {
	if !followsSignal(kind) {
		return nil, fmt.Errorf("%q is not a kind of joint that "+
			"follows a signal", kind)
	}
	if (kind == jointTurn || kind == jointSlide) && gauge.Scale == nil {
		return nil, fmt.Errorf("a %s needs a scale", kind)
	}
	var made gaugeJoint
	var clock gaugeClock
	of := signals[gauge.Signal]
	switch kind {
	case jointTurn:
		made = valued.Turn{Scale: *gauge.Scale, Of: of}
	case jointSlide:
		made = valued.Slide{Scale: *gauge.Scale, Of: of}
	case jointRoll:
		made = valued.Roll{Of: of, Step: gauge.Step, Place: gauge.Place,
			Faces: gauge.Faces}
	case jointFlap:
		made = valued.Flap{Of: of, Faces: gauge.Faces,
			Snap: clock.seconds("snap-s", gauge.SnapS)}
	default:
		made = valued.Ball{Of: attitudes[gauge.Attitude],
			PitchGain: gauge.PitchGain}
	}
	if clock.err != nil {
		return nil, clock.err
	}
	if kind == jointBall && attitudes[gauge.Attitude] == nil {
		return nil, fmt.Errorf("attitude %q is not bound",
			gauge.Attitude)
	}
	if kind != jointBall && of == nil {
		return nil, fmt.Errorf("signal %q is neither written nor bound",
			gauge.Signal)
	}
	return made, made.Validate()
}

// gauge lays an instrument node out into the maker's parts. The
// node's instrument is validated, its joints taken from the maker's
// signals and attitudes, and each solid gaugeLayout gives becomes a
// part under the node's path, a stroke and the solid's own, placed
// by the chain above it and then its own frames, wearing the
// material gaugeWorn gives it.
//
// A part is animated when the chain was or any of its own frames has a
// joint. Each counts toward the limit on solids. Lettering is set by
// package typography.
func (build *mechanismMaker) gauge(made cluster.Instrument, path string,
	chain []mechanismFrame, animated bool) error {
	movers, err := made.Joints(cluster.Bound{Signals: build.signals,
		Attitudes: build.attitudes})
	if err != nil {
		return err
	}
	solids, err := gaugeLayout(made, movers, 0)
	if err != nil {
		return err
	}
	shared := map[string]*thing.Material{}
	for _, solid := range solids {
		build.count++
		if build.count > gaugeMostSolids {
			return fmt.Errorf("assembly exceeds %d solid instances",
				gaugeMostSolids)
		}
		frames := append(slices.Clone(chain), solid.frames...)
		part := mechanismPart{path: path + "/" + solid.path,
			solid: solid.solid, frames: frames,
			motion: mechanismMotion(frames),
			animated: animated ||
				slices.ContainsFunc(solid.frames, gaugeMoves)}
		if solid.print != printGlass {
			part.worn, err = gaugeWorn(made, solid, movers,
				typeOutliner{}, shared)
			if err != nil {
				return fmt.Errorf("%s: %w", solid.path, err)
			}
		}
		build.parts = append(build.parts, part)
	}
	return nil
}

// mechanismAttitude is package signal's Posed as a profile writes it:
// an attitude made of up to five signals, each named. A part with no
// name is nought. The names are of signals the profile writes or that
// are bound from outside.
type mechanismAttitude struct {
	Pitch   string `yaml:"pitch,omitempty"`
	Roll    string `yaml:"roll,omitempty"`
	Heading string `yaml:"heading,omitempty"`
	AoA     string `yaml:"aoa,omitempty"`
	Slip    string `yaml:"slip,omitempty"`
}

// profileAttitudes is the attitudes a profile's joints and instruments
// may follow, by name: each one the profile writes, made as a
// signal.Posed of the signals it names, and each one bound from
// outside, which wins over a written one of its name.
//
// Signals is every signal the profile has, written and bound, as
// profileSignals gives them. An attitude's name is a mechanism's name:
// lower case letters, digits and hyphens.
//
// It is an error, saying which attitude and which part, when a
// written attitude that is not bound over names a signal that is not
// among signals, and when it names no signal at all. A written
// attitude that a bound one stands in for is not looked at.
//
// The spec's attitudes are made with this where its signals are made
// with profileSignals, from the spec's Attitudes and the bound's, so
// a ball joint or a horizon in a profile read with no bound at all
// follows an attitude the profile writes.
func profileAttitudes(written map[string]mechanismAttitude,
	signals map[string]reading.Signal,
	bound map[string]reading.AttitudeSignal,
) (map[string]reading.AttitudeSignal, error) {
	made := make(map[string]reading.AttitudeSignal,
		len(written)+len(bound))
	maps.Copy(made, bound)
	for _, name := range slices.Sorted(maps.Keys(written)) {
		if _, stoodIn := bound[name]; stoodIn {
			continue
		}
		if !mechanismName.MatchString(name) {
			return nil, fmt.Errorf("invalid attitude name %q", name)
		}
		posed, err := written[name].posed(signals)
		if err != nil {
			return nil, fmt.Errorf("attitude %q: %w", name, err)
		}
		made[name] = posed
	}
	return made, nil
}

// posed is the Posed a written attitude gives, each part read from the
// signal it names among signals. A part naming no signal is left nought.
// It is an error when no part names one, and when a part names a signal
// that is not among signals, saying which part.
func (written mechanismAttitude) posed(
	signals map[string]reading.Signal) (reading.Posed, error) {
	var posed reading.Posed
	parts := []struct {
		part   string
		named  string
		reader *reading.Signal
	}{
		{"pitch", written.Pitch, &posed.Pitch},
		{"roll", written.Roll, &posed.Roll},
		{"heading", written.Heading, &posed.Heading},
		{"aoa", written.AoA, &posed.AoA},
		{"slip", written.Slip, &posed.Slip},
	}
	named := 0
	for _, one := range parts {
		if one.named == "" {
			continue
		}
		found, ok := signals[one.named]
		if !ok {
			return posed, fmt.Errorf("%s names signal %q, "+
				"which is neither written nor bound",
				one.part, one.named)
		}
		*one.reader = found
		named++
	}
	if named == 0 {
		return posed, fmt.Errorf("it names no signal, " +
			"and an attitude names at least one")
	}
	return posed, nil
}
