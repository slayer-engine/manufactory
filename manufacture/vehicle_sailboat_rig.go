package manufacture

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/slayer-engine/manufactory/manufacture/machines/vehicles/watercraft/sailing"
	"github.com/slayer-engine/scrith/maths"
)

// A sloop's rig from two numbers, how high and how much sail: the mast where her
// class has it, as much foretriangle as her bow has room for, a boom as long as
// the rest of the sail wants, and every stay made fast to her deck.

// boatRig is a rig as its author writes it: a sort, and any numbers of its own.
type boatRig struct {
	Kind      string   `yaml:"kind,omitempty"`
	Height    *float64 `yaml:"height,omitempty"`
	Area      *float64 `yaml:"area,omitempty"`
	Spinnaker *float64 `yaml:"spinnaker,omitempty"`
	// Sails is cotton, cut in narrow cloths, or moulded, grey and smooth.
	Sails string `yaml:"sails,omitempty"`
	// These are a wing's.
	boatWing `yaml:",inline"`
}

// boatWing is what a boat may say of a wing that is her rig. The words are the
// wing's own.
type boatWing struct {
	Sections []float64   `yaml:"sections,omitempty"`
	Flap     float64     `yaml:"flap,omitempty"`
	Slot     float64     `yaml:"slot,omitempty"`
	Taper    float64     `yaml:"taper,omitempty"`
	Camber   *float64    `yaml:"camber,omitempty"`
	Twist    *float64    `yaml:"twist,omitempty"`
	Skin     string      `yaml:"skin,omitempty"`
	Colour   *[3]float64 `yaml:"colour,omitempty"`
}

// The sorts of rig.
const (
	rigSloop = "sloop"
	rigWing  = "wing"
	rigNone  = "none"
)

// How a sloop's rig is laid out, as shares of the mast's height over the deck
// unless they say otherwise. After the rig of the 1934 Endeavour in the library.
const (
	sloopHoist    = .953 // the mainsail's luff
	sloopFore     = .778 // where the headstay meets the mast
	sloopInner    = .535 // and the forestay
	sloopRunner   = .776 // and the upper runners
	sloopCounts   = .85  // of the foretriangle, by the class's own rule
	sloopRake     = 1.2  // degrees the mast leans aft
	sloopGoose    = 1.30 // metres: the boom over the deck
	sloopSheeted  = 5.5  // degrees the boom is out, close hauled
	sloopEased    = 58   // and off the wind
	sloopBoomPast = 1.2  // metres the boom may reach past her stern
	sloopTall     = 46.9 // the height its spars' sizes were drawn for
	boatBoom      = "boom"
	boatSpinnaker = "spinnaker"
	boatBarePoles = "bare-poles"
)

// sloopPlan is a sloop's rig, worked out.
type sloopPlan struct {
	yard *boatyard
	tall float64    // over the deck
	size float64    // its spars against those they were drawn from
	step [3]float64 // the mast's foot, at the deck
	base float64    // from the mast to the headstay's foot
	boom float64    // the mainsail's foot
	// headstay is its foot on deck, and clews the after corners of the jib and
	// the staysail.
	headstay [3]float64
	clews    [2][3]float64
}

// rigged puts up the rig that was asked for.
func (yard *boatyard) rigged() error {
	asked := boatRig{}
	if yard.asked.Rig != nil {
		asked = *yard.asked.Rig
	}
	if len(asked.Sections) > 0 && asked.Height == nil {
		tall := 0.0
		for _, one := range asked.Sections {
			tall += one
		}
		asked.Height = &tall
	}
	kind, numbers, err := yard.lines.Class().Rigged(asked.Kind,
		map[string]*float64{"height": asked.Height, "area": asked.Area,
			"spinnaker": asked.Spinnaker})
	if err != nil {
		return fmt.Errorf("rig: %w", err)
	}
	if height := numbers["height"]; kind != rigNone && asked.Area == nil {
		// what nobody said is as much as a rig of this height would carry, and
		// less where she has no room for it
		rig := yard.lines.Class().Rigs[kind]
		share := height / rig.Numbers["height"].Usual
		numbers["area"] = min(numbers["area"]*share*share,
			yard.room(kind, height, asked))
	}
	yard.sail = numbers["area"]
	switch kind {
	case rigSloop:
		return yard.sloop(asked, numbers)
	case rigWing:
		return yard.wing(asked, numbers)
	}
	return nil
}

// room is the most area a rig of a height has room for on her, a little less so
// that rounding never puts it over.
func (yard *boatyard) room(kind string, height float64, asked boatRig) float64 {
	const near = .99
	if kind == rigSloop {
		return near * yard.triangle(height).room()
	}
	return near * yard.wingRoom(height, asked)
}

// triangle is what the sails of a sloop of a height may be made of.
func (yard *boatyard) triangle(height float64) sailRoom {
	_, _, _, stern := yard.lines.Ends()
	step := yard.at("mast")[2]
	return sailRoom{fore: sloopCounts * sloopFore * height / 2,
		main: sloopHoist * height / 2, base: step - yard.at("headstay")[2],
		boom: stern + sloopBoomPast - step}
}

// sailRoom is how much sail each metre before and behind the mast is, and the
// most metres there are of each.
type sailRoom struct{ fore, main, base, boom float64 }

// room is all the sail there is room for.
func (has sailRoom) room() float64 {
	return has.fore*has.base + has.main*has.boom
}

// sloop puts up a mast and its sails.
func (yard *boatyard) sloop(asked boatRig, numbers map[string]float64) error {
	if asked.wingly() {
		return fmt.Errorf("rig: sections, flap, slot, taper, camber, twist, skin " +
			"and colour are a wing's: write kind: wing")
	}
	plan := sloopPlan{yard: yard, tall: numbers["height"],
		size: numbers["height"] / sloopTall, step: yard.at("mast")}
	if err := plan.triangles(numbers["area"]); err != nil {
		return err
	}
	cloth, err := sailclothOf(asked.Sails)
	if err != nil {
		return err
	}
	plan.mast()
	plan.standing()
	plan.boomed()
	plan.sails(cloth)
	plan.running()
	plan.kite(numbers["spinnaker"], cloth)
	return nil
}

// wingly is whether any of a wing's own words were said.
func (asked boatRig) wingly() bool {
	wing := asked.boatWing
	return len(wing.Sections) > 0 || wing.Flap+wing.Slot+wing.Taper != 0 ||
		wing.Camber != nil || wing.Twist != nil || wing.Skin != "" ||
		wing.Colour != nil
}

// triangles shares her sail between the mainsail and what is before the mast. The
// headstay goes as far forward as her class has it, or less for less sail, and
// the boom takes what is left.
func (plan *sloopPlan) triangles(area float64) error {
	const usual = 1.26 // the boom against the base of the foretriangle
	has := plan.yard.triangle(plan.tall)
	plan.base = min(has.base, area/(has.fore+usual*has.main))
	plan.boom = (area - has.fore*plan.base) / has.main
	if plan.boom > has.boom {
		return fmt.Errorf("rig: area %.0f on a mast %g m high wants a boom of "+
			"%.1f m, and her stern leaves room for %.1f: a height of %.1f would "+
			"do, or an area of %.0f", area, plan.tall, plan.boom, has.boom,
			math.Ceil(plan.tall*area/has.room()*10)/10, math.Floor(has.room()))
	}
	return nil
}

// up is a place on the mast in the boat's own space: out from its middle, up it
// from the deck, and aft of its middle, the mast leaning as it does.
func (plan *sloopPlan) up(out, high, aft float64) [3]float64 {
	sine, cosine := math.Sincos(sloopRake * maths.Degree)
	return [3]float64{neat(out), neat(plan.step[1] + high*cosine - aft*sine),
		neat(plan.step[2] + high*sine + aft*cosine)}
}

// spar is the finish and the colour of her spars.
func (plan *sloopPlan) spar() (string, *[3]float64) {
	if plan.yard.paint.Finish == boatCarbon {
		return boatCarbon, nil
	}
	return "", &[3]float64{.60, .47, .29}
}

// spreaders are how far up the mast each pair is, and how long, as shares of the
// height and of half her beam.
var spreaders = [][2]float64{{.260, .703}, {.495, .525}, {.708, .346}}

// mast is the mast and what is fixed to it.
func (plan *sloopPlan) mast() {
	yard, tall, size := plan.yard, plan.tall, plan.size
	finish, colour := plan.spar()
	at := vehicleSocket{At: plan.step, TurnDeg: [3]float64{sloopRake, 0, 0}}
	row := func(high, half, aft, fore float64) []float64 {
		return []float64{neat(high), neat(half * size), neat(-aft * size),
			neat(fore * size)}
	}
	// its after side is straight, for the track, and it tapers from ahead
	yard.add(vehiclePartSpec{Name: "mast", Shape: "body", Finish: finish,
		Colour: colour, Ends: []string{"flat", "flat"},
		vehicleSocket: vehicleSocket{At: plan.step,
			TurnDeg: [3]float64{sloopRake - 90, 0, 0}},
		Sections: [][]float64{row(-.4, .20, .28, .28),
			row(.30*tall, .20, .28, .28), row(.64*tall, .195, .28, .27),
			row(.81*tall, .165, .28, .17), row(tall, .09, .28, -.06)}})
	yard.add(vehiclePartSpec{Name: "mast/partners", Shape: "turned",
		Finish: yard.style.wood, vehicleSocket: vehicleSocket{At: plan.step},
		Outline: [][2]float64{{.25, -.06}, {.44, -.06}, {.44, .04},
			{.42, .065}, {.25, .065}}})
	// one that is mirrored is put where the mast is, and turned as it is
	for i, one := range spreaders {
		long := one[1] * yard.lines.Of(sailing.Beam) / 2
		high, name := one[0]*tall, sloopNames[i]
		less := size * (1 - .1*float64(i))
		yard.add(vehiclePartSpec{Name: "mast/spreader-" + name, Shape: "foil",
			Finish: finish, Colour: colour, Mirror: true, vehicleSocket: at,
			Sections: [][]float64{
				{.10, neat(high), neat(-.15 * less), neat(.30 * less),
					neat(.085 * less)},
				{neat(long), neat(high + .13), neat(-.07 * less),
					neat(.15 * less), neat(.045 * less)}}})
	}
	yard.add(vehiclePartSpec{Name: "mast/truck", Shape: "turned",
		Finish: yard.style.metal, vehicleSocket: vehicleSocket{
			At: raised(plan.up(0, tall, -.05*size), -.02)},
		Outline: [][2]float64{{0, 0}, {.15, 0}, {.16, .05}, {.10, .11},
			{0, .13}}})
}

// sloopNames are the three pairs of spreaders, foot first.
var sloopNames = []string{"low", "middle", "high"}

// wire is a stay or a sheet through places.
func (yard *boatyard) wire(name string, thick float64, mirror bool,
	points ...[3]float64) {
	yard.add(vehiclePartSpec{Name: name, Shape: "beam", Finish: "metal",
		Radius: thick, Mirror: mirror, Points: points})
}

// foot is a bronze plate on deck that a stay is made fast to.
func (yard *boatyard) foot(name string, at [3]float64, mirror bool) {
	yard.add(vehiclePartSpec{Name: name, Shape: "turned",
		Finish: yard.style.metal, Mirror: mirror,
		vehicleSocket: vehicleSocket{At: raised(at, -.02)},
		Outline: [][2]float64{{0, 0}, {.12, 0}, {.12, .055}, {.055, .08},
			{.045, .15}, {0, .16}}})
}

// standing is the rigging that stays where it is.
func (plan *sloopPlan) standing() {
	yard, tall, size := plan.yard, plan.tall, plan.size
	half := yard.lines.Of(sailing.Beam) / 2
	tip := func(i int) [3]float64 {
		return plan.up(spreaders[i][1]*half-.01, spreaders[i][0]*tall+.13, 0)
	}
	mast := func(high float64) [3]float64 {
		return plan.up(.17*size, high*tall, 0)
	}
	side, fore := yard.at("shroud"), yard.at("shroud-fore")
	aft := yard.at("shroud-aft")
	yard.wire("rig/cap-shroud", .013, true, side, tip(0), tip(1), tip(2),
		plan.up(.09*size, .976*tall, 0))
	yard.wire("rig/shroud-middle", .011, true, tip(0), mast(.492))
	yard.wire("rig/shroud-high", .011, true, tip(1), mast(.705))
	yard.wire("rig/shroud-low-fore", .012, true, fore, mast(.256))
	yard.wire("rig/shroud-low-aft", .012, true, aft, mast(.256))
	for i, foot := range [][3]float64{side, fore, aft} {
		yard.foot("rig/chainplate-"+[]string{"side", "fore", "aft"}[i],
			foot, true)
	}
	back := yard.at("backstay")
	yard.wire("rig/backstay", .012, false, raised(back, .05),
		plan.up(0, .997*tall, 0))
	yard.foot("rig/backstay-plate", back, false)
	// the weather runners are set up, and the lee ones let go forward
	runner := yard.at("runner")
	yard.wire("rig/runner-high", .011, false, runner,
		plan.up(.12, sloopRunner*tall, .1*size))
	low := yard.on(runner[0]+.1, runner[2]-1.8)
	yard.wire("rig/runner-low", .010, false, low,
		plan.up(.17, spreaders[1][0]*tall, .1*size))
	yard.foot("rig/runner-plate-aft", runner, true)
	yard.foot("rig/runner-plate-fore", low, true)
	var slack [][3]float64
	for _, one := range [][2]float64{{0, 1}, {.22, .8}, {.45, .62}, {.68, .40},
		{.88, .16}, {1, 0}} {
		// it hangs out to leeward as it comes down, outside the shrouds
		out := -mixedShare(.12, aft[0], one[0]) - .5*one[0]*(1-one[0])
		place := plan.up(out, sloopRunner*tall*one[1], .1*size+one[0]*.9)
		slack = append(slack, place)
	}
	last := yard.on(-aft[0], aft[2]+.6)
	slack[len(slack)-1] = last
	yard.wire("rig/runner-slack", .010, false, slack...)
}

// boomed is the boom, on a joint at the mast. It is broad and flat on top, so
// that the foot of the sail can take its curve across it.
func (plan *sloopPlan) boomed() {
	yard := plan.yard
	finish, colour := plan.spar()
	goose := plan.up(0, sloopGoose, .34*plan.size)
	yard.mounts[boatBoom] = vehicleMount{vehicleSocket: vehicleSocket{
		At: goose, TurnDeg: [3]float64{-sloopRake, 0, 0}},
		Joint: &vehicleJoint{vehicleReach: vehicleReach{
			Axis: [3]float64{0, 1, 0}, Least: -85, Most: 85,
			Rest: -sloopSheeted}}}
	line := func(name string, edge bool, out, up []float64) vehicleRail {
		rail := vehicleRail{Name: name, Edge: edge}
		for i, share := range []float64{0, .15, .40, .64, .89, 1} {
			along := share * (plan.boom + .35)
			rail.Points = append(rail.Points,
				[3]float64{neat(along), neat(out[i] * plan.size),
					neat(up[i] * plan.size)})
		}
		return rail
	}
	none := make([]float64, 6)
	yard.add(vehiclePartSpec{Name: boatBoom, Shape: "body", Mount: boatBoom,
		Finish: finish, Colour: colour, Rails: []vehicleRail{
			line("middle", false, none, []float64{.010, .022, .030, .028, .018, .010}),
			line("half", false, []float64{.075, .21, .30, .28, .155, .075},
				[]float64{.008, .017, .023, .021, .014, .008}),
			line("rim", true, []float64{.15, .42, .60, .56, .31, .15}, none),
			line("side", false, []float64{.13, .29, .40, .37, .22, .13},
				[]float64{-.17, -.25, -.31, -.29, -.21, -.14}),
			line("keel", false, none,
				[]float64{-.32, -.48, -.60, -.56, -.40, -.27})}})
	yard.add(vehiclePartSpec{Name: "boom/gooseneck", Shape: "beam",
		Finish: yard.style.metal, Radius: .055, Points: [][3]float64{
			raised(plan.up(0, sloopGoose, .20*plan.size), -.10),
			raised(raised(goose, -.10), 0)}})
	yard.parts[len(yard.parts)-1].Points[1][2] += .12
}

// boatCloth is how sails are made and coloured.
type boatCloth struct {
	cut    string
	panel  float64
	yarns  int
	slides float64
	colour [3]float64
	marks  [3]float64
}

// sailclothOf is a sort of sail by its word.
func sailclothOf(word string) (boatCloth, error) {
	switch word {
	case "", "cotton":
		return boatCloth{cut: "cross", panel: .72, slides: .95,
			colour: [3]float64{.80, .755, .65},
			marks:  [3]float64{.012, .015, .030}}, nil
	case "moulded":
		return boatCloth{cut: "moulded", yarns: 28,
			colour: [3]float64{.125, .127, .135},
			marks:  [3]float64{.70, .70, .68}}, nil
	}
	return boatCloth{}, fmt.Errorf("rig: sails %q: cotton or moulded", word)
}

// boomEnd is where the corner of the mainsail is, with the boom so far out.
func (plan *sloopPlan) boomEnd(degrees, over float64) [3]float64 {
	goose := plan.yard.mounts[boatBoom].At
	sine, cosine := math.Sincos(degrees * maths.Degree)
	rise := plan.boom * math.Sin(sloopRake*maths.Degree)
	return [3]float64{neat(goose[0] - plan.boom*sine),
		neat(goose[1] + rise + over), neat(goose[2] + plan.boom*cosine)}
}

// mainsail is the mainsail with the boom so far out.
func (plan *sloopPlan) mainsail(cloth boatCloth, degrees,
	twist float64) vehiclePartSpec {
	size := plan.size
	foot := sloopGoose + .15
	sail := vehicleSail{Tack: plan.up(0, foot, .37*size),
		Clew: plan.boomEnd(degrees, .15),
		Head: plan.up(0, foot+sloopHoist*plan.tall, .36*size), Lee: "port",
		Draft: [3]float64{.020, .095, .065}, TwistDeg: twist, Lit: .10,
		Roach: .45, Cut: cloth.cut, Panel: cloth.panel, Yarns: cloth.yarns,
		Slides: cloth.slides, Rope: .016, Board: .42, Patch: 1.7 * size,
		Cloth: cloth.colour, Marks: []sailMark{{
			Words: strings.ToUpper(plan.yard.asked.Class),
			At:    [2]float64{.40, .66}, High: 1.9 * size, Colour: cloth.marks}}}
	for _, one := range [][2]float64{{.18, 1.9}, {.36, 2.1}, {.54, 2.1},
		{.72, 1.8}, {.88, 1.2}} {
		sail.Battens = append(sail.Battens,
			sailBatten{Up: one[0], Long: neat(one[1] * size)})
	}
	return vehiclePartSpec{Name: "sail/main", Shape: "sail", Seed: 2,
		Sail: &sail}
}

// stayed is a sail on a stay, and the stay, which bows to leeward as the sail
// does. The stay runs from its foot on deck to a place up the mast.
func (plan *sloopPlan) stayed(name, stay string, sail vehicleSail,
	foot, top [3]float64, thick float64, seed uint64) {
	yard := plan.yard
	const from, to = .03, .955 // the sail's corners, as shares of its stay
	way := func(share float64) [3]float64 {
		var at [3]float64
		for axis := range at {
			at[axis] = neat(mixedShare(foot[axis], top[axis], share))
		}
		return at
	}
	sail.Tack, sail.Head = way(from), way(to)
	points := [][3]float64{foot}
	made, err := sail.shape()
	if err != nil {
		yard.trouble = fmt.Errorf("%s: %w", name, err)
		return
	}
	const pieces = 15
	for i := range pieces + 1 {
		p := made.at(0, float64(i)/pieces)
		points = append(points, [3]float64{neat(p.X), neat(p.Y), neat(p.Z)})
	}
	yard.wire(stay, thick, false, append(points, top)...)
	yard.add(vehiclePartSpec{Name: name, Shape: "sail", Seed: seed, Sail: &sail})
}

// sails sets the mainsail and two headsails, with the wind over her starboard
// side.
func (plan *sloopPlan) sails(cloth boatCloth) {
	yard, size, tall := plan.yard, plan.size, plan.tall
	yard.add(plan.mainsail(cloth, sloopSheeted, 8))
	shroud := yard.at("shroud-fore")
	deck := yard.on(0, plan.step[2]-plan.base)
	plan.headstay = deck
	yard.foot("rig/stem-plate", deck, false)
	jib := vehicleSail{Lee: "port", Draft: [3]float64{.07, .12, .08},
		// its after edge comes down just ahead of the shrouds, and outside them
		Clew: [3]float64{neat(-.93 * shroud[0]), neat(shroud[1] + 1.5),
			neat(shroud[2] - .75)},
		DraftAt: .38, TwistDeg: 11, Sag: .0055 * tall, Roach: -.012 * tall,
		Lit: .10, Cut: mitred(cloth.cut), Panel: cloth.panel,
		Yarns: cloth.yarns, Slides: cloth.slides, Rope: .010,
		Patch: 1.4 * size, Cloth: cloth.colour}
	plan.stayed("sail/jib", "rig/headstay", jib, raised(deck, .05),
		plan.up(0, sloopFore*tall, -.28*size), .015, 5)
	inner := yard.on(0, plan.step[2]-.6*plan.base)
	yard.foot("rig/forestay-plate", inner, false)
	lead := yard.at("lead-staysail")
	stay := jib
	stay.Draft, stay.TwistDeg = [3]float64{.06, .11, .08}, 12
	stay.Sag, stay.Roach = .003*tall, -.006*tall
	stay.Clew = [3]float64{neat(-.95 * lead[0]), neat(lead[1] + 1.55),
		neat(lead[2] - 2.0)}
	plan.stayed("sail/staysail", "rig/forestay", stay, raised(inner, .05),
		plan.up(0, sloopInner*tall, -.28*size), .013, 9)
	plan.clews = [2][3]float64{jib.Clew, stay.Clew}
}

// mitred is how a headsail is cut where the mainsail is cut so.
func mitred(cut string) string {
	if cut == "cross" {
		return "mitre"
	}
	return cut
}

// rope is a sheet through places.
func (yard *boatyard) rope(name string, thick float64, points ...[3]float64) {
	yard.add(vehiclePartSpec{Name: name, Shape: "beam", Finish: "rubber",
		Colour: &[3]float64{.52, .42, .27}, Radius: thick, Points: points})
}

// lee is a place on the port side of her, which is the lee as she is made.
func lee(at [3]float64) [3]float64 { return opposite(at) }

// running is the sheets, each from its sail to a block on deck and on to its
// winch, and the winches.
func (plan *sloopPlan) running() {
	yard := plan.yard
	yard.winch("jib", .41)
	yard.winch("second", .36)
	yard.winch("staysail", .33)
	yard.winch("runner", .32)
	jib, stay := yard.at("lead-jib"), yard.at("lead-staysail")
	yard.foot("sheet/lead-jib", jib, true)
	yard.foot("sheet/lead-staysail", stay, true)
	drum := func(name string, high float64) [3]float64 {
		return lee(raised(yard.at("winch-"+name), high))
	}
	yard.rope("sheet/jib", .013, plan.clews[0], lee(raised(jib, .11)),
		drum("jib", .20))
	yard.rope("sheet/staysail", .012, plan.clews[1], lee(raised(stay, .11)),
		drum("staysail", .16))
	horse := yard.at("horse")
	wide := .72 * yard.lines.Deck(horse[2])
	low := raised(yard.on(wide, horse[2]), -.02)
	yard.add(vehiclePartSpec{Name: "sheet/horse", Shape: "beam",
		Finish: yard.style.metal, Radius: .028, Points: [][3]float64{lee(low),
			lee(raised(low, .14)), {0, neat(horse[1] + .12), horse[2]},
			raised(low, .14), low}})
	yard.add(plan.sheet("sheet/main", sloopSheeted))
}

// sheet is the mainsheet, from the boom to the horse and back, twice.
func (plan *sloopPlan) sheet(name string, degrees float64) vehiclePartSpec {
	yard := plan.yard
	horse := yard.at("horse")
	share := min((horse[2]-plan.step[2])/plan.boom, .97)
	goose, end := yard.mounts[boatBoom].At, plan.boomEnd(degrees, -.33*plan.size)
	boom := func(share float64) [3]float64 {
		return [3]float64{neat(mixedShare(goose[0], end[0], share)),
			neat(mixedShare(goose[1]-.45*plan.size, end[1], share)),
			neat(mixedShare(goose[2], end[2], share))}
	}
	out := .5 * yard.lines.Deck(horse[2])
	rail := func(more float64) [3]float64 {
		return [3]float64{neat(-out + more), neat(horse[1] + .16), horse[2]}
	}
	return vehiclePartSpec{Name: name, Shape: "beam", Finish: "rubber",
		Colour: &[3]float64{.52, .42, .27}, Radius: .013,
		Points: [][3]float64{boom(share - .005), rail(0), boom(share + .005),
			rail(.10)}}
}

// kite is the pose off the wind: the spinnaker on its pole, the boom let out, and
// the headsails away.
func (plan *sloopPlan) kite(area float64, cloth boatCloth) {
	yard, size, tall := plan.yard, plan.size, plan.tall
	pole := plan.base
	heel := plan.up(0, .070*tall, -.30*size)
	const out = 20 // degrees that the pole is ahead of square
	sine, cosine := math.Sincos(out * maths.Degree)
	tack := [3]float64{neat(pole * cosine), neat(heel[1] + .2),
		neat(heel[2] - pole*sine)}
	clew := [3]float64{neat(-.25 * pole), heel[1], neat(plan.step[2] - .90*pole)}
	head := plan.up(0, (sloopFore-.008)*tall, -.95*size)
	top := plan.up(0, sloopFore*tall, -.05*size)
	// Her cloth is dark enough that what it sends back and what a set lets
	// through it come to under one; lit is for a set that lets none through.
	kite := vehicleSail{Tack: tack, Clew: clew, Head: head, Lee: "ahead",
		Cut: "cross", Panel: .90, Patch: 2.6 * size, Lit: .12,
		Cloth: [3]float64{.64, .60, .54}, Flown: &vehicleFlown{
			Sort: "symmetric", Area: area, Full: .33}}
	finish, colour := plan.spar()
	spar := overlaidBeam("spinnaker/pole", .13*size, heel, tack)
	spar.Finish, spar.Colour = finish, colour
	parts := []vehicleOverlayPart{{vehiclePartSpec: vehiclePartSpec{
		Name: "sail/spinnaker", Shape: "sail", Seed: 3, Sail: &kite}}, spar,
		overlaidBeam("spinnaker/halyard", .009, head, top),
		{vehiclePartSpec: plan.mainsail(cloth, sloopEased, 5)},
		{vehiclePartSpec: plan.sheet("sheet/main", sloopEased)}}
	parts = append(parts, plan.hauled(tack, clew)...)
	const upright = 4 // degrees: off the wind she stands nearly up
	stance := yard.heeled(upright)
	stance.Turns[boatBoom] = -sloopEased
	down := []string{"sail/jib", "sail/staysail", "sheet/jib", "sheet/staysail"}
	stays := plan.straight()
	yard.poses[boatSpinnaker] = vehicleOverlay{vehicleStance: stance,
		Drop:  append(slices.Clone(down), "rig/runner-slack"),
		Parts: append(parts, stays...)}
	yard.poses[boatBarePoles] = vehicleOverlay{
		Drop: append(down, "sail/main"), Parts: stays}
}

// overlaidBeam is a line of a pose, in metal, through places.
func overlaidBeam(name string, thick float64,
	points ...[3]float64) vehicleOverlayPart {
	return vehicleOverlayPart{vehiclePartSpec: vehiclePartSpec{Name: name,
		Shape: "beam", Finish: "metal", Radius: thick, Points: points}}
}

// hauled is the lines that hold the spinnaker's pole and its two lower corners.
// The guy goes aft outside everything, to a winch.
func (plan *sloopPlan) hauled(tack, clew [3]float64) []vehicleOverlayPart {
	yard, second := plan.yard, plan.yard.at("winch-second")
	return []vehicleOverlayPart{
		overlaidBeam("spinnaker/lift", .010, tack,
			plan.up(.16, .5*plan.tall, -.1*plan.size)),
		overlaidBeam("spinnaker/downhaul", .010, tack,
			raised(yard.on(0, plan.step[2]-.8*plan.base), .02)),
		overlaidBeam("spinnaker/guy", .011, tack,
			raised(yard.at("runner"), .10), raised(second, .20)),
		overlaidBeam("spinnaker/sheet", .012, clew,
			lee(raised(yard.at("lead-jib"), .10)), lee(raised(second, .20)))}
}

// straight is the two stays before the mast as they are with no sail on them.
func (plan *sloopPlan) straight() []vehicleOverlayPart {
	inner := plan.yard.on(0, plan.step[2]-.6*plan.base)
	return []vehicleOverlayPart{
		overlaidBeam("rig/headstay", .015, raised(plan.headstay, .05),
			plan.up(0, sloopFore*plan.tall, -.28*plan.size)),
		overlaidBeam("rig/forestay", .013, raised(inner, .05),
			plan.up(0, sloopInner*plan.tall, -.28*plan.size))}
}
