package manufacture

import (
	"errors"
	"fmt"
	"slices"
)

// retailMostStreams is the most props, or groups of stickers, a unit may
// list: the seed draws each from a stream of its own, a unit apart by
// this many.
const retailMostStreams = 16

// retailFit is how much a part may stand past the box a unit is drawn in,
// in metres: nothing.
const retailFit = 1e-9

// check is nil if the data is whole: every look a unit names is there,
// every list is the length it should be, every part lies in its unit's
// bays and storey, and there are enough unit types to draw a run in
// which no two of a kind stand together.
func (book retailBook) check() error {
	shell := book.Shell
	if book.Run.Units < 1 || !(shell.Floor > 0 && shell.Slab > 0 &&
		shell.Wall > 0 && shell.Partition > 0) {
		return errors.New("a run needs a unit, and a shell, a thickness")
	}
	if len(book.Units) < retailRangeNumbers {
		return errors.New("a run needs two types of unit to keep like " +
			"from standing beside like")
	}
	for name, data := range book.Materials {
		if err := data.check(); err != nil {
			return fmt.Errorf("material %s: %w", name, err)
		}
	}
	for name, prop := range book.Props {
		for _, part := range prop.Parts {
			if err := book.checkPart(part); err != nil {
				return fmt.Errorf("prop %s: %w", name, err)
			}
		}
	}
	for _, name := range book.unitNames() {
		if err := book.checkUnit(book.Units[name]); err != nil {
			return fmt.Errorf("unit %s: %w", name, err)
		}
	}
	return nil
}

// check is nil if a look has a colour and, if it glows, a glow.
func (data retailMaterial) check() error {
	if len(data.Colour) != retailColourNumbers {
		return errors.New("a colour is three numbers")
	}
	if len(data.Glow) != 0 && len(data.Glow) != retailColourNumbers {
		return errors.New("a glow is three numbers or none")
	}
	if data.Gloss < 0 || data.Gloss > 1 {
		return errors.New("a gloss is from nought to one")
	}
	return nil
}

// checkPart is nil if a part is one box or one prism, of a look there is,
// from a level there is.
func (book retailBook) checkPart(part retailPart) error {
	if _, known := book.Materials[part.Material]; !known {
		return fmt.Errorf("part %q has no material %q", part.Says,
			part.Material)
	}
	if retailLevel(part.From) < 0 {
		return fmt.Errorf("part %q: no level %q", part.Says, part.From)
	}
	boxed, prismed := len(part.Box) == retailBoxNumbers,
		len(part.Prism) == retailPrismNumbers
	if boxed == prismed {
		return fmt.Errorf("part %q is one box or one prism", part.Says)
	}
	if part.Step != nil && len(part.Step) != retailPointNumbers {
		return fmt.Errorf("part %q: a step is three numbers", part.Says)
	}
	if !slices.Contains([]string{"", "x", "y", "z"}, part.Axis) {
		return fmt.Errorf("part %q: axis is x, y or z", part.Says)
	}
	if part.Count < 0 {
		return fmt.Errorf("part %q: a count is not below nought", part.Says)
	}
	return nil
}

// checkUnit is nil if a unit's shell, parts, lights, scatters and props
// are in order.
func (book retailBook) checkUnit(unit retailUnit) error {
	if unit.Bays < 1 || !(unit.Weight > 0) || unit.Depth < 0 {
		return errors.New("bays, weight and depth are not below one, " +
			"nought and nought")
	}
	if err := book.checkShell(unit); err != nil {
		return err
	}
	for _, part := range unit.Parts {
		if err := book.checkPart(part); err != nil {
			return err
		}
		if err := unit.holds(part); err != nil {
			return err
		}
	}
	return book.checkLists(unit)
}

// checkShell is nil if a unit's opening lies in its front and the looks
// of its walls are there.
func (book retailBook) checkShell(unit retailUnit) error {
	names := []string{unit.Wall}
	if len(unit.Opening) != 0 {
		names = append(names, unit.Floor, unit.Ceiling, unit.Inner, unit.Sides)
		wide, tall := unit.size()
		open := unit.Opening
		if len(open) != retailRectNumbers || !(open[0] >= 0 &&
			open[0] < open[2] && open[2] <= wide && open[1] >= 0 &&
			open[1] < open[3] && open[3] <= tall) {
			return errors.New("an opening is a rectangle in the front")
		}
		least := book.Shell.Wall + 2*book.Shell.Partition
		if unit.Depth <= least {
			return errors.New("an opening needs a room behind it")
		}
	}
	for _, name := range names {
		if _, known := book.Materials[name]; !known {
			return fmt.Errorf("no material %q for the shell", name)
		}
	}
	return nil
}

// checkLists is nil if a unit's lights, scatters, props and sign are in
// order.
func (book retailBook) checkLists(unit retailUnit) error {
	for _, one := range unit.Lights {
		if len(one.At) != retailPointNumbers || !(one.Heat > 0 &&
			one.Luminance > 0) || retailLevel(one.From) < 0 {
			return errors.New("a light has a place, a heat, a luminance " +
				"and a level")
		}
	}
	if len(unit.Scatter) > retailMostStreams ||
		len(unit.Props) > retailMostStreams {
		return fmt.Errorf("no more than %d scatters or props",
			retailMostStreams)
	}
	for _, group := range unit.Scatter {
		if err := book.checkScatter(group); err != nil {
			return err
		}
	}
	for _, use := range unit.Props {
		_, known := book.Props[use.Prop]
		if !known || len(use.X) != retailRangeNumbers ||
			len(use.Z) != retailRangeNumbers || retailLevel(use.From) < 0 ||
			use.Chance < 0 || use.Chance > 1 {
			return fmt.Errorf("prop %q is unknown or ill drawn", use.Prop)
		}
	}
	if unit.Sign != nil && len(unit.Sign) != retailRectNumbers {
		return errors.New("a sign slot is a rectangle")
	}
	return nil
}

// checkScatter is nil if a group of stickers has a region, a size and
// looks, all there.
func (book retailBook) checkScatter(group retailScatter) error {
	if len(group.Region) != retailRectNumbers ||
		len(group.Size) != retailRangeNumbers || group.Count < 0 ||
		len(group.Materials) == 0 || retailLevel(group.From) < 0 {
		return fmt.Errorf("scatter %q is ill drawn", group.Says)
	}
	for _, name := range group.Materials {
		if _, known := book.Materials[name]; !known {
			return fmt.Errorf("scatter %q has no material %q", group.Says, name)
		}
	}
	return nil
}

// size is a unit's width and its height: its bays, and a storey.
func (unit retailUnit) size() (float64, float64) {
	return float64(unit.Bays) * cityValue("bay-pitch"), cityValue("storey-max")
}

// holds is nil if every step of a part lies in the unit's width and
// storey, and in front of its back wall.
func (unit retailUnit) holds(part retailPart) error {
	wide, tall := unit.size()
	for _, low := range part.corners() {
		if low.X < -retailFit || low.X > wide+retailFit || low.Y < -retailFit ||
			low.Y > tall+retailFit || low.Z < -unit.Depth-retailFit {
			return fmt.Errorf("part %q stands outside its unit", part.Says)
		}
	}
	return nil
}
