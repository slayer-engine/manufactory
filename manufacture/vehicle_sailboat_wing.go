package manufacture

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
	"github.com/slayer-engine/scrith/maths"
)

// A sailboat with a wing for a rig: the wing on a ball at the mast's place, held
// up by a stay to the bow and a shroud a side, which end on a strut through it so
// that they clear its skin, and let out and in by a line from its foot.

// How a wing is stood on a boat.
const (
	wingClears = 1.05 // metres from the deck to the wing's foot
	wingHounds = .70  // of its height: where the stays end
	wingRigged = "wing"
)

// wing stands a wing on her deck in place of a mast and sails.
func (yard *boatyard) wing(asked boatRig, numbers map[string]float64) error {
	if asked.Spinnaker != nil || asked.Sails != "" {
		return fmt.Errorf("rig: spinnaker and sails are a sloop's: write kind: " +
			"sloop, or leave them out")
	}
	step := yard.at("mast")
	one := vehicleWing{Name: wingRigged, At: raised(step, wingClears),
		Area: numbers["area"], Taper: asked.Taper, Flap: asked.Flap,
		Slot: asked.Slot, Camber: asked.Camber, Twist: asked.Twist,
		Skin: asked.Skin, Colour: asked.Colour, Sections: asked.Sections}
	if len(one.Sections) == 0 {
		one.Height = numbers["height"]
	}
	parts, err := one.stood(yard.mounts)
	if err != nil {
		return err
	}
	made, err := one.filled()
	if err != nil {
		return err
	}
	if err := yard.clears(made); err != nil {
		return err
	}
	for _, part := range parts {
		yard.add(part)
	}
	yard.stepped(step)
	yard.stays(made)
	yard.trimmed(made)
	return nil
}

// fits is how much longer from nose to tail a wing could be and still be over her
// deck, behind her headstay and ahead of her stern. Under one it does not fit.
func (yard *boatyard) fits(made *wingFilled) float64 {
	_, _, _, stern := yard.lines.Ends()
	step := yard.at("mast")[2]
	nose, _, _, end := made.edges(0)
	return min((stern-step)/end, (step-yard.at("headstay")[2])/-nose)
}

// clears refuses a wing that reaches past her stern or her headstay.
func (yard *boatyard) clears(made *wingFilled) error {
	fits := yard.fits(made)
	if fits >= 1 {
		return nil
	}
	return fmt.Errorf("rig: a wing of area %g on a height of %g is %.1f m from "+
		"nose to tail at its foot, too long for her deck: an area of %.0f would "+
		"do", made.Area, made.Height, made.foot,
		math.Floor(made.Area*fits*.98))
}

// wingRoom is the biggest wing of a height that fits her. One that cannot be
// filled in is refused when it is stood, in words of its own.
func (yard *boatyard) wingRoom(height float64, asked boatRig) float64 {
	const slender = .30 // of the height: the longest foot tried
	trial := vehicleWing{Height: height, Taper: asked.Taper, Flap: asked.Flap,
		Slot: asked.Slot, Area: slender * height * height / 2}
	made, err := trial.filled()
	if err != nil {
		return math.Inf(1)
	}
	return made.Area * yard.fits(made)
}

// stepped is what the wing stands on: a plate, a post and a ball.
func (yard *boatyard) stepped(step [3]float64) {
	const ball = .16
	outline := [][2]float64{{0, -.03}, {.48, -.03}, {.48, .03}, {.30, .06},
		{.17, .14}, {.13, .30}, {.12, wingClears - 2*ball}}
	const round = 9
	for i := range round {
		sine, cosine := math.Sincos(math.Pi * float64(i+1) / round * .92)
		outline = append(outline, [2]float64{neat(ball*sine + .12*(1-sine)),
			neat(wingClears - ball - ball*cosine)})
	}
	outline = append(outline, [2]float64{0, wingClears})
	yard.add(vehiclePartSpec{Name: "wing/step", Shape: "turned",
		Finish: "gunmetal", Outline: outline,
		vehicleSocket: vehicleSocket{At: step}})
}

// stays hold the wing up. They end on a strut that goes through it and turns with
// it, at the trim it is built for.
func (yard *boatyard) stays(made *wingFilled) {
	high := wingHounds * made.Height
	nose, tail, _, _ := made.edges(wingHounds)
	fat := made.Thick * (tail - nose)
	reach := fat/2 + .35
	yard.add(vehiclePartSpec{Name: "wing/strut", Shape: "beam",
		Finish: boatCarbon, Radius: .065, Mount: wingRigged,
		Points: [][3]float64{{neat(-reach), neat(high), 0},
			{neat(reach), neat(high), 0}}})
	yard.add(vehiclePartSpec{Name: "wing/crane", Shape: "beam",
		Finish: boatCarbon, Radius: .055, Mount: wingRigged,
		Points: [][3]float64{{0, neat(high), 0},
			{0, neat(high), neat(nose - .35)}}})
	// where the strut is once the wing is let out to its trim
	foot := made.At
	sine, cosine := math.Sincos(-made.hand * made.trim * maths.Degree)
	place := func(out, aft float64) [3]float64 {
		return [3]float64{neat(foot[0] + out*cosine + aft*sine),
			neat(foot[1] + high), neat(foot[2] + aft*cosine - out*sine)}
	}
	side := yard.at("shroud-aft")
	for _, hand := range []float64{1, -1} {
		// by the wind and not by the side, since they change sides with it
		name := map[float64]string{1: "weather", -1: "lee"}[hand]
		from := side
		from[0] *= hand
		yard.wire("rig/shroud-"+name, .016, false, from,
			place(hand*(reach-.02), 0))
	}
	yard.foot("rig/chainplate", side, true)
	stem := yard.at("headstay")
	yard.wire("rig/headstay", .018, false, raised(stem, .05),
		place(0, nose-.33))
	yard.foot("rig/stem-plate", stem, false)
}

// trimmed is the line that lets the wing out and hauls it in, from the tail of
// its first element to a car on a track across her deck, and a pair of winches.
func (yard *boatyard) trimmed(made *wingFilled) {
	_, tail, _, _ := made.edges(0)
	sine, cosine := math.Sincos(-made.hand * made.trim * maths.Degree)
	back := tail * .93
	end := [3]float64{neat(made.At[0] + back*sine), neat(made.At[1] - .10),
		neat(made.At[2] + back*cosine)}
	yard.add(vehiclePartSpec{Name: "wing/horn", Shape: "beam",
		Finish: boatCarbon, Radius: .035, Mount: wingRigged,
		Points: [][3]float64{{0, .10, neat(back)}, {0, -.10, neat(back)}}})
	along := yard.between(end[2])
	wide := .82 * yard.lines.Deck(along)
	most := yard.lines.Of(sailing.Beam) / 2
	const pieces = 8
	var track [][3]float64
	for i := range pieces + 1 {
		out := wide * (2*float64(i)/pieces - 1)
		track = append(track, raised(yard.on(out, along), .02))
	}
	yard.add(vehiclePartSpec{Name: "sheet/track", Shape: "beam",
		Finish: "gunmetal", Radius: .026, Points: track})
	car := raised(yard.on(max(end[0], -wide), along), .07)
	yard.add(vehiclePartSpec{Name: "sheet/car", Shape: "box",
		Finish: "gunmetal", Size: [3]float64{.26, .09, .13},
		vehicleSocket: vehicleSocket{At: car}})
	yard.rope("sheet/wing", .014, car, end)
	drum := yard.at("winch-second")
	yard.rope("sheet/wing-tail", .013, car,
		raised(yard.on(neat(-.9*most*.7), along+.4), .05),
		lee(raised(drum, .20)))
	yard.winch("jib", .41)
	yard.winch("second", .36)
}
