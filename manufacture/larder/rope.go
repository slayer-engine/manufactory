package larder

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/manufacture/geometry"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Rope is laid rope: three strands twisted together one way, each of yarns
// twisted the other, so that the yarns lie nearly along the rope. It follows
// its points, or is coiled down on a deck.
type Rope struct {
	// Radius is half the rope's thickness.
	Radius float64 `yaml:"radius"`
	// Lay is how far along the rope a strand goes once round it, in
	// thicknesses of the rope. Nought is 3.2; more is softer.
	Lay float64 `yaml:"lay"`
	// Points are places it goes through, for a rope that is not coiled, and
	// for one that is, where its end goes after the coil.
	Points [][3]float64 `yaml:"points"`
	Coil   *Coil        `yaml:"coil"`
	Colour [3]float64   `yaml:"colour"`
}

// Coil is a rope coiled down with the sun, one turn on another, on y nought.
type Coil struct {
	Radius float64 `yaml:"radius"` // to the middle of the rope
	Turns  int     `yaml:"turns"`
	// Loose is how far the turns stray from one another, in thicknesses.
	Loose float64 `yaml:"loose"`
}

// How rope is made. Its strands' place and size are arithmetic: three rounds
// that touch, in a round. The rest is picked.
const (
	ropeStrands = 3
	ropeMiddle  = .536 // from the rope's middle to a strand's, of its radius
	ropeStrand  = .484 // a strand's radius: three that touch, pressed a little
	ropeYarns   = 11   // seen round a strand
	ropeLay     = 3.2
	ropeStep    = .26 // from one ring to the next, in radii of the rope
	ropeRound   = 44  // pieces round a strand, four to a yarn
	ropeMost    = 60  // metres in one part
	// ropeLies is how high its middle is off what it lies on, in radii: its
	// strands and their unevenness stand a little out of it.
	ropeLies = ropeMiddle + ropeStrand*1.025

	// The twine whipped round each end: how far out it is wound, how thick
	// it is, and how far along it goes, all of the rope's radius.
	ropeWound    = 1.04
	ropeTwine    = .085
	ropeWhipping = 1.8
)

// Check says what is wrong with a rope.
func (rope Rope) Check() error {
	switch {
	case !(rope.Radius >= .001 && rope.Radius <= .1):
		return fmt.Errorf("%w: a rope's radius is .001 to .1 m", ErrLarder)
	case rope.Lay != 0 && !(rope.Lay >= 2 && rope.Lay <= 6):
		return fmt.Errorf("%w: a rope's lay is 2 to 6 of its thickness, or "+
			"nought for %.1f", ErrLarder, ropeLay)
	case rope.Coil == nil && len(rope.Points) < 2:
		return fmt.Errorf("%w: a rope wants a coil, or two points or more",
			ErrLarder)
	}
	if coil := rope.Coil; coil != nil && (coil.Turns < 1 || coil.Turns > 40 ||
		!(coil.Radius > 3*rope.Radius) || !(coil.Loose >= 0 &&
		coil.Loose <= 1)) {
		return fmt.Errorf("%w: a coil is 1 to 40 turns, of a radius over 3 "+
			"of the rope's, and loose by nought to one", ErrLarder)
	}
	if long := measured(rope.way()); !(long < ropeMost) {
		return fmt.Errorf("%w: %.0f m of rope is more than %d", ErrLarder,
			long, ropeMost)
	}
	return nil
}

// measured is how long a line is.
func measured(line []maths.Vec) float64 {
	long := 0.0
	for i := 1; i < len(line); i++ {
		long += line[i].Sub(line[i-1]).Len()
	}
	return long
}

// way is the line the rope's middle follows, in even short steps.
func (rope Rope) way() []maths.Vec {
	var line []maths.Vec
	if rope.Coil != nil {
		line = rope.coiled()
	}
	for _, p := range rope.Points {
		line = append(line, maths.V(p[0], p[1], p[2]))
	}
	return stepped(line, ropeStep*rope.Radius)
}

// berth is one of the places a coil's turns lie in, counted from the deck:
// out and in, then in and out over them, so that the rope never has to cross
// a row it has just laid.
func (rope Rope) berth(which int) (out, up float64) {
	const beside, nested = .96, .88 // of a thickness: turns sink into turns
	thick, row, column := 2*rope.Radius, which/2, which%2
	if row%2 == 1 {
		column = 1 - column
	}
	return rope.Coil.Radius - float64(column)*thick*beside,
		ropeLies*rope.Radius + float64(row)*thick*nested
}

// coiled is the coil's own places. The rope moves to its next berth over the
// end of its time in each, and a berth is that much short of a turn: so the
// turn over it has always moved off before it comes.
func (rope Rope) coiled() []maths.Vec {
	const each, moving = 50, .12 // places to a turn, and turns to a move
	const stay = 1 - moving
	coil, thick := rope.Coil, 2*rope.Radius
	var line []maths.Vec
	for i := range coil.Turns*each + 1 {
		turned := float64(i) / each
		which := math.Floor(turned / stay)
		step := maths.Smooth(stay-moving, stay, turned-which*stay)
		if (which+1)*stay > float64(coil.Turns) {
			step = 0 // it ends before it would be there, and so stays
		}
		out, up := rope.berth(int(which))
		nextOut, nextUp := rope.berth(int(which) + 1)
		sine, cosine := math.Sincos(-fullTurn * turned) // with the sun
		stray := coil.Loose * thick * noise.Fractal(uint64(coil.Turns)+9,
			cosine*1.3, sine*1.3, turned*.6, 2)
		out += (nextOut-out)*step + stray
		up += (nextUp - up) * step
		// the twine round its first end lies on the deck, and lifts it
		gone := turned * fullTurn * coil.Radius / rope.Radius
		up += (ropeWound + ropeTwine - ropeLies) * rope.Radius *
			(1 - maths.Smooth(ropeWhipping, 4*ropeWhipping, gone))
		line = append(line, maths.V(out*cosine, up, out*sine))
	}
	return line
}

// stepped is a smooth line through places, cut into even steps.
func stepped(places []maths.Vec, step float64) []maths.Vec {
	const fine = 12
	at := func(i int) maths.Vec {
		return places[min(max(i, 0), len(places)-1)]
	}
	var line []maths.Vec
	left := 0.0
	last := at(0)
	line = append(line, last)
	for i := range len(places) - 1 {
		a, b, c, d := at(i-1), at(i), at(i+1), at(i+2)
		for k := 1; k <= fine; k++ {
			share := float64(k) / fine
			next := maths.V(
				geometry.CatmullRom(a.X, b.X, c.X, d.X, share),
				geometry.CatmullRom(a.Y, b.Y, c.Y, d.Y, share),
				geometry.CatmullRom(a.Z, b.Z, c.Z, d.Z, share))
			way := next.Sub(last)
			for long := way.Len(); long > 0 && left+step <= long; {
				left += step
				line = append(line, last.Add(way.Scale(left/long)))
			}
			left -= way.Len()
			last = next
		}
	}
	return line
}

// Box is the room the rope takes.
func (rope Rope) Box() (maths.Box, error) {
	if err := rope.Check(); err != nil {
		return maths.Box{}, err
	}
	box := maths.EmptyBounds()
	const proud = 1.3 // its whipping stands off it
	for _, at := range rope.way() {
		out := maths.V(1, 1, 1).Scale(proud * rope.Radius)
		box = geometry.Enclosing(box, maths.NewBox(at.Sub(out), at.Add(out)))
	}
	return box, nil
}

// Make is the rope: its strands, and twine whipped round each end.
func (rope Rope) Make(seed uint64) ([]thing.Thing, error) {
	if err := rope.Check(); err != nil {
		return nil, err
	}
	line, skin := rope.way(), &Skin{}
	for strand := range ropeStrands {
		skin.strand(line, rope, strand, seed)
	}
	on := &bench{}
	on.put(skin, Round, &thing.Material{Name: "manila rope",
		Colour: light(rope.Colour), Texture: &hemp{light(rope.Colour), seed}})
	whipping := &Skin{}
	whipping.whipped(line, rope.Radius)
	on.put(whipping, Round, &thing.Material{Name: "waxed whipping twine",
		Colour: maths.RGB(.40, .33, .22), Gloss: .3, Index: 1.45, Satin: .5})
	return on.made, errors.Join(on.faults...)
}

// Wire is lengths of bent wire, round in their bends, each through its places.
func Wire(radius float64, lengths ...[]maths.Vec) (*mesh.Mesh, error) {
	const round = 12
	skin := &Skin{}
	for i, places := range lengths {
		line := stepped(places, 2*radius)
		end := places[len(places)-1]
		if line[len(line)-1].Sub(end).Len() > radius/2 {
			line = append(line, end) // the last even step fell short of it
		}
		skin.Cord(line, radius, round, float64(i), nil)
	}
	return skin.Mesh(Round)
}

// strand adds one of the rope's three. Along it the chart runs in turns of
// its yarns, so that they can be coloured apart.
func (skin *Skin) strand(line []maths.Vec, rope Rope, which int, seed uint64) {
	frames, lay := carried(line), rope.Lay
	if lay == 0 {
		lay = ropeLay
	}
	turn := fullTurn / (lay * 2 * rope.Radius) // of the strand, a metre
	middle := make([]maths.Vec, len(line))
	for i, frame := range frames {
		sine, cosine := math.Sincos(turn*frame.along +
			fullTurn*float64(which)/ropeStrands)
		middle[i] = line[i].Add(frame.side.Scale(
			ropeMiddle * rope.Radius * cosine)).Add(frame.up.Scale(
			ropeMiddle * rope.Radius * sine))
	}
	skin.Cord(middle, ropeStrand*rope.Radius, ropeRound, float64(which),
		func(angle, along float64) float64 {
			// the yarns go the other way about, and so lie along the rope
			yarn := ropeYarns * (angle - .9*turn*along) / 2
			slack := noise.Fractal(seed+uint64(which), along/rope.Radius*.7,
				angle, 0, 2)
			return 1 - .10 + .10*math.Sqrt(math.Abs(math.Cos(yarn))) +
				.025*slack
		})
}

// whipped winds twine round both ends of a line.
func (skin *Skin) whipped(line []maths.Vec, radius float64) {
	const turns, short = 9, .3 // short of the very end
	for end, hand := range []int{1, -1} {
		from := 0
		if hand < 0 {
			from = len(line) - 1
		}
		way := line[from+hand*2].Sub(line[from]).Unit()
		side := maths.V(0, 1, 0)
		if math.Abs(way.Y) > .9 {
			side = maths.V(1, 0, 0)
		}
		side = side.Sub(way.Scale(side.Dot(way))).Unit()
		up := way.Cross(side)
		var wound []maths.Vec
		const pieces = 26
		for i := range turns*pieces + 1 {
			sine, cosine := math.Sincos(fullTurn * float64(i) / pieces)
			along := radius * (short + (ropeWhipping-short)*
				float64(i)/(turns*pieces))
			wound = append(wound, line[from].Add(way.Scale(along)).
				Add(side.Scale(ropeWound*radius*cosine)).
				Add(up.Scale(ropeWound*radius*sine)))
		}
		skin.Cord(wound, ropeTwine*radius, 10, float64(end), nil)
	}
}

// hemp is rope's colour: yarn by yarn a little apart, and dark between them.
type hemp struct {
	colour maths.Light
	seed   uint64
}

// At is the colour at a place on a strand: round it, along it, and which.
func (rope *hemp) At(p maths.Vec) maths.Light {
	const least, more = .78, .34
	fine := noise.Fractal(rope.seed, p.X*ropeYarns, p.Y*900, p.Z*7, 3)
	return clamped(rope.colour.Scale(least + more*(.5+fine)))
}
