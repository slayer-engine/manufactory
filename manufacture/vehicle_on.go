package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// vehicleOn puts a part on the skin of a body, so that nobody has to work
// out where a curved skin is. Lengths are metres, in the body's own frame.
type vehicleOn struct {
	// Part is the body or duct-loft, written above what stands on it.
	Part string `yaml:"part"`
	// Z is how far along the body.
	Z float64 `yaml:"z"`
	// Up is the height on the starboard side; Out is how far from the
	// middle on the top, or beneath when Under is said. One of the two.
	Up    *float64 `yaml:"up"`
	Out   *float64 `yaml:"out"`
	Under bool     `yaml:"under"`
	// Band keeps a patch to its z all the way round, for a joint or a belt.
	// Without it a patch lies straight, and on a cone that leaves its z.
	Band bool `yaml:"band"`
	// Port puts it on the port side alone; mirror puts it on both.
	Port bool `yaml:"port"`
	// Sink is how far into the skin the part's own origin goes.
	Sink float64 `yaml:"sink"`
}

// skinSpot is a place on a body's skin.
type skinSpot struct {
	at, out maths.Vec // the place, and the way out of the skin
	along   maths.Vec // the way aft along the skin
}

// skinSheet is a body's sheet with its rings measured round, to be walked
// by metres.
type skinSheet struct {
	sheet
	sides int
}

// station is the place along the sheet, in sections, of a place in metres.
func (made skinSheet) station(z float64) (float64, bool) {
	last := len(made.rings) - 1
	if z < made.rings[0][0].Z || z > made.rings[last][0].Z {
		return 0, false
	}
	k := 0
	for k+2 <= last && made.rings[k+1][0].Z <= z {
		k++
	}
	low, high := made.rings[k][0].Z, made.rings[k+1][0].Z
	return made.at[k] + (z-low)/(high-low)*(made.at[k+1]-made.at[k]), true
}

// skin is the sheet's place and normal at a station and a place round, in
// sides, which may be past either end of the ring.
func (made skinSheet) skin(station, around float64) (at, out maths.Vec) {
	around = math.Mod(math.Mod(around, float64(made.sides))+
		float64(made.sides), float64(made.sides))
	i := min(int(around), made.sides-1)
	return made.point(made.span(station), i, station, around, 0)
}

// drawn is the skin where it is seen. A quad is drawn as two triangles,
// and where it is twisted they stand off the smooth sheet between its
// corners: the place is moved along its normal on to the one it is over.
func (made skinSheet) drawn(here skinPlace) (at, out maths.Vec) {
	at, out = made.skin(here.station, here.around)
	whole := float64(made.sides)
	around := math.Mod(math.Mod(here.around, whole)+whole, whole)
	k, i := made.span(here.station), min(int(around), made.sides-1)
	along := (here.station - made.at[k]) / (made.at[k+1] - made.at[k])
	p, _ := made.quad(k, i)
	a, b, c := p[0], p[1], p[2]
	if around-float64(i) < along {
		b, c = p[2], p[3]
	}
	face := b.Sub(a).Cross(c.Sub(a))
	if under := out.Dot(face); under != 0 {
		at = at.Add(out.Scale(a.Sub(at).Dot(face) / under))
	}
	return at, out
}

// find is the place round, in sides, where the skin is as high or as far
// out as asked. A ring goes from the starboard waist over the deck.
func (made skinSheet) find(station float64, on vehicleOn) (float64, bool) {
	quarter := float64(made.sides) / 4
	from, to, want := -quarter, quarter, 0.0
	read := func(p maths.Vec) float64 { return p.Y }
	if on.Up != nil {
		want = *on.Up
	} else {
		want, read = *on.Out, func(p maths.Vec) float64 { return p.X }
		from, to = 2*quarter, 0 // over the deck, port to starboard
		if on.Under {
			from, to = 2*quarter, 4*quarter
		}
	}
	value := func(around float64) float64 {
		at, _ := made.skin(station, around)
		return read(at)
	}
	if want < value(from) || want > value(to) {
		return 0, false
	}
	for range 60 {
		middle := (from + to) / 2
		if value(middle) < want {
			from = middle
		} else {
			to = middle
		}
	}
	return (from + to) / 2, true
}

// spot is the skin at a place found, looking aft: level on a side, and
// straight along the body on the top or beneath.
func (made skinSheet) spot(here skinPlace, on vehicleOn) skinSpot {
	at, out := made.skin(here.station, here.around)
	axis := maths.Vec{Y: 1}
	if on.Up == nil {
		axis = maths.Vec{X: 1}
	}
	const most = .95 // picked: past this a side is a deck, and level is any way
	along := out.Cross(axis)
	if math.Abs(out.Dot(axis)) > most {
		along = onSkin(maths.Vec{Z: 1}, out)
	}
	if along.Z < 0 {
		along = along.Scale(-1)
	}
	return skinSpot{at: at, out: out, along: along.Unit()}
}

// skinPlace is a place on a sheet: how far along in sections, and how far
// round in sides.
type skinPlace struct{ station, around float64 }

// onSkin is a direction with what points out of the skin taken away.
func onSkin(way, out maths.Vec) maths.Vec {
	return way.Sub(out.Scale(way.Dot(out)))
}

// runs is how the skin moves for a section aft and for a side round.
func (made skinSheet) runs(here skinPlace) (aft, round maths.Vec) {
	const near = 1e-3 // of a section or a side, to feel which way it runs
	last := made.at[len(made.at)-1]
	from, to := max(0, here.station-near), min(last, here.station+near)
	a, _ := made.skin(from, here.around)
	b, _ := made.skin(to, here.around)
	c, _ := made.skin(here.station, here.around-near)
	d, _ := made.skin(here.station, here.around+near)
	return b.Sub(a).Scale(1 / (to - from)), d.Sub(c).Scale(1 / (2 * near))
}

// walk goes straight ahead over the skin, as a tape laid on it would, so
// many metres in so many steps, and says which way it is going when it
// gets there. It is false where the body ends.
func (made skinSheet) walk(here skinPlace, way maths.Vec,
	metres float64, steps int) (skinPlace, maths.Vec, bool) {
	last := made.at[len(made.at)-1]
	by := metres / float64(steps)
	for range steps {
		aft, round := made.runs(here)
		// the step that moves by metres the way it is going: two unknowns
		e, f, g := aft.Dot(aft), aft.Dot(round), round.Dot(round)
		p, q := way.Dot(aft)*by, way.Dot(round)*by
		under := e*g - f*f
		here.station += (p*g - q*f) / under
		here.around += (q*e - p*f) / under
		if math.IsNaN(here.around) || math.IsInf(here.around, 0) ||
			!(here.station >= 0 && here.station <= last) {
			return here, way, false
		}
		_, out := made.skin(here.station, here.around)
		way = onSkin(way, out).Unit()
	}
	return here, way, true
}

// host is the skin a part stands on.
func (row *vehicleProfile) host(name string) (skinSheet, maths.Subspace,
	error) {
	for _, item := range row.parts {
		if item.spec.Name != name {
			continue
		}
		if item.straight {
			break
		}
		var made sheet
		switch item.spec.Shape {
		case "body":
			made = bodySheet(item.spec)
		case "duct-loft":
			made, _ = ductSheets(item.duct, item.spec.Crease)
			made = evenly(made)
		default:
			continue
		}
		return skinSheet{sheet: made, sides: len(made.rings[0])},
			item.frame, nil
	}
	return skinSheet{}, maths.Subspace{}, fmt.Errorf("on part: %q: name a "+
		"body or duct-loft that is curved and is written above this part", name)
}

// evenly lays the points of a duct's rings out again, alike in every
// quarter: a ring made of corners and straights has places that are the
// same place, and a tape cannot be laid over those.
func evenly(made sheet) sheet {
	const quarter = 32 // picked: a corner is missed by a millimetre or so
	rings := make([][]maths.Vec, len(made.rings))
	for k, ring := range made.rings {
		// a duct's ring is four corners, and a quarter runs from the middle
		// of one straight to the middle of the next
		corner := len(ring) / 4
		for q := range 4 {
			before := ring[(q*corner+len(ring)-1)%len(ring)]
			after := ring[(q+1)*corner%len(ring)]
			line := []maths.Vec{before.Add(ring[q*corner]).Scale(.5)}
			line = append(line, ring[q*corner:(q+1)*corner]...)
			line = append(line, line[len(line)-1].Add(after).Scale(.5))
			rings[k] = append(rings[k], spaced(line, quarter)...)
		}
	}
	return newSheet(rings, made.at, made.crease)
}

// spaced is so many points along a line, evenly, without its last.
func spaced(line []maths.Vec, count int) []maths.Vec {
	whole := 0.0
	for i := 1; i < len(line); i++ {
		whole += line[i].Sub(line[i-1]).Len()
	}
	points := make([]maths.Vec, 0, count)
	i, passed := 1, 0.0
	for n := range count {
		want := whole * float64(n) / float64(count)
		long := line[i].Sub(line[i-1]).Len()
		for i+1 < len(line) && passed+long < want {
			passed += long
			i++
			long = line[i].Sub(line[i-1]).Len()
		}
		share := 0.0
		if long > 0 {
			share = (want - passed) / long
		}
		points = append(points, line[i-1].Add(
			line[i].Sub(line[i-1]).Scale(share)))
	}
	return points
}

// checkOn refuses a place that says too much or too little.
func (spec vehiclePartSpec) checkOn() error {
	on := spec.On
	switch {
	case on == nil && spec.Shape == "patch":
		return errors.New("a patch is a piece of a body's skin: say which " +
			"with on")
	case on == nil:
		return nil
	case (on.Up == nil) == (on.Out == nil):
		return errors.New("on needs z, and one of up, the height on the " +
			"side, and out, the distance from the middle on the top")
	case on.Band && spec.Shape != "patch":
		return errors.New("on takes band only for a patch")
	case spec.Shape == "patch" && (spec.TurnDeg[0] != 0 || spec.TurnDeg[2] != 0 ||
		on.Band && spec.TurnDeg[1] != 0):
		return errors.New("a patch lies on the skin: it takes only the " +
			"middle turn, on the spot, and a band takes none")
	case on.Port && spec.Mirror:
		return errors.New("on takes port or the part takes mirror, not both")
	case spec.Mount != "" || spec.At != [3]float64{}:
		return errors.New("on says where the part is: leave out at and mount")
	}
	return nil
}

// addOn places a part on a body's skin, each copy on the skin where it is.
func (row *vehicleProfile) addOn(item vehiclePart) error {
	spec := item.spec
	skin, frame, err := row.host(spec.On.Part)
	if err != nil {
		return err
	}
	hands := []float64{1}
	switch {
	case spec.Mirror:
		hands = append(hands, -1)
	case spec.On.Port:
		hands[0] = -1
	}
	for index := range max(1, spec.Repeat) {
		on := spec.stepped(index)
		station, along := skin.station(on.Z)
		if !along {
			return fmt.Errorf("on z: %g is past the end of %s", on.Z, on.Part)
		}
		around, found := skin.find(station, on)
		if !found {
			return fmt.Errorf("%s has no skin at z %g so high or so far out",
				on.Part, on.Z)
		}
		var patch *shell
		here := skinPlace{station, around}
		spot := skin.spot(here, on)
		if spec.Shape == "patch" {
			patch, err = skin.patch(spec, here, spot)
			if err != nil {
				return err
			}
		}
		for _, hand := range hands {
			one := item
			one.hand = hand
			if patch != nil {
				one.placePatch(*patch, frame, hand)
			} else {
				one.frame = spot.frame(spec, frame, hand)
			}
			bounds := one.patchBounds
			if patch == nil {
				if bounds, err = one.localBounds(); err != nil {
					return err
				}
				bounds = transformed(one.handed(bounds), one.frame)
			}
			row.bounds = enclosing(row.bounds, row.ride(&one, on.Part, bounds))
			row.parts = append(row.parts, one)
		}
	}
	return nil
}

// stepped is where one copy goes: along by the step's z, and up or out by
// its y or x.
func (spec vehiclePartSpec) stepped(index int) vehicleOn {
	on, by := *spec.On, float64(index)
	on.Z += by * spec.Step[2]
	if on.Up != nil {
		up := *on.Up + by*spec.Step[1]
		on.Up = &up
	} else {
		out := *on.Out + by*spec.Step[0]
		on.Out = &out
	}
	return on
}

// frame is the part's own frame on the skin: y out of it, minus z forward
// along it, turned as the part says. The port one is the starboard one in
// a mirror.
func (one skinSpot) frame(spec vehiclePartSpec, body maths.Subspace,
	hand float64) maths.Subspace {
	place := func(p maths.Vec) maths.Vec {
		p = body.Out(p)
		p.X *= hand
		return p
	}
	origin := one.at.Sub(one.out.Scale(spec.On.Sink))
	at := place(origin)
	up := place(origin.Add(one.out)).Sub(at).Unit()
	aft := place(origin.Add(one.along)).Sub(at).Unit()
	stood := maths.NewSubspace(at, maths.Orientation{
		X: up.Cross(aft), Y: up, Z: aft}, 1)
	return vehicleSocket{TurnDeg: spec.TurnDeg}.frame(hand).Within(stood)
}
