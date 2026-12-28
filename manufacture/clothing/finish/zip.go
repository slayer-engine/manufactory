package finish

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
)

// The parts of a zip, in metres. All picked, by a fine one for clothes.
const (
	toothStep = .0021 // from one tooth to the next
	toothLong = .0021 // how far each reaches past the middle
	toothOver = .0006 // and past it on the other side
	pullWide  = .0052 // the loop one pulls it by
	pullLong  = .0170
)

// zip is a closed zip up a line, its teeth from one side and the other by
// turns, with its pull hanging at the top.
func (made *finisher) zip(one pattern.Trim, panel int, at pattern.Flat) error {
	if one.End == nil {
		return fmt.Errorf("%w: zip %s has no end", ErrFinish, one.Zip)
	}
	end, err := pattern.Place(*one.End, made.names)
	if err != nil {
		return err
	}
	teeth := &skin{heavy: true}
	last := spot{}
	for k, place := range evened([]pattern.Flat{at, end}, toothStep) {
		here, ok := made.maps[panel].find(place)
		if !ok {
			return fmt.Errorf("%w: zip %s goes off the edge at %.3v", ErrFinish, one.Zip, place)
		}
		side := here.right
		if k%2 == 1 {
			side = side.Neg()
		}
		from, to := here, here
		from.at, to.at = here.at.Sub(side.Scale(toothOver)), here.at.Add(side.Scale(toothLong))
		teeth.stitch(from, to)
		last = here
	}
	name := made.sheet.Cut.Garment.Name + " zip"
	stuff := metals(one.Zip)
	if one.Colour != nil {
		stuff.Colour = light(*one.Colour)
	}
	stuff.Name = name
	done, err := teeth.thing(stuff)
	if err != nil {
		return err
	}
	made.made = append(made.made, done)
	pull, err := wired(pullLoop(last), true, stuff)
	made.made = append(made.made, pull)
	return err
}

// pullLoop is the line of the loop a zip is pulled by, hanging down from
// where the zip ends.
func pullLoop(top spot) []maths.Vec {
	const off = 2.2 * wire // clear of the teeth
	var loop []maths.Vec
	for _, corner := range [6][2]float64{{-.3, 0}, {.3, 0}, {.5, -.2}, {.5, -1}, {-.5, -1}, {-.5, -.2}} {
		loop = append(loop, top.at.Add(top.right.Scale(corner[0]*pullWide)).
			Add(top.up.Scale(corner[1]*pullLong)).Add(top.out.Scale(off)))
	}
	return loop
}
