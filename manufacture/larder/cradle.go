package larder

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Bottles at sea. She rolls more than she pitches, so a bottle lies fore and
// aft, where a roll only turns it, in two chocks cut to it and lined with
// leather: one under its belly and one under its neck. A brass bar goes across
// in front of each row and drops into a catch.

// Cradle holds one lying bottle. The bottle's middle is on y nought and z runs
// from its foot to its mouth.
type Cradle struct {
	// Foot is how far under the bottle's middle the chocks stand.
	Foot float64 `yaml:"foot"`
	// Colour is their wood. Nought is mahogany.
	Colour [3]float64 `yaml:"colour"`
}

// How a cradle is made, in metres.
const (
	chockThick   = .020
	chockShare   = .55   // how far up its side a bottle is held, of its radius
	chockWood    = .009  // beside the leather
	chockLeather = .0028 // its thickness
	chockSink    = .0003 // the bottle sinks into it
)

// Chock is where a bottle is held: how far along it, and its radius there.
type Chock struct{ Along, Radius float64 }

// Make is the chocks under a bottle, each with its leather.
func (cradle Cradle) Make(holds []Chock, seed uint64) ([]thing.Thing, error) {
	on := &bench{}
	wood, hide := &Skin{}, &Skin{}
	for _, one := range holds {
		if !(cradle.Foot > one.Radius+chockLeather) {
			return nil, fmt.Errorf("%w: a cradle's foot is %.3f m under a "+
				"bottle that is %.3f m thick there", ErrLarder, cradle.Foot,
				one.Radius)
		}
		wood.chock(one, cradle.Foot)
		hide.lining(one)
	}
	colour := cradle.Colour
	if colour == ([3]float64{}) {
		colour = [3]float64{.30, .098, .030}
	}
	made := wooden("cradle", colour, maths.V(1, 0, 0), maths.V(0, 1, 0), seed)
	made.Gloss, made.Satin = .9, .20
	on.put(wood, Edged, made)
	on.put(hide, Edged, leather())
	return on.made, errors.Join(on.faults...)
}

// leather is the oxblood leather of the ship's chairs.
func leather() *thing.Material {
	return &thing.Material{Name: "cradle leather",
		Colour: maths.RGB(.135, .046, .020), Gloss: .5, Index: 1.45, Satin: .5,
		Crinkle: &thing.Crinkle{Size: .0018, Slope: .12, Seed: 8}}
}

// chock is a block with a hollow in its top. Its section is drawn as strips
// from the foot up to the hollow, so that it is one closed solid.
func (skin *Skin) chock(one Chock, foot float64) {
	const pieces = 36
	hollow := one.Radius - chockSink + chockLeather
	top := -hollow * (1 - chockShare)
	half := math.Sqrt(hollow*hollow - top*top)
	line := [][2]float64{{-half - chockWood, top}, {-half, top}}
	from := math.Asin(half / hollow)
	for i := 1; i < pieces; i++ {
		angle := from * (2*float64(i)/pieces - 1)
		line = append(line, [2]float64{hollow * math.Sin(angle),
			-hollow * math.Cos(angle)})
	}
	line = append(line, [2]float64{half, top}, [2]float64{half + chockWood,
		top})
	skin.pressed(line, -foot, one.Along-chockThick/2, one.Along+chockThick/2)
}

// pressed is the solid between a line and a flat foot under it, from one z to
// another: its top, two faces, two ends and its foot, as one strip round it.
func (skin *Skin) pressed(line [][2]float64, foot, back, front float64) {
	first := len(skin.Corners)
	rows := []func(p [2]float64) maths.Vec{
		func(p [2]float64) maths.Vec { return maths.V(p[0], foot, back) },
		func(p [2]float64) maths.Vec { return maths.V(p[0], foot, front) },
		func(p [2]float64) maths.Vec { return maths.V(p[0], p[1], front) },
		func(p [2]float64) maths.Vec { return maths.V(p[0], p[1], back) },
		func(p [2]float64) maths.Vec { return maths.V(p[0], foot, back) },
	}
	for _, row := range rows {
		for _, p := range line {
			skin.Corners = append(skin.Corners, row(p))
		}
	}
	skin.Grid(first, len(rows)-1, len(line)-1)
	for _, side := range []struct {
		at   [2]float64
		hand int
	}{{line[0], 0}, {line[len(line)-1], 1}} {
		corner := len(skin.Corners)
		for _, row := range rows[:4] {
			skin.Corners = append(skin.Corners, row(side.at))
		}
		if side.hand == 0 {
			skin.Faces = append(skin.Faces,
				[3]int{corner, corner + 1, corner + 2},
				[3]int{corner, corner + 2, corner + 3})
			continue
		}
		skin.Faces = append(skin.Faces,
			[3]int{corner, corner + 2, corner + 1},
			[3]int{corner, corner + 3, corner + 2})
	}
	skin.Paint = append(skin.Paint, skin.Corners[len(skin.Paint):]...)
}

// lining is the leather in a chock's hollow, a hair wider than the wood and
// turned over its edge.
func (skin *Skin) lining(one Chock) {
	const over = .0016
	inner := one.Radius - chockSink
	reach := math.Acos(1-chockShare) + .10
	skin.trough(inner, inner+chockLeather, reach,
		one.Along-chockThick/2-over, one.Along+chockThick/2+over)
}

// trough is part of a pipe about z, open upward: from one radius to another,
// so far up each side, from one z to another.
func (skin *Skin) trough(inner, outer, reach, back, front float64) {
	const rows, round = 40, 4
	section := [round + 1][2]float64{{outer, back}, {inner, back},
		{inner, front}, {outer, front}, {outer, back}}
	first := len(skin.Corners)
	for i := range rows + 1 {
		angle := reach * (2*float64(i)/rows - 1)
		sine, cosine := math.Sincos(angle)
		for _, p := range section {
			skin.Corners = append(skin.Corners,
				maths.V(p[0]*sine, -p[0]*cosine, p[1]))
		}
	}
	skin.Grid(first, rows, round)
	last := first + rows*(round+1)
	skin.Faces = append(skin.Faces,
		[3]int{first, first + 2, first + 1}, [3]int{first, first + 3, first + 2},
		[3]int{last, last + 1, last + 2}, [3]int{last, last + 2, last + 3})
	skin.Paint = append(skin.Paint, skin.Corners[len(skin.Paint):]...)
}

// StayBar is the brass bar in front of a row of bottles. It lies along z, its
// middle on nought, and rests in an open catch at each end.
type StayBar struct {
	Length float64 `yaml:"length"`
	Radius float64 `yaml:"radius"`
	// Sleeves are where leather goes round it, along z, so that no glass
	// meets brass, and Sleeve how long each is.
	Sleeves []float64 `yaml:"sleeves"`
	Sleeve  float64   `yaml:"sleeve"`
	// Catches are where it is held, along z. None is one near each end.
	Catches []float64 `yaml:"catches"`
	// Arm is how far each catch reaches back to what it is screwed to, along x
	// with its sign.
	Arm float64 `yaml:"arm"`
}

// Check says what is wrong with a bar.
func (bar StayBar) Check() error {
	if !(bar.Length > .05 && bar.Length < 10) || !(bar.Radius >= .002 &&
		bar.Radius <= .03) || !(math.Abs(bar.Arm) < .5) ||
		!(bar.Sleeve >= 0) || !(12*bar.Radius < bar.Length) {
		return fmt.Errorf("%w: a stay bar wants a length, a radius of .002 "+
			"to .03 m, and an arm under half a metre", ErrLarder)
	}
	for _, at := range append(bar.held(), bar.Sleeves...) {
		if math.Abs(at) > bar.Length/2 {
			return fmt.Errorf("%w: a sleeve or a catch at %.3f is off the bar",
				ErrLarder, at)
		}
	}
	return nil
}

// held is where the bar's catches are.
func (bar StayBar) held() []float64 {
	const inset = 4.2 // of its radius
	if len(bar.Catches) > 0 {
		return slices.Clone(bar.Catches)
	}
	end := bar.Length/2 - inset*bar.Radius
	return []float64{-end, end}
}

// Box is the room the bar takes.
func (bar StayBar) Box() maths.Box {
	const proud = 3.4
	wide := proud * bar.Radius
	box := maths.NewBox(maths.V(-wide, -wide, -bar.Length/2-wide),
		maths.V(wide, wide, bar.Length/2+wide))
	box.Min.X = min(box.Min.X, bar.Arm-wide)
	box.Max.X = max(box.Max.X, bar.Arm+wide)
	return box
}

// Make is the bar, its two catches and its leather.
func (bar StayBar) Make(brass *thing.Material) ([]thing.Thing, error) {
	if err := bar.Check(); err != nil {
		return nil, err
	}
	const knob = 1.75
	metal, on := &Skin{}, &bench{}
	half := bar.Length / 2
	metal.Cord([]maths.Vec{maths.V(0, 0, -half), maths.V(0, 0, 0),
		maths.V(0, 0, half)}, bar.Radius, 40, 0, nil)
	for i, hand := range []float64{-1, 1} {
		metal.Wrap(26, 36, false, float64(i+1), func(u, v float64) maths.Vec {
			return globe(u, v).Scale(knob * bar.Radius).
				Add(maths.V(0, 0, hand*half))
		})
	}
	for _, at := range bar.held() {
		metal.catch(bar, at)
	}
	on.put(metal, Edged, brass)
	if len(bar.Sleeves) > 0 {
		hide := &Skin{}
		for i, at := range bar.Sleeves {
			long := bar.Sleeve / 2
			hide.Cord([]maths.Vec{maths.V(0, 0, at-long), maths.V(0, 0, at),
				maths.V(0, 0, at+long)}, bar.Radius+chockLeather, 32,
				float64(i), nil)
		}
		on.put(hide, Edged, leather())
	}
	return on.made, errors.Join(on.faults...)
}

// catch is an open hook under the bar, its horns above the middle so that the
// bar has to be lifted out, and an arm back to the post.
func (skin *Skin) catch(bar StayBar, at float64) {
	const thick, wide, horns = .55, 1.7, 2.35
	inner, half := 1.04*bar.Radius, wide*bar.Radius/2
	outer := inner + thick*bar.Radius
	skin.trough(inner, outer, horns, at-half, at+half)
	if bar.Arm == 0 {
		return
	}
	hand := math.Copysign(1, bar.Arm)
	start := maths.V(hand*(outer-.2*bar.Radius), -.5*bar.Radius, at)
	end := maths.V(bar.Arm, -.5*bar.Radius, at)
	skin.Cord([]maths.Vec{start, start.Add(end).Scale(.5), end},
		.62*bar.Radius, 24, 9, nil)
	skin.Cord([]maths.Vec{end.Sub(maths.V(hand*.004, 0, 0)), end},
		1.9*bar.Radius, 32, 10, nil)
}
