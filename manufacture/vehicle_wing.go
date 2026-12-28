package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
	"github.com/slayer-engine/scrith/maths"
)

// A wing sail is a stiff wing stood on its end. It has two elements, one behind
// the other with a slot between. The first turns on the boat as a mast does; the
// second, the flap, turns on the first, and it is that turn which gives the wing
// its camber. It is built of sections one on another, each with ribs in it.
//
// wings, at the top of a file, is a list of them. Each is made into two mounts
// with joints and two parts, so that one may stand on anything.

// vehicleWing is one wing, in metres and degrees.
type vehicleWing struct {
	// Name begins the names of its mounts and its parts.
	Name string `yaml:"name,omitempty"`
	// At is its foot, on the line it turns about, in the space of On, a mount.
	At      [3]float64 `yaml:"at,omitempty"`
	TurnDeg [3]float64 `yaml:"turn-deg,omitempty"`
	On      string     `yaml:"on,omitempty"`
	// Height and Area fix its chord. Sections, foot first, are how tall each
	// piece of it is, and give the height in its place.
	Height   float64   `yaml:"height,omitempty"`
	Sections []float64 `yaml:"sections,omitempty"`
	Area     float64   `yaml:"area,omitempty"`
	// Taper is the chord at its head as a share of that at its foot.
	Taper float64 `yaml:"taper,omitempty"`
	// Flap is the flap's share of the chord, and Slot the gap before it.
	Flap float64 `yaml:"flap,omitempty"`
	Slot float64 `yaml:"slot,omitempty"`
	// Thick is how thick the first element is, of its own chord.
	Thick float64 `yaml:"thick,omitempty"`
	// Camber is how far the wing curves, in hundredths of its chord, and Lee
	// the side it lifts toward, port or starboard.
	Camber *float64 `yaml:"camber,omitempty"`
	Lee    string   `yaml:"lee,omitempty"`
	// Twist is how many degrees of the flap's turn are gone at the head.
	Twist *float64 `yaml:"twist,omitempty"`
	// Trim is how far the whole of it is let out to the lee side.
	Trim *float64 `yaml:"trim,omitempty"`
	// Skin is clear, cloth or carbon, and Colour is the cloth's.
	Skin   string      `yaml:"skin,omitempty"`
	Colour *[3]float64 `yaml:"colour,omitempty"`
	// Element says which of the two a part is: main or flap.
	Element string `yaml:"element,omitempty"`
}

// How a wing is made up when it is not said. Its numbers, their ranges and what
// each is when it is left out are in sailing's wings.yaml.
const (
	wingAxis     = .30  // where it turns, of the first element's foot chord
	wingLean     = .30  // the share of the taper that is taken off ahead
	wingPivot    = .05  // how far inside the first element the flap turns, of it
	wingFlapFat  = .125 // the flap's thickness, of its own chord
	wingTail     = .006 // metres: half the thickness of an after edge
	wingTall     = 8.   // metres: a section when they are not said
	wingTurnMost = 180
	wingFlapMost = 60
	wingMost     = 24 // sections
	wingMain     = "main"
	wingFlapWord = "flap"
	wingWhole    = 100 // camber is in hundredths
)

// wingFilled is a wing with every number known.
type wingFilled struct {
	vehicleWing
	camber, twist, trim float64
	hand                float64 // one where it lifts to port
	foot                float64 // the chord at the foot
}

// wingAsk is one number as it was said, and where it goes.
type wingAsk struct {
	name string
	said *float64
	into *float64
}

// answer is the number that was said, or its usual, refused if it is out of
// range.
func (ask wingAsk) answer(number sailing.Number) error {
	*ask.into = number.Usual
	if ask.said == nil {
		return nil
	}
	*ask.into = *ask.said
	return number.Allows(ask.name, *ask.said)
}

// filled gives a wing the numbers that were left out.
func (wing vehicleWing) filled() (*wingFilled, error) {
	made := &wingFilled{vehicleWing: wing}
	if len(wing.Sections) > 0 {
		if wing.Height != 0 {
			return nil, fmt.Errorf("height and sections: the sections add up " +
				"to the height, so say one of them")
		}
		for _, tall := range wing.Sections {
			if !vehicleDims(tall) {
				return nil, fmt.Errorf("a section is so many metres tall")
			}
			made.Height += tall
		}
	}
	plain := func(of float64) *float64 {
		if of == 0 {
			return nil
		}
		return &of
	}
	numbers, err := sailing.Wing()
	if err != nil {
		return nil, err
	}
	for _, ask := range []wingAsk{
		{sailing.WingHeight, plain(made.Height), &made.Height},
		{sailing.WingArea, plain(wing.Area), &made.Area},
		{sailing.WingTaper, plain(wing.Taper), &made.Taper},
		{sailing.WingFlap, plain(wing.Flap), &made.Flap},
		{sailing.WingSlot, plain(wing.Slot), &made.Slot},
		{sailing.WingThick, plain(wing.Thick), &made.Thick},
		{sailing.WingCamber, wing.Camber, &made.camber},
		{sailing.WingTwist, wing.Twist, &made.twist},
		{sailing.WingTrim, wing.Trim, &made.trim}} {
		if err := ask.answer(numbers[ask.name]); err != nil {
			return nil, err
		}
	}
	if wing.Area == 0 {
		// the usual area is that of the usual height: another is as slender
		share := made.Height / numbers[sailing.WingHeight].Usual
		made.Area *= share * share
	}
	return made, made.settle()
}

// settle works out the chord, the sections and the side, and refuses what cannot
// stand together.
func (made *wingFilled) settle() error {
	made.foot = 2 * made.Area / made.Height / (1 + made.Taper)
	if made.Height < made.foot {
		return fmt.Errorf("area %g on a height of %g is a chord of %.1f m at "+
			"the foot, longer than it is high: an area of %.0f or less would do",
			made.Area, made.Height, made.foot,
			made.Height*made.Height*(1+made.Taper)/2)
	}
	if most := made.foot * made.Taper * made.Flap / 2; made.Slot > most {
		return fmt.Errorf("slot %g is wide for a flap %.2f m long at the head: "+
			"%.3f or less would do", made.Slot, 2*most, most)
	}
	if turn := made.turned(); turn > wingFlapMost {
		return fmt.Errorf("camber %g with a flap of %g would turn the flap %.0f "+
			"degrees, and it goes %d: a camber of %.1f would do", made.camber,
			made.Flap, turn, wingFlapMost, made.camber*wingFlapMost/turn)
	}
	if len(made.Sections) == 0 {
		many := max(1, int(math.Round(made.Height/wingTall)))
		for range many {
			made.Sections = append(made.Sections, made.Height/float64(many))
		}
	}
	if len(made.Sections) > wingMost {
		return fmt.Errorf("%d sections, and %d is the most",
			len(made.Sections), wingMost)
	}
	return made.settleLook()
}

// settleLook refuses a side and a skin there is not.
func (made *wingFilled) settleLook() error {
	made.hand = 1
	switch made.Lee {
	case "", "port":
	case "starboard":
		made.hand = -1
	default:
		return fmt.Errorf("lee %q: port or starboard", made.Lee)
	}
	if made.Skin == "" {
		made.Skin = wingCloth
	}
	if made.Skin != wingClear && made.Skin != wingCloth &&
		made.Skin != wingCarbon {
		return fmt.Errorf("skin %q: one of clear, cloth and carbon", made.Skin)
	}
	return nil
}

// turned is how many degrees the flap turns to give the camber. A plate with a
// hinge in it stands off its own chord, there, by the flap's share times the
// rest's share times the angle.
func (made *wingFilled) turned() float64 {
	return made.camber / wingWhole / (made.Flap * (1 - made.Flap)) /
		maths.Degree
}

// chord is how long it is from edge to edge, so far up.
func (made *wingFilled) chord(up float64) float64 {
	return made.foot * (1 - (1-made.Taper)*up)
}

// edges are where the first element and the flap begin and end, so far up, along
// from the line the wing turns on.
func (made *wingFilled) edges(up float64) (nose, tail, flap, end float64) {
	chord := made.chord(up)
	first := chord*(1-made.Flap) - made.Slot
	nose = wingLean*(made.foot-chord) -
		wingAxis*(made.foot*(1-made.Flap)-made.Slot)
	return nose, nose + first, nose + first + made.Slot, nose + chord
}

// hinge is the line the flap turns on, so far up: a little inside the end of the
// first element, so that turning it opens the slot.
func (made *wingFilled) hinge(up float64) float64 {
	nose, tail, _, _ := made.edges(up)
	return tail - wingPivot*(tail-nose)
}

// flapMount is the name of the mount the flap turns on.
func (wing vehicleWing) flapMount() string {
	return wing.Name + "/" + wingFlapWord
}

// stood puts a wing's mounts among a file's, and gives its two parts.
func (wing vehicleWing) stood(mounts map[string]vehicleMount) (
	[]vehiclePartSpec, error) {
	if !vehicleName(wing.Name) || wing.Element != "" {
		return nil, fmt.Errorf("a wing needs a name, as wing, and has no " +
			"element: both of its elements are made")
	}
	made, err := wing.filled()
	if err != nil {
		return nil, fmt.Errorf("wing %q: %w", wing.Name, err)
	}
	for _, name := range []string{wing.Name, wing.flapMount()} {
		if _, taken := mounts[name]; taken {
			return nil, fmt.Errorf("wing %q: there is a mount %q already",
				wing.Name, name)
		}
	}
	turns := func(most, rest float64) *vehicleJoint {
		return &vehicleJoint{vehicleReach: vehicleReach{
			Axis: [3]float64{0, 1, 0}, Least: -most, Most: most,
			Rest: neat(rest)}}
	}
	// the flap turns on its own line, which leans with the taper
	low := made.hinge(0)
	lean := math.Atan2(made.hinge(1)-low, made.Height) / maths.Degree
	mounts[wing.Name] = vehicleMount{On: wing.On,
		vehicleSocket: vehicleSocket{At: wing.At, TurnDeg: wing.TurnDeg},
		Joint:         turns(wingTurnMost, -made.hand*made.trim)}
	mounts[wing.flapMount()] = vehicleMount{On: wing.Name,
		vehicleSocket: vehicleSocket{At: [3]float64{0, 0, neat(low)},
			TurnDeg: [3]float64{neat(lean), 0, 0}},
		Joint: turns(wingFlapMost, made.hand*made.turned())}
	return wing.elements(), nil
}

// elements are its two parts, each on its own mount and each with all of the
// wing's numbers, since either is shaped by both.
func (wing vehicleWing) elements() []vehiclePartSpec {
	parts := make([]vehiclePartSpec, 0, 2)
	for _, pair := range [][2]string{{wingMain, wing.Name},
		{wingFlapWord, wing.flapMount()}} {
		one := wing
		one.Name, one.On, one.Element = "", "", pair[0]
		one.At, one.TurnDeg = [3]float64{}, [3]float64{}
		parts = append(parts, vehiclePartSpec{Shape: "wing", Mount: pair[1],
			Name: wing.Name + "/" + pair[0], Wing: &one})
	}
	return parts
}

// winged is a file with its wings made into parts and mounts, before its own.
func (spec vehicleSpec) winged() (vehicleSpec, error) {
	if len(spec.Wings) == 0 {
		return spec, nil
	}
	mounts := make(map[string]vehicleMount, len(spec.Mounts))
	for name, mount := range spec.Mounts {
		mounts[name] = mount
	}
	var parts []vehiclePartSpec
	for _, wing := range spec.Wings {
		stood, err := wing.stood(mounts)
		if err != nil {
			return spec, err
		}
		parts = append(parts, stood...)
	}
	spec.Mounts, spec.Parts = mounts, append(parts, spec.Parts...)
	return spec, nil
}

// checkWing refuses a part that is no element of a wing, and gives its box.
func (spec vehiclePartSpec) checkWing() (maths.Box, error) {
	if spec.Wing == nil || spec.Mirror ||
		spec.Wing.Element != wingMain && spec.Wing.Element != wingFlapWord {
		return maths.Box{}, fmt.Errorf("a part of shape wing is one element " +
			"of a wing, main or flap: write wings at the top of the file, and " +
			"both are made, with their mounts")
	}
	made, err := spec.Wing.filled()
	if err != nil {
		return maths.Box{}, err
	}
	const steps, margin = 16, .06
	first := made.at(0, 0, 1)
	box := maths.NewBox(first, first)
	for i := range steps + 1 {
		for j := range steps + 1 {
			for _, side := range []float64{1, -1} {
				p := made.at(float64(j)/steps, float64(i)/steps, side)
				box = enclosing(box, maths.NewBox(p, p))
			}
		}
	}
	out := maths.V(margin, margin, margin)
	return maths.NewBox(box.Min.Sub(out), box.Max.Add(out)), nil
}

// foilHalf is half a wing's thickness, a share of the way along it, for one as
// thick as it is long: the four digit sections' own curve, from NACA report 460
// of 1933. Its last number there is .1015, and .1036 closes the tail.
func foilHalf(share float64) float64 {
	return 5 * (.2969*math.Sqrt(share) + share*(-.1260+share*(-.3516+
		share*(.2843-share*.1036))))
}

// at is a place on an element's skin, in its own mount's space: so far up it, so
// far along it from its nose, on one side.
func (made *wingFilled) at(up, along, side float64) maths.Vec {
	nose, tail, flap, end := made.edges(up)
	high := up * made.Height
	if made.Element == wingMain {
		chord := tail - nose
		half := foilHalf(along)*made.Thick*chord + wingTail*along
		return maths.V(side*half, high, nose+along*chord)
	}
	chord := end - flap
	half := foilHalf(along)*wingFlapFat*chord + wingTail*along
	// the joint has all of the turn already: what is gone of it at the head is
	// taken off here, about the same line
	back := flap - made.hinge(up) + along*chord
	sine, cosine := math.Sincos(-made.hand * made.twist * up * maths.Degree)
	return maths.V(side*half*cosine+back*sine, high,
		back*cosine-side*half*sine)
}
