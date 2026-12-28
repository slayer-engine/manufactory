// Package lightrig gives every lamp an address and drives all lamps from
// one table of levels, sampled at a time. It makes no geometry: a maker
// builds a lamp's mesh once, and the table reaches the picture through
// textures.
package lightrig

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// ErrRig is a rig, a driver or a board that cannot be made. The error
// says why.
var ErrRig = errors.New("lightrig")

// Point is a lamp's light at one level: its body's colour and what it
// gives off.
type Point struct {
	Level        float64
	Colour, Glow maths.Light
}

// Curve is a kind's light by level: straight lines from each point to
// the next, the first point's light below it and the last's above.
type Curve []Point

// At is the colour and glow at a level. A level that is not a number is
// read as the first point's.
func (curve Curve) At(level float64) (colour, glow maths.Light) {
	if len(curve) == 0 {
		return maths.Light{}, maths.Light{}
	}
	if !(level > curve[0].Level) {
		return curve[0].Colour, curve[0].Glow
	}
	for next := 1; next < len(curve); next++ {
		to := curve[next]
		if level <= to.Level {
			from := curve[next-1]
			along := (level - from.Level) / (to.Level - from.Level)
			return mix(from.Colour, to.Colour, along),
				mix(from.Glow, to.Glow, along)
		}
	}
	last := curve[len(curve)-1]
	return last.Colour, last.Glow
}

// mix is the light a share of the way from one light to another.
func mix(from, to maths.Light, along float64) maths.Light {
	return from.Scale(1 - along).Add(to.Scale(along))
}

// Kind is what a lamp is: its light by level, and its Size, how far from
// its place in metres the lamp reaches.
type Kind struct {
	Name  string
	Size  float64
	Curve Curve
}

// Lamp is where one lamp is and which way it faces, in the rig's own
// space, and which of the rig's kinds it is.
type Lamp struct {
	At, Facing maths.Vec
	Kind       int
}

// Naming is the names of a rig's lamps by number, and back.
type Naming interface {
	Name(number int) string
	Number(name string) (int, bool)
}

// Rig is an ordered list of lamps. A lamp's number is its place in the
// list, from nought, and never moves.
type Rig interface {
	Naming
	Len() int
	Kinds() []Kind
	Lamp(number int) Lamp
	// Find is the lamp of a kind that a point is on, if any.
	Find(kind int, point maths.Vec) (int, bool)
}

// checkKinds refuses a set of kinds that no lamp could be.
func checkKinds(kinds []Kind) error {
	if len(kinds) == 0 {
		return fmt.Errorf("%w: a rig needs a kind of lamp", ErrRig)
	}
	for _, kind := range kinds {
		if !(kind.Size > 0) || math.IsInf(kind.Size, 0) {
			return fmt.Errorf("%w: kind %q has size %v", ErrRig,
				kind.Name, kind.Size)
		}
		if err := checkCurve(kind); err != nil {
			return err
		}
	}
	return nil
}

// checkCurve refuses a kind with no points or with levels that do not
// rise.
func checkCurve(kind Kind) error {
	if len(kind.Curve) == 0 {
		return fmt.Errorf("%w: kind %q has no curve", ErrRig, kind.Name)
	}
	for next := 1; next < len(kind.Curve); next++ {
		if !(kind.Curve[next].Level > kind.Curve[next-1].Level) {
			return fmt.Errorf("%w: kind %q's levels do not rise",
				ErrRig, kind.Name)
		}
	}
	return nil
}

// reach is the largest size among the kinds.
func reach(kinds []Kind) float64 {
	widest := 0.0
	for _, kind := range kinds {
		widest = max(widest, kind.Size)
	}
	return widest
}

// gridReaches is how many of the widest reach a cell of a list's grid is
// across. Picked 2026-12-22: at four, a lamp falls in few cells and a
// cell holds few lamps.
const gridReaches = 4

// cell is a cube of space in a grid, by its place along each axis.
type cell struct{ x, y, z int32 }

// cellAt is the cell of a grid of an edge that a point falls in.
func cellAt(point maths.Vec, edge float64) cell {
	return cell{int32(math.Floor(point.X / edge)),
		int32(math.Floor(point.Y / edge)),
		int32(math.Floor(point.Z / edge))}
}

// List is a rig of lamps given one at a time, found by a grid of cells.
type List struct {
	Naming
	kinds []Kind
	lamps []Lamp
	edge  float64
	grid  map[cell][]int32
}

// names is a naming that stores each name.
type names struct {
	byNumber []string
	byName   map[string]int
}

// Name is the lamp's stored name, or nothing for no lamp.
func (stored names) Name(number int) string {
	if number < 0 || number >= len(stored.byNumber) {
		return ""
	}
	return stored.byNumber[number]
}

// Number is the number of the lamp with a name.
func (stored names) Number(name string) (int, bool) {
	number, found := stored.byName[name]
	return number, found
}

// NewList is a rig of the lamps, named in the same order. Two lamps with
// one name are refused.
func NewList(kinds []Kind, lamps []Lamp, named []string) (*List, error) {
	if len(named) != len(lamps) {
		return nil, fmt.Errorf("%w: %d names for %d lamps", ErrRig,
			len(named), len(lamps))
	}
	stored := names{byNumber: append([]string(nil), named...),
		byName: make(map[string]int, len(named))}
	for number, name := range named {
		if first, taken := stored.byName[name]; taken {
			return nil, fmt.Errorf("%w: lamps %d and %d are both %q",
				ErrRig, first, number, name)
		}
		stored.byName[name] = number
	}
	return NewNamedList(kinds, lamps, stored)
}

// NewNamedList is a rig of the lamps whose names are worked out by a
// naming, which must give each number a name of its own.
func NewNamedList(kinds []Kind, lamps []Lamp, named Naming) (*List, error) {
	if err := checkKinds(kinds); err != nil {
		return nil, err
	}
	list := &List{Naming: named, kinds: kinds,
		lamps: append([]Lamp(nil), lamps...),
		edge:  gridReaches * reach(kinds),
		grid:  map[cell][]int32{}}
	for number, lamp := range list.lamps {
		if lamp.Kind < 0 || lamp.Kind >= len(kinds) {
			return nil, fmt.Errorf("%w: lamp %d is of kind %d", ErrRig,
				number, lamp.Kind)
		}
		list.file(number, lamp)
	}
	return list, nil
}

// file puts a lamp in every cell of the grid that its reach touches.
func (list *List) file(number int, lamp Lamp) {
	size := list.kinds[lamp.Kind].Size
	out := maths.V(size, size, size)
	low := cellAt(lamp.At.Sub(out), list.edge)
	high := cellAt(lamp.At.Add(out), list.edge)
	for x := low.x; x <= high.x; x++ {
		for y := low.y; y <= high.y; y++ {
			for z := low.z; z <= high.z; z++ {
				key := cell{x, y, z}
				list.grid[key] = append(list.grid[key], int32(number))
			}
		}
	}
}

// Len is how many lamps the list holds.
func (list *List) Len() int { return len(list.lamps) }

// Kinds is the list's kinds of lamp.
func (list *List) Kinds() []Kind { return list.kinds }

// Lamp is the lamp of a number, which must be below Len.
func (list *List) Lamp(number int) Lamp { return list.lamps[number] }

// Find is the nearest lamp of a kind that reaches the point.
func (list *List) Find(kind int, point maths.Vec) (int, bool) {
	if kind < 0 || kind >= len(list.kinds) {
		return 0, false
	}
	best := nearest{within: list.kinds[kind].Size}
	for _, number := range list.grid[cellAt(point, list.edge)] {
		if lamp := list.lamps[number]; lamp.Kind == kind {
			best.offer(int(number), lamp.At.Sub(point))
		}
	}
	return best.number, best.found
}

// nearest is the closest lamp offered so far that lies within reach.
type nearest struct {
	within float64
	number int
	found  bool
}

// offer takes a lamp that far from the point if none closer was seen.
func (best *nearest) offer(number int, away maths.Vec) {
	if far := away.Len(); far <= best.within {
		best.within, best.number, best.found = far, number, true
	}
}

// Placing says where the lamp that answers a lamp stands and faces.
type Placing func(number int, lamp Lamp) (at, facing maths.Vec)

// Mirror is the rig that answers another: the same count, kinds, names
// and numbers, each lamp where the placing puts it.
func Mirror(rig Rig, place Placing) (*List, error) {
	lamps := make([]Lamp, rig.Len())
	for number := range lamps {
		lamp := rig.Lamp(number)
		lamp.At, lamp.Facing = place(number, lamp)
		lamps[number] = lamp
	}
	return NewNamedList(rig.Kinds(), lamps, rig)
}
