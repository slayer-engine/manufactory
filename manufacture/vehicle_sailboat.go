package manufacture

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
)

// A sailboat may be written by her numbers: a class, and whatever of her own her
// author wants. Everything else follows from those, and is made as ordinary
// parts with names, on ordinary mounts, before the file is read any further. So
// a part of hers may be replaced, dropped or added to by name, as in any file.

// vehicleSailboat is a sailboat by her numbers.
type vehicleSailboat struct {
	sailing.Boat `yaml:",inline"`
	// Hull is what she is made of and painted.
	Hull *yachtPaint `yaml:"hull,omitempty"`
	// Deck is teak, painted or carbon, and Rig what she sails by.
	Deck string   `yaml:"deck,omitempty"`
	Rig  *boatRig `yaml:"rig,omitempty"`
	// Pose is how she is when nobody asks for another.
	Pose string `yaml:"pose,omitempty"`
	// Tack is the side the wind is over: starboard when nobody says.
	Tack string `yaml:"tack,omitempty"`
	// Bare leaves her hull with nothing on it, for looking at her lines.
	Bare bool `yaml:"bare,omitempty"`
}

// yachtPaint is what a hull is finished in, and her colours as linear light.
type yachtPaint struct {
	Finish string      `yaml:"finish,omitempty"`
	Colour *[3]float64 `yaml:"colour,omitempty"`
	// Boot is the stripe round her at the water, and Bottom all under it.
	Boot   *[3]float64 `yaml:"boot,omitempty"`
	Bottom *[3]float64 `yaml:"bottom,omitempty"`
}

// The mounts and the poses a sailboat has, and the first part of her.
const (
	boatRoot     = "ship"
	boatSkin     = "hull"
	boatUpright  = "upright"
	boatSailing  = "sailing"
	boatCarbon   = "carbon"
	boatHeelMost = 60 // degrees either way that her root may lean
	boatLiftMost = 12 // metres that it may rise or sink
)

// boatColours are hers when nobody says, as linear light: white, over a dark
// green stripe and a red bottom, as racing boats of the thirties were painted.
// Picked by eye.
var boatColours = struct{ hull, boot, bottom [3]float64 }{
	hull:   [3]float64{.74, .74, .70},
	boot:   [3]float64{.012, .040, .025},
	bottom: [3]float64{.115, .018, .012},
}

// Under bare carbon the stripe is old gold and the bottom a dark graphite. Picked
// by eye.
var (
	carbonBoot   = [3]float64{.36, .20, .06}
	carbonBottom = [3]float64{.030, .031, .034}
)

// boatyard puts a sailboat together.
type boatyard struct {
	asked  *vehicleSailboat
	lines  *sailing.Hull
	paint  yachtPaint
	parts  []vehiclePartSpec
	mounts map[string]vehicleMount
	poses  map[string]vehicleOverlay
	style  deckStyle
	sail   float64 // what she carries, for her rating
	// trouble is the first thing that could not be placed.
	trouble error
}

// built is the file with its sailboat made into parts, and the file's own parts,
// mounts and poses laid over hers. A file with none is as it was.
func (spec vehicleSpec) built() (vehicleSpec, error) {
	if spec.Sailboat == nil {
		if len(spec.Drop) > 0 {
			return spec, fmt.Errorf("drop, at the top of a file, takes parts " +
				"out of a sailboat: a pose or a variant has its own")
		}
		if err := spec.checkClass(); err != nil {
			return spec, err
		}
		return spec.winged()
	}
	if spec.Class != "" {
		return spec, fmt.Errorf("a sailboat has its class inside it: take " +
			"out the one at the top")
	}
	if spec.Tacks != nil {
		return spec, fmt.Errorf("a sailboat knows what goes across: take " +
			"out tacks, and write tack inside it")
	}
	yard := boatyard{asked: spec.Sailboat, mounts: map[string]vehicleMount{},
		poses: map[string]vehicleOverlay{}}
	if err := yard.build(); err != nil {
		return spec, fmt.Errorf("sailboat: %w", err)
	}
	made, err := yard.under(spec)
	if err != nil {
		return spec, err
	}
	made.said = append(made.said, yard.says())
	return made.winged()
}

// says is what she came to, in one line: the depth that was found for her, what
// she weighs, and what she rates.
func (yard *boatyard) says() string {
	lines := yard.lines
	line := fmt.Sprintf("her hull is %.2f m deep without its keel, which floats "+
		"her %.0f tonnes on a waterline of %.2f m, with %.2f m over the bow",
		lines.Depth, lines.Of(sailing.Displacement),
		lines.Of(sailing.Waterline), lines.Of(sailing.BowOverhang))
	if yard.sail == 0 {
		return line
	}
	return line + fmt.Sprintf("; under %.0f square metres she rates %.1f by "+
		"the Universal Rule, and a J may rate %d", yard.sail,
		lines.Rating(yard.sail), sailing.RatingJ)
}

// checkClass refuses a class of vessel there is not.
func (spec vehicleSpec) checkClass() error {
	if spec.Class == "" {
		return nil
	}
	_, err := sailing.ClassNamed(spec.Class)
	return err
}

// build draws her hull and makes her parts, in the order they hang on each
// other.
func (yard *boatyard) build() error {
	lines, err := sailing.Draw(yard.asked.Boat)
	if err != nil {
		return err
	}
	yard.lines = lines
	yard.mounts[boatRoot] = vehicleMount{Joint: &vehicleJoint{
		vehicleReach: vehicleReach{Axis: [3]float64{0, 0, 1},
			Least: -boatHeelMost, Most: boatHeelMost},
		Slide: &vehicleReach{Axis: [3]float64{0, 1, 0},
			Least: -boatLiftMost, Most: boatLiftMost}}}
	if err := errors.Join(yard.painted(), yard.styled()); err != nil {
		return err
	}
	yard.hull()
	yard.poses[boatUpright] = vehicleOverlay{}
	yard.poses[boatSailing] = vehicleOverlay{
		vehicleStance: yard.heeled(lines.Of(sailing.Heel))}
	if yard.asked.Bare {
		return nil
	}
	yard.fitted()
	yard.steered(lines.Post())
	return errors.Join(yard.rigged(), yard.trouble)
}

// steered puts a little rudder on her as she sails, to hold her off the wind, and
// the wheel over with it.
func (yard *boatyard) steered(_, _ [2]float64, hung bool) {
	const wheel, rudder = 45, -3 // degrees
	turns := yard.poses[boatSailing].Turns
	turns[boatWheel] = wheel
	if hung {
		turns[boatRudder] = rudder
	}
}

// painted settles her colours.
func (yard *boatyard) painted() error {
	yard.paint = yachtPaint{Finish: "lacquer", Colour: &boatColours.hull,
		Boot: &boatColours.boot, Bottom: &boatColours.bottom}
	said := yard.asked.Hull
	if said == nil {
		return nil
	}
	if said.Finish != "" {
		yard.paint.Finish = said.Finish
	}
	if said.Finish == boatCarbon {
		yard.paint.Colour = nil // the cloth's own
		yard.paint.Boot, yard.paint.Bottom = &carbonBoot, &carbonBottom
	}
	for _, one := range [][2]**[3]float64{
		{&yard.paint.Colour, &said.Colour},
		{&yard.paint.Boot, &said.Boot},
		{&yard.paint.Bottom, &said.Bottom}} {
		if *one[1] != nil {
			*one[0] = *one[1]
		}
	}
	if !slices.Contains(boatFinishes, yard.paint.Finish) {
		return fmt.Errorf("hull finish %q: one of %v", yard.paint.Finish,
			boatFinishes)
	}
	return nil
}

// boatFinishes are what a hull may be finished in.
var boatFinishes = []string{"lacquer", "body", boatCarbon}

// heeled is how her root stands when she leans so many degrees to port: turned,
// and lifted to where she floats her own weight.
func (yard *boatyard) heeled(degrees float64) vehicleStance {
	lift := yard.lines.Lift(degrees * math.Pi / 180)
	return vehicleStance{Turns: map[string]float64{boatRoot: degrees},
		Slides: map[string]float64{boatRoot: neat(lift)}}
}

// neat is a length to the tenth of a millimetre.
func neat(length float64) float64 {
	const fine = 1e4
	return math.Round(length*fine) / fine
}

// add puts a part in the yard.
func (yard *boatyard) add(part vehiclePartSpec) {
	yard.parts = append(yard.parts, part)
}

// hull is her skin, painted to her waterline.
func (yard *boatyard) hull() {
	part := vehiclePartSpec{Name: boatSkin, Shape: "body",
		Finish: yard.paint.Finish}
	if yard.paint.Finish == boatCarbon {
		part.Colour = yard.paint.Colour
	}
	for _, rail := range yard.lines.Rails() {
		part.Rails = append(part.Rails, vehicleRail{Name: rail.Name,
			Edge: rail.Edge, Points: rail.Points})
	}
	if lean := yard.lines.Transom(); lean > 0 {
		part.Rake = &vehicleRake{Stern: lean, Over: neat(rakeOver *
			yard.lines.Of(sailing.Length))}
	}
	// bottom paint is matt: with any gloss the hollow beside the keel mirrors
	// the keel, and shows as a dark patch with an edge
	part.Coats = []vehicleCoat{
		{Below: yard.boot(bootHigh), Colour: *yard.paint.Boot, Gloss: .6},
		{Below: yard.boot(bootLow), Colour: *yard.paint.Bottom}}
	yard.add(part)
}

// Her paint at the water, as shares of her freeboard and her length.
const (
	bootHigh  = .125 // the top of the stripe, over the water
	bootLow   = .035 // the foot of it
	bootSweep = .13  // how much further it comes up at her ends
	bootReach = .57  // of her waterline: how far each way the sweep is drawn
	rakeOver  = .055 // how much of her the lean of the transom is spread over
)

// boot is a line of her paint: a little over the water and sweeping up at each
// end, as the eye wants it to.
func (yard *boatyard) boot(share float64) [][2]float64 {
	const points = 9
	_, fore, aft, _ := yard.lines.Ends()
	high := yard.lines.Of(sailing.Freeboard)
	line := make([][2]float64, points)
	for i := range line {
		way := 2*float64(i)/(points-1) - 1 // under nought is forward
		line[i] = [2]float64{neat((fore+aft)/2 + way*(aft-fore)*bootReach),
			neat(high * (share + bootSweep*way*way*way*way))}
	}
	return line
}

// under is a file with her in it, and what the file itself says over her.
func (yard *boatyard) under(spec vehicleSpec) (vehicleSpec, error) {
	made := spec
	made.Class, made.Root = spec.Sailboat.Class, boatRoot
	made.Drop = nil
	if spec.Paint == [3]float64{} && yard.paint.Colour != nil {
		made.Paint = *yard.paint.Colour
	}
	maps.Copy(yard.mounts, spec.Mounts)
	made.Mounts = yard.mounts
	if err := yard.posed(&made, spec); err != nil {
		return spec, err
	}
	made.Tacks = yard.tacks()
	if yard.asked.Tack != "" {
		made.Tack = yard.asked.Tack
	}
	if err := yard.dropped(&made, spec.Drop); err != nil {
		return spec, err
	}
	over := vehicleOverlay{}
	for _, part := range spec.Parts {
		over.Parts = append(over.Parts,
			vehicleOverlayPart{vehiclePartSpec: part})
	}
	return made.overlaid(over)
}

// posed gives the file her poses, and lays the one she is to stand in by itself
// under all the others.
func (yard *boatyard) posed(made *vehicleSpec, spec vehicleSpec) error {
	base := spec.Sailboat.Pose
	if base == "" {
		base = boatUpright
	}
	if first, hers := yard.poses[base]; hers {
		if err := yard.standing(first); err != nil {
			return err
		}
	}
	maps.Copy(yard.poses, spec.Poses)
	first, known := yard.poses[base]
	if !known {
		return fmt.Errorf("sailboat: pose %q: one of %q", base,
			slices.Sorted(maps.Keys(yard.poses)))
	}
	if len(first.Parts)+len(first.Drop) > 0 {
		return fmt.Errorf("sailboat: pose %q changes her parts: write those "+
			"under parts and drop, and let her stand in one of her own", base)
	}
	made.Parts = yard.parts
	made.BasePose = base
	made.vehicleStance = first.vehicleStance.over(spec.vehicleStance)
	delete(yard.poses, base)
	// a pose says where her root is, since the file's own may lean
	for name, pose := range yard.poses {
		level := vehicleStance{Turns: map[string]float64{boatRoot: 0},
			Slides: map[string]float64{boatRoot: 0}}
		pose.vehicleStance = level.over(pose.vehicleStance)
		yard.poses[name] = pose
	}
	made.Poses = yard.poses
	return nil
}

// tacks says she is made with the wind over her starboard side, and what goes
// across when it is over the other: all that she sails by, in any of her poses.
func (yard *boatyard) tacks() *vehicleTacks {
	made := &vehicleTacks{Written: tackStarboard}
	parts := slices.Clone(yard.parts)
	for _, pose := range yard.poses {
		for _, part := range pose.Parts {
			parts = append(parts, part.vehiclePartSpec)
		}
	}
	for _, group := range []string{"rig", "sail", "sheet", "spinnaker",
		wingRigged} {
		if slices.ContainsFunc(parts, func(part vehiclePartSpec) bool {
			return strings.HasPrefix(part.Name, group+"/")
		}) {
			made.Across = append(made.Across, group)
		}
	}
	return made
}

// standing puts what a pose of hers changes into her own parts, and says all of
// her poses again as what each changes from there.
func (yard *boatyard) standing(first vehicleOverlay) error {
	plain := vehicleSpec{Parts: yard.parts}
	whole := func(pose vehicleOverlay) (vehicleSpec, error) {
		return plain.overlaid(vehicleOverlay{Drop: pose.Drop,
			Parts: pose.Parts})
	}
	base, err := whole(first)
	if err != nil {
		return err
	}
	for name, pose := range yard.poses {
		made, err := whole(pose)
		if err != nil {
			return fmt.Errorf("pose %q: %w", name, err)
		}
		pose.Drop, pose.Parts = changed(base.Parts, made.Parts)
		yard.poses[name] = pose
	}
	yard.parts = base.Parts
	return nil
}

// changed is what makes one list of parts into another: the names to drop, and
// the parts that are new or not the same.
func changed(from, to []vehiclePartSpec) ([]string, []vehicleOverlayPart) {
	was, stays := map[string]vehiclePartSpec{}, map[string]bool{}
	for _, part := range from {
		was[part.Name] = part
	}
	var parts []vehicleOverlayPart
	for _, part := range to {
		stays[part.Name] = true
		if old, had := was[part.Name]; !had || !reflect.DeepEqual(old, part) {
			parts = append(parts, vehicleOverlayPart{vehiclePartSpec: part})
		}
	}
	var drop []string
	for _, part := range from {
		if !stays[part.Name] {
			drop = append(drop, part.Name)
		}
	}
	return drop, parts
}

// dropped takes parts out of her by name, wherever they are.
func (yard *boatyard) dropped(made *vehicleSpec, names []string) error {
	for _, name := range names {
		is := func(part vehiclePartSpec) bool { return part.Name == name }
		found := slices.ContainsFunc(made.Parts, is)
		made.Parts = slices.DeleteFunc(slices.Clone(made.Parts), is)
		for pose, over := range made.Poses {
			over.Drop = slices.DeleteFunc(slices.Clone(over.Drop),
				func(one string) bool { return one == name })
			many := len(over.Parts)
			over.Parts = slices.DeleteFunc(slices.Clone(over.Parts),
				func(one vehicleOverlayPart) bool { return one.Name == name })
			found = found || len(over.Parts) < many
			made.Poses[pose] = over
		}
		if !found {
			return fmt.Errorf("drop names %q, and she has no such part; she "+
				"has %s", name, yard.named())
		}
	}
	return nil
}

// named are the names of her parts, for a refusal.
func (yard *boatyard) named() string {
	names := make([]string, len(yard.parts))
	for i, part := range yard.parts {
		names[i] = part.Name
	}
	return fmt.Sprintf("%q", names)
}
