package manufacture

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
)

// What stands on a sailboat's deck and hangs under her. Where a thing is hangs on
// her hull, by her class's places; how big it is does not, since a hatch is made
// for a person and not for a boat.

// deckStyle is what a deck and the work on it are made of.
type deckStyle struct {
	planked     bool
	finish      string      // of a plain deck and its toe rail
	colour      *[3]float64 // and its colour, where it is not the finish's own
	gloss       *float64    // and how much of a mirror it is, the same
	wood, metal string      // the finishes of hatches and of fittings
}

// deckGrip is how much of a mirror a carbon deck is: little, since it is made
// rough so that a crew may stand on it wet.
var deckGrip = .22

// deckStyles are the decks a sailboat may have, by the word for each.
var deckStyles = map[string]deckStyle{
	"teak": {planked: true, wood: "varnish", metal: "old-brass"},
	"painted": {finish: "body", colour: &[3]float64{.55, .56, .54},
		wood: "varnish", metal: "old-brass"},
	"carbon": {finish: boatCarbon, gloss: &deckGrip, wood: boatCarbon,
		metal: "gunmetal"},
}

// deckUsual is the deck of a boat whose author says nothing of it.
const deckUsual = "teak"

// The deck itself, in metres.
const (
	deckPlank    = .066
	deckSeam     = .0055
	deckCovering = .21
	deckKing     = .24
	deckLift     = .012
	deckCamber   = .032 // how much higher its middle is, of half the beam
	deckToeHigh  = .095
	deckToeWide  = .055
	deckEnds     = .015 // from the hull's own ends
)

// styled settles what her deck is made of.
func (yard *boatyard) styled() error {
	word := yard.asked.Deck
	if word == "" {
		word = deckUsual
	}
	style, known := deckStyles[word]
	if !known {
		return fmt.Errorf("deck %q: one of %v", word,
			slices.Sorted(maps.Keys(deckStyles)))
	}
	yard.style = style
	return nil
}

// at is where a thing stands on her deck, out, up and along.
func (yard *boatyard) at(name string) [3]float64 {
	along, out, err := yard.lines.Place(name)
	if err != nil && yard.trouble == nil {
		yard.trouble = err
	}
	return yard.on(out, along)
}

// on is a place on her deck.
func (yard *boatyard) on(out, along float64) [3]float64 {
	wide, most := yard.lines.Deck(along), yard.lines.Of(sailing.Beam)/2
	crown := deckCamber * most * wide * wide / (most * most)
	up := yard.lines.Sheer(along) + deckLift
	if wide > 0 {
		up += crown * (1 - out*out/(wide*wide))
	}
	return [3]float64{neat(out), neat(up), neat(along)}
}

// raised is a place so far over another.
func raised(at [3]float64, up float64) [3]float64 {
	at[1] = neat(at[1] + up)
	return at
}

// decked lays her deck, open at the cockpit, and cuts the hull under it.
func (yard *boatyard) decked() {
	bow, _, _, stern := yard.lines.Ends()
	// the edges of both holes are inside the coaming, where neither is seen
	well := yard.cockpitWell()
	well = [3]float64{neat(well[0] - coamingThick/2),
		neat(well[1] + coamingThick/2), well[2] + coamingThick/2}
	half := yard.lines.Of(sailing.Beam) / 2
	laid := vehicleLaid{Part: boatSkin, Rail: sailing.RailEdge,
		Ends:   [2]float64{neat(bow + deckEnds), neat(stern - deckEnds)},
		Camber: neat(deckCamber * half), Lift: deckLift,
		Toe:   [2]float64{deckToeHigh, deckToeWide},
		Wells: [][3]float64{well}}
	part := vehiclePartSpec{Name: "hull/deck", Shape: "laid-deck", Seed: 4}
	if yard.style.planked {
		laid.Plank, laid.Seam = deckPlank, deckSeam
		laid.Covering, laid.King = deckCovering, deckKing
		laid.Wood = [3]float64{.60, .425, .25}
		laid.Trim = [3]float64{.20, .075, .030}
	} else {
		laid.Plain = true
		part.Finish, part.Colour = yard.style.finish, yard.style.colour
		part.Gloss = yard.style.gloss
	}
	part.Laid = &laid
	yard.add(part)
	hull := &yard.parts[0]
	hull.Openings = append(hull.Openings, vehicleOpening{
		vehicleView: vehicleView{View: "top", Reach: .4,
			Outline: [][2]float64{{-well[2], well[0]}, {well[2], well[0]},
				{well[2], well[1]}, {-well[2], well[1]}}}, Lip: .05})
}

// The cockpit, in metres.
const (
	cockpitLong = 1.8
	cockpitHalf = .72 // half its width
	cockpitDeep = .40 // from the deck to its sole
	// coamingThick is the board round it.
	coamingThick = .030
)

// cockpitWell is the hole in her deck: from, to, and half its width.
func (yard *boatyard) cockpitWell() [3]float64 {
	from := yard.at("cockpit")[2]
	return [3]float64{from, neat(from + cockpitLong), cockpitHalf}
}

// cockpit fits out the well.
func (yard *boatyard) cockpit() {
	well := yard.cockpitWell()
	middle := neat((well[0] + well[1]) / 2)
	deck := yard.on(0, middle)[1]
	box := func(name, finish string, out, up, along float64,
		size [3]float64, mirror bool) {
		yard.add(vehiclePartSpec{Name: name, Shape: "box", Finish: finish,
			vehicleSocket: vehicleSocket{At: [3]float64{out, neat(up), along}},
			Size:          size, Mirror: mirror})
	}
	sole := "sole"
	if !yard.style.planked {
		sole = yard.style.wood
	}
	const thick, over = coamingThick, .16
	wall := cockpitDeep + over
	box("cockpit/sole", sole, 0, deck-cockpitDeep, middle,
		[3]float64{2*cockpitHalf + .06, thick, cockpitLong + .06}, false)
	box("cockpit/bench", yard.style.wood, cockpitHalf-.16,
		deck-cockpitDeep+.17, middle, [3]float64{.34, .035, 1.78}, true)
	box("cockpit/coaming-side", yard.style.wood, cockpitHalf+thick/2,
		deck+over-wall/2, middle, [3]float64{thick, wall, cockpitLong + .06},
		true)
	for i, name := range []string{"cockpit/coaming-fore",
		"cockpit/coaming-aft"} {
		box(name, yard.style.wood, 0, deck+over-wall/2,
			neat(well[i]+(2*float64(i)-1)*thick/2),
			[3]float64{2*cockpitHalf + 2*thick, wall, thick}, false)
	}
}

// How long her deck houses are, in metres.
const (
	hatchLong     = .94
	lightForeLong = 1.70
	lightAftLong  = 2.10
	companionLong = 1.30
)

// between is the place along her deck nearest to one where a track may cross it
// with no house, hatch or cockpit in the way.
func (yard *boatyard) between(along float64) float64 {
	const room, step, tries = .22, .05, 200
	well := yard.cockpitWell()
	taken := [][2]float64{{well[0], well[1]}}
	for name, long := range map[string]float64{"forehatch": hatchLong,
		"skylight-fore": lightForeLong, "skylight-aft": lightAftLong,
		"companion": companionLong} {
		middle := yard.at(name)[2]
		taken = append(taken, [2]float64{middle - long/2, middle + long/2})
	}
	for i := range tries {
		// a little further each time, first aft and then forward
		off := step * float64((i+1)/2) * float64(1-i%2*2)
		if !slices.ContainsFunc(taken, func(one [2]float64) bool {
			return along-off > one[0]-room && along-off < one[1]+room
		}) {
			return neat(along - off)
		}
	}
	return along
}

// hatches are her low deck houses: a hatch forward, two skylights and the way
// below.
func (yard *boatyard) hatches() {
	wood := yard.style.wood
	block := func(name, finish string, at [3]float64, size [3]float64) {
		// a coaming goes a little into the deck, which is round under it
		yard.add(vehiclePartSpec{Name: name, Shape: "box", Finish: finish,
			vehicleSocket: vehicleSocket{At: raised(at, size[1]/2-.06)},
			Size:          size})
	}
	fore := yard.at("forehatch")
	block("hatch/fore-coaming", wood, fore, [3]float64{.86, .22, .86})
	block("hatch/fore-lid", wood, raised(fore, .205),
		[3]float64{.94, .045, hatchLong})
	yard.skylight("skylight-fore", lightForeLong, 2)
	yard.skylight("skylight-aft", lightAftLong, 3)
	below := yard.at("companion")
	block("companion/coaming", wood, below,
		[3]float64{1.00, .40, companionLong})
	block("companion/slide", wood, raised(below, .385),
		[3]float64{.90, .05, 1.10})
}

// skylight is a low house with a pitched roof of glass, so long and with so many
// panes a side.
func (yard *boatyard) skylight(name string, long float64, panes int) {
	at, wood := yard.at(name), yard.style.wood
	yard.add(vehiclePartSpec{Name: name + "/coaming", Shape: "box",
		Finish: wood, vehicleSocket: vehicleSocket{At: raised(at, .06)},
		Size: [3]float64{.96, .24, long}})
	const pitch, half, over = -17, .25, .24
	yard.add(vehiclePartSpec{Name: name + "/lid", Shape: "box", Finish: wood,
		vehicleSocket: vehicleSocket{TurnDeg: [3]float64{0, 0, pitch},
			At: [3]float64{half, neat(at[1] + over), at[2]}},
		Size: [3]float64{.56, .040, long + .06}, Mirror: true})
	step := (long - .05) / float64(panes)
	first := at[2] - step*float64(panes-1)/2
	yard.add(vehiclePartSpec{Name: name + "/glass", Shape: "box",
		Finish: "window-glass", Mirror: true, Repeat: panes,
		Step: [3]float64{0, 0, neat(step)},
		vehicleSocket: vehicleSocket{TurnDeg: [3]float64{0, 0, pitch},
			At: [3]float64{half + .005, neat(at[1] + over + .006), neat(first)}},
		Size: [3]float64{.40, .040, neat(step - .10)}})
}

// winchLines is a winch's outline: its foot, its waisted drum and its head, for
// one a metre high. Drawn by eye.
var winchLines = [][2]float64{{0, 0}, {.512, 0}, {.512, .12}, {.476, .14},
	{.420, .198}, {.377, .257}, {.344, .315}, {.322, .373}, {.310, .432},
	{.307, .490}, {.310, .548}, {.318, .607}, {.334, .665}, {.358, .723},
	{.390, .782}, {.430, .840}, {.439, .857}, {.4445, .880}, {.4445, .925},
	{.439, .942}, {.427, .956}, {.404, .967}, {.256, .985}, {.154, 1}, {0, 1}}

// winch is a pair of winches of a height, at a place.
func (yard *boatyard) winch(name string, tall float64) {
	outline := make([][2]float64, len(winchLines))
	for i, p := range winchLines {
		outline[i] = [2]float64{neat(p[0] * tall), neat(p[1] * tall)}
	}
	yard.add(vehiclePartSpec{Name: "winch/" + name, Shape: "turned",
		Finish: yard.style.metal, Mirror: true, Outline: outline,
		vehicleSocket: vehicleSocket{At: raised(yard.at("winch-"+name),
			-.005)}})
}

// The helm, in metres aft of the cockpit and over the deck.
const (
	binnacleAft = .60
	helmAft     = 1.25
	helmHigh    = .74
	helmWheel   = .62 // the wheel's rim, from its middle
	helmTurns   = 360 // degrees either way: the most a joint may turn
	rudderTurns = 35
)

// The mounts of what turns to steer her.
const (
	boatRudder = "rudder"
	boatWheel  = "wheel"
)

// helm is the wheel on its post, on a mount it turns on, and the binnacle ahead
// of it.
func (yard *boatyard) helm() {
	after := yard.cockpitWell()[1]
	post := yard.on(0, neat(after+helmAft))
	hub := raised(post, helmHigh)
	yard.mounts[boatWheel] = vehicleMount{vehicleSocket: vehicleSocket{
		At: [3]float64{0, hub[1], neat(hub[2] + .26)}},
		Joint: &vehicleJoint{vehicleReach: vehicleReach{
			Axis: [3]float64{0, 0, 1}, Least: -helmTurns, Most: helmTurns}}}
	yard.add(vehiclePartSpec{Name: "helm/post", Shape: "box",
		Finish: yard.style.wood, Size: [3]float64{.26, .84, .30},
		vehicleSocket: vehicleSocket{At: raised(post, .36)}})
	yard.add(vehiclePartSpec{Name: "helm/hub", Shape: "beam",
		Finish: yard.style.metal, Radius: .055,
		Points: [][3]float64{hub, {0, hub[1], neat(hub[2] + .32)}}})
	const round, many = .026, 12
	outline := make([][2]float64, many)
	for i := range outline {
		sine, cosine := math.Sincos(2 * math.Pi * float64(i) / many)
		outline[i] = [2]float64{neat(helmWheel - round*cosine),
			neat(-round * sine)}
	}
	yard.add(vehiclePartSpec{Name: "helm/rim", Shape: "turned",
		Finish: yard.style.wood, Mount: boatWheel, Outline: outline,
		vehicleSocket: vehicleSocket{TurnDeg: [3]float64{90, 0, 0}}})
	yard.add(vehiclePartSpec{Name: "helm/spoke", Shape: "beam",
		Finish: yard.style.wood, Mount: boatWheel, Radius: .015,
		Points: [][3]float64{{.03, 0, 0}, {helmWheel + .16, 0, 0}},
		Around: &vehicleAround{Count: 8, Axis: "z"}})
	yard.add(vehiclePartSpec{Name: "helm/binnacle", Shape: "turned",
		Finish: yard.style.metal, Outline: binnacleLines,
		vehicleSocket: vehicleSocket{At: raised(
			yard.on(0, neat(after+binnacleAft)), -.01)}})
}

// binnacleLines are a compass on its pillar: a foot, a stem and a round head.
// Drawn by eye.
var binnacleLines = [][2]float64{{0, 0}, {.17, 0}, {.17, .04}, {.137, .0625},
	{.110, .0875}, {.093, .1125}, {.086, .1375}, {.085, .15}, {.085, .55},
	{.0956, .5549}, {.1054, .5693}, {.1135, .5925}, {.1194, .6234},
	{.1222, .6604}, {.1217, .7016}, {.1175, .7450}, {.1095, .7884},
	{.0979, .8296}, {.0829, .8666}, {.0650, .8975}, {.0447, .9207},
	{.0228, .9351}, {0, .94}}

// steering is the rudder, on a mount that turns about the post her keel ends in.
func (yard *boatyard) steering() {
	foot, head, hung := yard.lines.Post()
	if !hung {
		return
	}
	along, up := head[0]-foot[0], head[1]-foot[1]
	long := math.Hypot(along, up)
	yard.mounts[boatRudder] = vehicleMount{vehicleSocket: vehicleSocket{
		At:      [3]float64{0, neat(foot[1]), neat(foot[0])},
		TurnDeg: [3]float64{neat(math.Atan2(along, up) * 180 / math.Pi), 0, 0}},
		Joint: &vehicleJoint{vehicleReach: vehicleReach{
			Axis: [3]float64{0, 1, 0}, Least: -rudderTurns, Most: rudderTurns}}}
	wide, thick := yard.lines.Rudder()
	// the blade begins inside the end of the keel, and goes on up into the
	// hull past the head of the post, where its after edge would meet the hull
	ahead := .55 * thick
	row := func(at, wide, thin float64) []float64 {
		return []float64{neat(at), 0, neat(-ahead), neat(wide + ahead),
			neat(thick * thin)}
	}
	// its foot is cut level with the keel's, so it is a point at the post and
	// has all of its width only so far up
	full := min(wide[0]*along/up, .4*long)
	// in the least glossy finish there is, to go with the paint beside it
	part := vehiclePartSpec{Name: "hull/rudder", Shape: "foil",
		Finish: "rubber", Colour: yard.paint.Bottom, Mount: boatRudder,
		vehicleSocket: vehicleSocket{TurnDeg: [3]float64{0, 0, 90}},
		Sections: [][]float64{row(.02, .04, .70), row(.5*full, .5*wide[0], .75),
			row(full, wide[0], .80), row(.5*long, wide[1], .96),
			row(.9*long, wide[2], 1), row(long+.9*wide[2], wide[2], 1)}}
	yard.add(part)
}

// fitted puts everything on her deck and under her but her rig.
func (yard *boatyard) fitted() {
	yard.decked()
	yard.steering()
	yard.cockpit()
	yard.hatches()
	yard.helm()
	yard.cove()
}

// cove is the gold line cut in just under her rail, running with her sheer. On
// bare carbon there is none.
func (yard *boatyard) cove() {
	if yard.paint.Finish == "carbon" {
		return
	}
	bow, _, _, stern := yard.lines.Ends()
	const points, under = 16, .13
	length := stern - bow
	line := make([][2]float64, points)
	for i := range line {
		along := bow + length*(.047+.923*float64(i)/(points-1))
		line[i] = [2]float64{neat(along), neat(yard.lines.Sheer(along) - under)}
	}
	yard.add(vehiclePartSpec{Name: "hull/cove-line", Shape: "trace",
		Finish: "brass", Colour: &[3]float64{.78, .50, .12}, Mirror: true,
		Trace: &vehicleTrace{Part: boatSkin, vehicleView: vehicleView{
			View: "side", Line: line, Curve: true, Wide: .042, Reach: 5},
			Out: .001, Deep: .006}})
}
