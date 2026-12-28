package manufacture

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/slayer-engine/scrith/maths"
)

// A mount may hang on another, and may be a joint: it turns about an axis,
// or slides along one, or both, between a least and a most. A pose sets
// joints by name, and a clip moves them. What hangs on a joint goes with it.

// portSide comes before the name of a mirrored mount to name its port twin,
// so that a pose, a clip or a part can speak of one side alone.
const portSide = "port/"

// vehicleMount is a named place to hang parts from: where it is on what it
// hangs on, whether it is on both sides, and how it moves.
type vehicleMount struct {
	vehicleSocket `yaml:",inline"`
	// On is the mount this one hangs on. Left out, it is the vehicle.
	On string `yaml:"on,omitempty"`
	// Mirror gives it a port twin, and one to every mount that hangs on it.
	Mirror bool          `yaml:"mirror,omitempty"`
	Joint  *vehicleJoint `yaml:"joint,omitempty"`
}

// vehicleReach is an axis, and how far a joint may go round or along it:
// in degrees round it, in metres along it. Rest is where it is unasked.
type vehicleReach struct {
	Axis  [3]float64 `yaml:"axis"`
	Least float64    `yaml:"least"`
	Most  float64    `yaml:"most"`
	Rest  float64    `yaml:"rest,omitempty"`
}

// vehicleJoint is how a mount moves. Its own axis is what it turns about.
// Where it does both it turns first, and slides along the axis as mounted.
type vehicleJoint struct {
	vehicleReach `yaml:",inline"`
	Slide        *vehicleReach `yaml:"slide,omitempty"`
}

// vehicleStance is where joints are, by name. A name with port/ before it
// is the port twin alone; without, it is both.
type vehicleStance struct {
	Turns  map[string]float64 `yaml:"turns,omitempty"`
	Slides map[string]float64 `yaml:"slides,omitempty"`
}

// jointWay is one of the two ways a joint moves, or the way a reading does.
type jointWay int

// A joint turns, in degrees, or slides, in metres. A reading is no joint, and
// moves by the same keys and beats.
const (
	jointTurns jointWay = iota
	jointSlides
	jointReads
)

// jointWays are a joint's two, to be gone through.
var jointWays = [2]jointWay{jointTurns, jointSlides}

// The limits of a joint.
const (
	jointMostTurn  = 360   // degrees, either way
	jointMostSlide = 10000 // m, as far as any part may be placed
	jointShortest  = 1e-9  // an axis under this points nowhere
)

// does is the word for what a joint does.
func (way jointWay) does() string {
	if way == jointSlides {
		return "slide"
	}
	return "turn"
}

// unit is what a joint's value is in.
func (way jointWay) unit() string {
	if way == jointSlides {
		return "m"
	}
	return "degrees"
}

// of are the stance's values for one way of moving.
func (stance vehicleStance) of(way jointWay) map[string]float64 {
	if way == jointSlides {
		return stance.Slides
	}
	return stance.Turns
}

// over is a stance with another laid over it, joint by joint.
func (stance vehicleStance) over(more vehicleStance) vehicleStance {
	laid := func(under, on map[string]float64) map[string]float64 {
		if len(on) == 0 {
			return under
		}
		made := make(map[string]float64, len(under)+len(on))
		maps.Copy(made, under)
		maps.Copy(made, on)
		return made
	}
	return vehicleStance{Turns: laid(stance.Turns, more.Turns),
		Slides: laid(stance.Slides, more.Slides)}
}

// sided is what is said of a name on one side: of the port twin by its own
// name if there is anything, and otherwise of both.
func sided[Value any](said map[string]Value, name string, port bool) (
	Value, bool) {
	if port {
		if value, found := said[portSide+name]; found {
			return value, true
		}
	}
	value, found := said[name]
	return value, found
}

// reach is a joint's axis and range for one way of moving, or nil if it
// does not move that way.
func (joint *vehicleJoint) reach(way jointWay) *vehicleReach {
	switch {
	case joint == nil:
		return nil
	case way == jointSlides:
		return joint.Slide
	case joint.Axis == [3]float64{}:
		return nil
	}
	return &joint.vehicleReach
}

// check refuses a reach that is no range, or that does not rest in itself.
func (reach *vehicleReach) check(limit float64) error {
	values := []float64{reach.Least, reach.Most, reach.Rest}
	switch {
	case !vehicleValues(reach.Axis[:], jointMostSlide) ||
		vehicleVec(reach.Axis).Len() < jointShortest:
		return errors.New("needs an axis, as [0, 0, 1]")
	case !vehicleValues(values, limit) || reach.Least >= reach.Most:
		return fmt.Errorf("least is under most, and both within %g", limit)
	case !reach.holds(reach.Rest):
		return fmt.Errorf("its rest, %g, is outside its range, %g to %g: "+
			"give it a rest inside", reach.Rest, reach.Least, reach.Most)
	}
	return nil
}

// holds is whether a value is in the range.
func (reach *vehicleReach) holds(value float64) bool {
	return value >= reach.Least && value <= reach.Most
}

// check refuses a joint that moves no way, or whose range is none.
func (joint *vehicleJoint) check() error {
	turn, slide := joint.reach(jointTurns), joint.reach(jointSlides)
	switch {
	case turn == nil && joint.vehicleReach != vehicleReach{}:
		return errors.New("least, most and rest need the axis it turns about")
	case turn == nil && slide == nil:
		return errors.New("a joint needs an axis to turn about, or a slide")
	case turn != nil:
		if err := turn.check(jointMostTurn); err != nil {
			return err
		}
	}
	if slide != nil {
		if err := slide.check(jointMostSlide); err != nil {
			return fmt.Errorf("slide: %w", err)
		}
	}
	return nil
}

// vehicleRig is a file's mounts with where its pose puts them, and the clip
// that moves them, if there is one.
type vehicleRig struct {
	mounts map[string]vehicleMount
	stance vehicleStance
	clip   *vehicleClip
	root   string // the mount all else hangs on, if one is named
	// readings are the numbers its clip moves beside its joints.
	readings map[string]vehicleReading
}

// check refuses mounts, a stance and clips that cannot be.
func (rig vehicleRig) check(clips map[string]vehicleClip) error {
	for _, name := range slices.Sorted(maps.Keys(rig.mounts)) {
		if err := rig.checkMount(name); err != nil {
			return err
		}
	}
	if err := rig.checkRoot(); err != nil {
		return err
	}
	if err := rig.checkStance(rig.stance); err != nil {
		return err
	}
	if err := rig.checkReadings(); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(clips)) {
		if !vehicleName(name) {
			return fmt.Errorf("invalid clip name %q", name)
		}
		if err := clips[name].check(rig); err != nil {
			return fmt.Errorf("clip %q: %w", name, err)
		}
	}
	return nil
}

// checkMount refuses one mount that has no place, no parent, no range, or
// the name of another's port twin.
func (rig vehicleRig) checkMount(name string) error {
	mount := rig.mounts[name]
	if !vehicleName(name) || !mount.valid() {
		return fmt.Errorf("invalid mount %q", name)
	}
	if _, err := rig.line(name); err != nil {
		return err
	}
	if twin, port := strings.CutPrefix(name, portSide); port &&
		rig.twinned(twin) {
		return fmt.Errorf("mount %q is already the port twin of %q", name,
			twin)
	}
	if mount.Joint != nil {
		if err := mount.Joint.check(); err != nil {
			return fmt.Errorf("joint %q: %w", name, err)
		}
	}
	return nil
}

// line is a mount and all it hangs on, in turn. A ring is refused.
func (rig vehicleRig) line(name string) ([]string, error) {
	line := []string{name}
	for at := rig.mounts[name].On; at != ""; at = rig.mounts[at].On {
		if _, known := rig.mounts[at]; !known {
			return nil, fmt.Errorf("mount %q hangs on %q, which there is not",
				line[len(line)-1], at)
		}
		if first := slices.Index(line, at); first >= 0 {
			return nil, fmt.Errorf("mounts hang on one another in a ring: %s",
				strings.Join(append(line[first:], at), " on "))
		}
		line = append(line, at)
	}
	return line, nil
}

// twinned is whether a mount has a port twin: it, or one it hangs on, is
// mirrored.
func (rig vehicleRig) twinned(name string) bool {
	line, err := rig.line(name)
	return err == nil && rig.mirrors(line)
}

// mirrors is whether any mount of a line is mirrored.
func (rig vehicleRig) mirrors(line []string) bool {
	return slices.ContainsFunc(line, func(name string) bool {
		return rig.mounts[name].Mirror
	})
}

// joint is the joint of a name, which may be a port twin's.
func (rig vehicleRig) joint(name string) *vehicleJoint {
	if twin, port := strings.CutPrefix(name, portSide); port &&
		rig.twinned(twin) {
		name = twin
	}
	return rig.mounts[name].Joint
}

// joints are the names of the mounts that move, for a refusal.
func (rig vehicleRig) joints() string {
	var names []string
	for _, name := range slices.Sorted(maps.Keys(rig.mounts)) {
		if rig.mounts[name].Joint != nil {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return "no mount has a joint"
	}
	return "the joints are " + strings.Join(names, ", ")
}

// within refuses a value for a joint there is not, for one that does not
// move that way, and one outside its range.
func (rig vehicleRig) within(name string, way jointWay, value float64) error {
	joint := rig.joint(name)
	if joint == nil {
		return fmt.Errorf("there is no joint %q: %s", name, rig.joints())
	}
	reach := joint.reach(way)
	if reach == nil {
		return fmt.Errorf("joint %q does not %s", name, way.does())
	}
	if !reach.holds(value) {
		return fmt.Errorf("joint %q: %g %s is outside its range, %g to %g",
			name, value, way.unit(), reach.Least, reach.Most)
	}
	return nil
}

// checkStance refuses a stance that puts a joint where it cannot go.
func (rig vehicleRig) checkStance(stance vehicleStance) error {
	for _, way := range jointWays {
		values := stance.of(way)
		for _, name := range slices.Sorted(maps.Keys(values)) {
			if err := rig.within(name, way, values[name]); err != nil {
				return err
			}
		}
	}
	return nil
}

// swing is a mount's whole line of frames and joints, from it down to the
// vehicle or its root, which is leant by itself, on one side. The port twin is the starboard one in a mirror from
// the mirrored mount outward: what that hangs on is there only once.
func (rig vehicleRig) swing(name string, port bool) *vehicleSwing {
	line, _ := rig.line(name)
	made := &vehicleSwing{name: name}
	if port {
		made.name = portSide + name
	}
	for i, on := range line {
		if on == rig.root {
			made.links = append(made.links,
				swingLink{name: on, frame: maths.Local()})
			continue
		}
		made.links = append(made.links,
			rig.link(on, port && rig.mirrors(line[i:])))
	}
	made.home = inverseFrame(made.frame(0))
	return made
}

// link is one mount on one side: its frame, its axes, and where its joint is
// through time.
func (rig vehicleRig) link(name string, port bool) swingLink {
	mount := rig.mounts[name]
	link := swingLink{name: name, frame: mount.frame(1)}
	if port {
		link.name, link.frame = portSide+name, mount.frame(-1)
	}
	for _, way := range jointWays {
		if reach := mount.Joint.reach(way); reach != nil {
			link.joined = true
			link.axes[way] = way.axis(vehicleVec(reach.Axis).Unit(), port)
			link.paths[way] = rig.path(name, way, port)
		}
	}
	return link
}

// path is where one joint is through time: where the pose has it, and what
// the clip does to it.
func (rig vehicleRig) path(name string, way jointWay, port bool) jointPath {
	base, posed := sided(rig.stance.of(way), name, port)
	if !posed {
		base = rig.mounts[name].Joint.reach(way).Rest
	}
	path := jointPath{base: base}
	if rig.clip != nil {
		rig.clip.move(&path, name, way, port)
	}
	return path
}

// axis is a joint's axis on one side. Seen in a mirror a slide goes the
// other way across, and a turn the other way about all but that.
func (way jointWay) axis(axis maths.Vec, port bool) maths.Vec {
	switch {
	case !port:
		return axis
	case way == jointSlides:
		return maths.V(-axis.X, axis.Y, axis.Z)
	}
	return maths.V(axis.X, -axis.Y, -axis.Z)
}

// hang puts every mount where the pose has it, its port twin beside it, and
// keeps the motion of each that the clip moves.
func (row *vehicleProfile) hang(spec vehicleSpec) error {
	rig := vehicleRig{mounts: spec.Mounts, stance: spec.vehicleStance,
		root: spec.Root, readings: spec.Readings}
	if err := rig.check(spec.Clips); err != nil {
		return err
	}
	if spec.Clip != "" {
		clip, known := spec.Clips[spec.Clip]
		if !known {
			return fmt.Errorf("there is no clip %q", spec.Clip)
		}
		rig.clip, row.clip = &clip, &clip
	}
	row.readings, row.levels = rig.readings, rig.levels()
	row.root = rig.rootSwing()
	row.moves = make(map[string]*vehicleSwing)
	for name := range spec.Mounts {
		row.hangOne(rig.swing(name, false))
		if rig.twinned(name) {
			row.hangOne(rig.swing(name, true))
		}
	}
	return row.hangLamps()
}

// hangOne keeps where a mount is, and its motion if it has any.
func (row *vehicleProfile) hangOne(swing *vehicleSwing) {
	row.mounts[swing.name] = swing.frame(0)
	if !swing.still() {
		row.moves[swing.name] = swing
	}
}

// hangLamps puts each lamp that hangs on a mount where the pose has it, and
// keeps the motion of the mount if the clip moves it. Each gets the reading
// it follows.
func (row *vehicleProfile) hangLamps() error {
	for i := range row.lamps {
		lamp := &row.lamps[i]
		var err error
		if lamp.level, err = row.followed(lamp.Follows); err != nil {
			return fmt.Errorf("lamp %q: %w", lamp.Name, err)
		}
		if lamp.Mount == "" {
			continue
		}
		frame, found := row.mounts[lamp.Mount]
		if !found {
			return fmt.Errorf("lamp %q: unknown mount %q", lamp.Name, lamp.Mount)
		}
		lamp.moves = row.moves[lamp.Mount]
		at := frame.Out(vehicleVec(lamp.At))
		aim := frame.Orientation.Out(vehicleVec(lamp.Aim))
		lamp.At = [3]float64{at.X, at.Y, at.Z}
		lamp.Aim = [3]float64{aim.X, aim.Y, aim.Z}
	}
	return nil
}
