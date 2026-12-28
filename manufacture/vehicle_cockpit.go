package manufacture

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"

	"github.com/slayer-engine/scrith/maths"
)

// vehicleCockpit is the room under a canopy and all that is in it: the skin
// is opened under the glass and a tub let in, with a seat, an instrument
// panel and its hood, side consoles, a stick, a throttle and pedals for each
// of the crew. It is measured from the glass and the body, and everything in
// it hangs from where the pilot's eye is, so that the recipe says only which
// parts they are, and what sort of cockpit it is.
type vehicleCockpit struct {
	// Canopy and Body are the glass and what it stands on, both written
	// above the cockpit.
	Canopy string `yaml:"canopy"`
	Body   string `yaml:"body"`
	// Through are other bodies the room goes through, as a spine.
	Through []string `yaml:"through,omitempty"`
	// Seats are how far along each seat's back is, front to rear. Left
	// out, there is one, under the highest of the glass.
	Seats []float64 `yaml:"seats,omitempty"`
	// Abreast is how many sit side by side in each row: one, or two.
	Abreast int `yaml:"abreast,omitempty"`
	// Seat is ejection, left out, or crew, for one that stays put.
	Seat string `yaml:"seat,omitempty"`
	// Panel is how the instruments are: dials, left out; mixed, for dials
	// round a pair of screens; or screens.
	Panel string `yaml:"panel,omitempty"`
	// Sight is what stands on the hood: head-up, reflector, or none, left
	// out.
	Sight string `yaml:"sight,omitempty"`
	// Stick is centre, left out, side, or yoke.
	Stick string `yaml:"stick,omitempty"`
	// Throttles are how many levers there are: one for each engine.
	Throttles int `yaml:"throttles,omitempty"`
	// Bows are where a frame goes over the glass.
	Bows []float64 `yaml:"bows,omitempty"`
	// Colour is the paint inside: a grey, left out.
	Colour *cockpitColour `yaml:"colour,omitempty"`
}

// The sorts of cockpit there are.
const (
	seatEjection   = "ejection"
	seatCrew       = "crew"
	panelDials     = "dials"
	panelMixed     = "mixed"
	panelScreens   = "screens"
	sightNone      = "none"
	sightHeadUp    = "head-up"
	sightReflector = "reflector"
	stickCentre    = "centre"
	stickSide      = "side"
	stickYoke      = "yoke"
)

// filled is the cockpit with every word left out said, or an error naming
// the word it does not know.
func (says vehicleCockpit) filled() (vehicleCockpit, error) {
	if says.Canopy == "" || says.Body == "" {
		return says, errors.New("a cockpit says which canopy it is under, " +
			"and which body: cockpit: {canopy: NAME, body: NAME}")
	}
	for _, one := range []struct {
		name  string
		value *string
		words []string // the first is what is left out
	}{
		{"seat", &says.Seat, []string{seatEjection, seatCrew}},
		{"panel", &says.Panel, []string{panelDials, panelMixed, panelScreens}},
		{"sight", &says.Sight, []string{sightNone, sightHeadUp, sightReflector}},
		{"stick", &says.Stick, []string{stickCentre, stickSide, stickYoke}},
	} {
		if *one.value == "" {
			*one.value = one.words[0]
		}
		if !slices.Contains(one.words, *one.value) {
			return says, fmt.Errorf("cockpit %s: %q: say one of %v",
				one.name, *one.value, one.words)
		}
	}
	says.Abreast, says.Throttles = max(1, says.Abreast), max(1, says.Throttles)
	if says.Abreast > 2 || says.Throttles > 8 || len(says.Seats) > 4 ||
		!slices.IsSorted(says.Seats) {
		return says, errors.New("a cockpit has one or two abreast, at most " +
			"eight throttles, and at most four seats, front to rear")
	}
	if says.Colour == nil {
		says.Colour = &cockpitGrey
	}
	return says, nil
}

// cockpitView is the canopy and the body as the cockpit measures them.
type cockpitView struct {
	glass, body           skinSheet
	glassFrame, bodyFrame maths.Subspace
	// slices keeps what within has measured, by place along.
	slices map[float64][2][]maths.Vec
}

// Where things are in a cockpit, in metres, from people and from fighters:
// a person is the same size in all of them. Those marked picked are by eye.
const (
	sillSteps     = 96  // places looked at, in a quarter of a ring
	frameStations = 96  // places along the sill
	eyeAhead      = .16 // of the seat's back, to the eye
	eyeUnder      = .19 // from the glass to the eye: a helmet and a hand
	eyeOverSill   = .40 // at most: sill at the shoulder
	eyeDown       = 5.0 // degrees under level that must be clear ahead
	eyeFar        = 4.0 // how far ahead that is asked
	eyeOverPan    = .78 // sitting height to the eye, reclined
	panOverFloor  = .30
	panLeast      = .12 // over the floor, where the body is shallow
	panelAhead    = .66 // of the eye, to the panel's middle
	panelUnder    = .16 // from the eye to the panel's top: fifteen degrees
	panelTall     = .48
	panelHalf     = .41
	panelLean     = 14.0 // degrees
	roomAhead     = .62  // of the panel, the hole in the skin
	roomBehind    = .30  // the last seat's back
	hullWall      = .05  // between the tub and the skin of the belly
	railWide      = .050 // the strip the glass is held by
	railDeep      = .034
)

var (
	// The paints inside, in linear light. Grey is the dark gull grey of a
	// western fighter, picked by eye; a recipe says any other.
	cockpitGrey   = cockpitColour{.10, .11, .12}
	cockpitBlack  = cockpitColour{.012, .012, .014}
	cockpitCloth  = cockpitColour{.075, .082, .045}
	cockpitWeb    = cockpitColour{.20, .19, .15}
	cockpitYellow = cockpitColour{.78, .50, .02}
	cockpitWhite  = cockpitColour{.60, .60, .58}
	cockpitRed    = cockpitColour{.55, .02, .015}
)

// matt is a painted thing that does not shine.
func matt(colour cockpitColour) cockpitMatter {
	return cockpitMatter{finish: "rubber", colour: &colour}
}

// enamel is a thing with the sheen of paint.
func enamel(colour cockpitColour) cockpitMatter {
	return cockpitMatter{finish: "body", colour: &colour}
}

// sill is where the glass leaves the body on the starboard side at a place
// along the vehicle: coming down the glass from its top, the first place
// that is under the skin.
func (view cockpitView) sill(z float64) (maths.Vec, bool) {
	sides := view.sides(z)
	if sides[0] == nil || sides[1] == nil {
		return maths.Vec{}, false
	}
	var above maths.Vec
	clear := 0.0
	for i, p := range sides[0] {
		stands := p.Y - heightAcross(sides[1], p.X)
		if stands <= 0 {
			if i == 0 {
				return maths.Vec{}, false // all under the skin here
			}
			return above.Add(p.Sub(above).Scale(clear / (clear - stands))), true
		}
		above, clear = p, stands
	}
	return maths.Vec{}, false
}

// line is the sill from the nose of the glass to its tail.
func (view cockpitView) line() []maths.Vec {
	rings := view.glass.rings
	first := view.glassFrame.Out(rings[0][0]).Z
	last := view.glassFrame.Out(rings[len(rings)-1][0]).Z
	var line []maths.Vec
	for i := range frameStations + 1 {
		// close together at the ends, where the line comes round
		share := (1 - math.Cos(math.Pi*float64(i)/frameStations)) / 2
		if p, found := view.sill(first + (last-first)*share); found {
			line = append(line, p)
		}
	}
	return line
}

// top is how high the glass is at a place along, over the middle.
func (view cockpitView) top(z float64) float64 {
	station, over := view.glass.station(view.glassFrame.In(maths.V(0, 0, z)).Z)
	if !over {
		return math.Inf(-1)
	}
	p, _ := view.glass.skin(station, float64(view.glass.sides)/4)
	return view.glassFrame.Out(p).Y
}

// within is how far out a thing can go at a place along and a height: to the
// glass over the sill, and to the belly's skin under it.
func (view cockpitView) within(z, up float64) float64 {
	most := 0.0
	for _, side := range view.sides(z) {
		// the first place under the height, coming down from the top
		i := sort.Search(len(side), func(i int) bool { return side[i].Y <= up })
		if i > 0 && i < len(side) {
			a, b := side[i-1], side[i]
			most = max(most, a.X+(b.X-a.X)*(a.Y-up)/(a.Y-b.Y))
		}
	}
	return most
}

// sides are the glass and the body to starboard at a place along, either
// one nil where it does not reach.
func (view cockpitView) sides(z float64) [2][]maths.Vec {
	sides, known := view.slices[z]
	if !known {
		if len(view.glass.rings) > 0 {
			sides[0] = starboard(view.glass, view.glassFrame, z)
		}
		sides[1] = starboard(view.body, view.bodyFrame, z)
		if view.slices != nil {
			view.slices[z] = sides
		}
	}
	return sides
}

// starboard is a skin's side at a place along, from its top to its keel.
func starboard(skin skinSheet, frame maths.Subspace, z float64) []maths.Vec {
	station, along := skin.station(frame.In(maths.V(0, 0, z)).Z)
	if !along {
		return nil
	}
	side := make([]maths.Vec, 2*sillSteps+1)
	for i := range side {
		p, _ := skin.skin(station, float64(skin.sides)/4*
			(1-float64(i)/sillSteps))
		side[i] = frame.Out(p)
	}
	return side
}

// ahead is how high an eye must be at a place to see over the body before
// it, looking down by eyeDown.
func (view cockpitView) ahead(z float64) float64 {
	need := math.Inf(-1)
	for by := .5; by < eyeFar; by += .25 {
		if deck, found := view.deck(z-by, 0); found {
			need = max(need, deck+by*math.Tan(eyeDown*maths.Degree))
		}
	}
	return need
}

// keel is how low the body goes at a place along.
func (view cockpitView) keel(z float64) float64 {
	station, along := view.body.station(view.bodyFrame.In(maths.V(0, 0, z)).Z)
	if !along {
		return math.Inf(1)
	}
	p, _ := view.body.skin(station, -float64(view.body.sides)/4)
	return view.bodyFrame.Out(p).Y
}

// cockpitCrew is one place in a cockpit: where the eye is, and all that is
// measured from it.
type cockpitCrew struct {
	row, abreast int
	back         float64 // the seat's back, along
	eye          maths.Vec
	pan, floor   float64    // heights
	panel        maths.Vec  // the middle of the panel's face
	wide         float64    // half the panel's width
	tall         float64    // the panel's height
	room         [2]float64 // from the middle of the seat to the tub's sides
}

// cockpitRoom is a cockpit as it is laid out, before anything is made.
type cockpitRoom struct {
	view cockpitView
	says vehicleCockpit
	hole cockpitCut
	// line is the whole of the sill, starboard.
	line []maths.Vec
	crew []cockpitCrew
}

// room lays a cockpit out.
func (view cockpitView) room(says vehicleCockpit) (cockpitRoom, error) {
	made := cockpitRoom{view: view, says: says, line: view.line()}
	if len(made.line) < 8 {
		return made, fmt.Errorf("the canopy %q does not stand clear of the "+
			"body %q", says.Canopy, says.Body)
	}
	if len(says.Seats) == 0 {
		best, seat := math.Inf(-1), 0.0
		for _, p := range made.line {
			if over := view.top(p.Z) - p.Y; over > best {
				best, seat = over, p.Z+eyeAhead
			}
		}
		made.says.Seats = []float64{seat}
	}
	whole := cockpitCut{}
	for _, p := range made.line {
		whole.z = append(whole.z, p.Z)
		whole.wide = append(whole.wide, p.X)
		whole.sill = append(whole.sill, p.Y)
	}
	for row, back := range made.says.Seats {
		if err := made.seat(whole, row, back); err != nil {
			return made, err
		}
	}
	// clear of the very nose of the glass, where the sill comes round
	from := max(made.crew[0].panel.Z-roomAhead, whole.z[0]+.10)
	to := made.crew[len(made.crew)-1].back + roomBehind
	made.hole = whole.between(from, to)
	return made, nil
}

// between is the part of a line from one place to another, with a point at
// each end of it.
func (hole cockpitCut) between(from, to float64) cockpitCut {
	from, to = max(from, hole.z[0]), min(to, hole.z[len(hole.z)-1])
	var part cockpitCut
	add := func(z float64) {
		wide, sill := hole.at(z)
		part.z = append(part.z, z)
		part.wide = append(part.wide, wide)
		part.sill = append(part.sill, sill)
	}
	add(from)
	for _, z := range hole.z {
		if z > from+1e-6 && z < to-1e-6 {
			add(z)
		}
	}
	add(to)
	return part
}

// seat lays out one row of the crew from where its seats' backs are.
func (made *cockpitRoom) seat(whole cockpitCut, row int, back float64) error {
	view := made.view
	z := back - eyeAhead
	wide, sill := whole.at(z)
	top := view.top(z)
	if z < whole.z[0] || back > whole.z[len(whole.z)-1] || top-sill < .05 {
		return fmt.Errorf("a seat at z %g is not under the canopy, which "+
			"stands clear of the body from z %.2f to %.2f", back,
			whole.z[0], whole.z[len(whole.z)-1])
	}
	for n := range made.says.Abreast {
		one := cockpitCrew{row: row, abreast: n, back: back}
		half := wide - .02
		one.room = [2]float64{half, half}
		if made.says.Abreast == 2 {
			// port first, where a captain sits
			hand := float64(2*n - 1)
			one.eye.X = hand * min(half/2, .62)
			one.room = [2]float64{half - math.Abs(one.eye.X),
				math.Abs(one.eye.X)}
			if n == 0 {
				one.room[0], one.room[1] = one.room[1], one.room[0]
			}
		}
		one.eye.Z = z
		one.eye.Y = min(top-eyeUnder, max(sill+eyeOverSill, view.ahead(z)))
		low := view.keel(z) + hullWall
		one.pan = max(one.eye.Y-eyeOverPan, low+panLeast)
		one.floor = max(one.pan-panOverFloor, low)
		face := z - panelAhead
		high := one.eye.Y - panelUnder
		if over := view.top(face); over < high+.09 {
			high = max(over-.09, view.keel(face)+.3)
		}
		one.tall = min(panelTall, high-one.pan+.02)
		if one.tall < .15 {
			return fmt.Errorf("the canopy stands %.2f m over the body at "+
				"z %g: too low for a seat and a panel", top-sill, back)
		}
		one.panel = maths.V(one.eye.X, high-one.tall/2, face)
		reach := view.within(face-.05, high) - .035
		if out, _ := whole.at(face); face > whole.z[0] {
			reach = min(reach, out-.015)
		}
		if made.says.Abreast == 2 {
			reach = min(reach-math.Abs(one.eye.X), math.Abs(one.eye.X)-.01)
		}
		one.wide = min(panelHalf, reach)
		if one.wide < .12 {
			return fmt.Errorf("the glass is too narrow for a panel at z "+
				"%.2f, before the seat at z %g: move the seat back", face, back)
		}
		made.crew = append(made.crew, one)
	}
	return nil
}

// addCockpit opens the skin under a canopy and adds what is in the room.
func (row *vehicleProfile) addCockpit(spec vehiclePartSpec) error {
	if spec.Cockpit == nil {
		spec.Cockpit = &vehicleCockpit{}
	}
	says, err := spec.Cockpit.filled()
	if err != nil {
		return err
	}
	view := cockpitView{slices: map[float64][2][]maths.Vec{}}
	if view.glass, view.glassFrame, err = row.host(says.Canopy); err != nil {
		return fmt.Errorf("cockpit canopy: %w", err)
	}
	if view.body, view.bodyFrame, err = row.host(says.Body); err != nil {
		return fmt.Errorf("cockpit body: %w", err)
	}
	room, err := view.room(says)
	if err != nil {
		return err
	}
	work := &cockpitWork{}
	if err := room.furnish(work); err != nil {
		return err
	}
	pane := cockpitCut{glass: true}
	for _, p := range room.line {
		pane.z = append(pane.z, p.Z)
		pane.wide = append(pane.wide, p.X)
		pane.sill = append(pane.sill, p.Y)
	}
	cut := append([]string{says.Body}, says.Through...)
	for _, name := range says.Through {
		if !slices.ContainsFunc(row.parts, func(item vehiclePart) bool {
			return item.spec.Name == name
		}) {
			return fmt.Errorf("cockpit through: %q: name a part written above "+
				"the cockpit", name)
		}
	}
	for i := range row.parts {
		switch name := row.parts[i].spec.Name; {
		case name == says.Canopy:
			row.parts[i].hole = &pane
		case slices.Contains(cut, name):
			row.parts[i].hole = &room.hole
		}
	}
	before := len(row.parts)
	row.furnished(spec.Name, work)
	// the room goes where its body goes, and is inside the body's bounds
	_, moves := row.carrier(says.Body, 1)
	for i := range row.parts[before:] {
		row.parts[before+i].moves = moves
	}
	return nil
}

// furnished adds what was made for a cockpit as parts of the vehicle.
func (row *vehicleProfile) furnished(name string, work *cockpitWork) {
	for _, piece := range work.pieces {
		item := vehiclePart{hand: 1, frame: maths.Local(), patch: piece.skin,
			finish: vehicleMaterials[piece.matter.finish],
			spec: vehiclePartSpec{Name: name + "/" + piece.name,
				Shape: "cockpit", Finish: piece.matter.finish,
				Colour: piece.matter.colour}}
		first := piece.skin.surface[0][0]
		item.patchBounds = maths.NewBox(first, first)
		for _, one := range piece.skin.surface {
			for _, p := range one {
				item.patchBounds = enclosing(item.patchBounds, maths.NewBox(p, p))
			}
		}
		row.parts = append(row.parts, item)
	}
	for _, one := range work.stock {
		row.parts = append(row.parts, vehiclePart{hand: 1, frame: one.frame,
			stock: one.kind, spec: vehiclePartSpec{
				Name: name + "/" + one.name, Shape: "stock"}})
	}
}
