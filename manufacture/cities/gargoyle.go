package cities

import (
	"fmt"

	"github.com/janearc/slayer/maths"
)

// gargoyleCulture is the culture a gargoyle's corbel and cornice are drawn
// from.
const gargoyleCulture = "gargoyle"

// GargoyleKindPrefix begins the name of every gargoyle kind in the
// manufactory: the prefix, the creature it is carved as, and the stone it
// is carved from, joined by hyphens.
const GargoyleKindPrefix = "gargoyle"

// GargoyleKind is the name of the manufactory's kind for a gargoyle of a
// creature and a stone, such as gargoyle-orca-granite. The creature is the
// name of a creature option in the culture's data, and the stone the name
// of a stone option.
func GargoyleKind(creature, stone string) string {
	return fmt.Sprintf("%s-%s-%s", GargoyleKindPrefix, creature, stone)
}

// GargoyleBlock is the stone a gargoyle is carved from the wall out of: a
// corbel, a stone bracket that sticks out of a wall in steps, drawn as a
// design, and the sizes the creature on it is posed by. Its frame has the
// wall's face in the plane z is nought, the wall on the side of negative z,
// and the top of the slab, which the creature crouches on, at y is nought.
type GargoyleBlock struct {
	Design Design
	// Width is the corbel's width along the wall, Proud how far its slab
	// stands out of the wall, and Slab how thick the slab is.
	Width, Proud, Slab float64
}

// GargoyleStones are the names of the stones a gargoyle may be of, in the
// order the data writes them.
func GargoyleStones() ([]string, error) {
	return gargoyleNames("stone")
}

// GargoyleCreatures are the names of the creatures a gargoyle may be
// carved as, in the order the data writes them. Each is the name of a
// creature the manufactory can carve.
func GargoyleCreatures() ([]string, error) {
	return gargoyleNames("creature")
}

// gargoyleNames are the names of the options of an element of the
// gargoyle culture.
func gargoyleNames(element string) ([]string, error) {
	drawing, err := newDrawer(gargoyleCulture, 0)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, one := range drawing.options(element) {
		names = append(names, one.Name)
	}
	return names, drawing.trouble
}

// stoneOf is the stone option of a name: a gargoyle's stone is chosen by
// the kind that is asked for, not drawn, and a name that is not there is
// refused, naming the stones that are. An empty name is the district's
// draw, so a cornice that names no stone is cut from whichever the seed
// gives it.
func (drawing *drawer) stoneOf(name string) (option, error) {
	stones := drawing.options("stone")
	if name == "" {
		return drawing.pick("stone", stones, Place{}), drawing.trouble
	}
	for _, one := range stones {
		if one.Name == name {
			return one, drawing.trouble
		}
	}
	return option{}, fmt.Errorf("cities: no stone named %q for a gargoyle, "+
		"only %v", name, gargoyleOptionNames(stones))
}

// gargoyleOptionNames are the names of some options.
func gargoyleOptionNames(from []option) []string {
	names := make([]string, len(from))
	for index, one := range from {
		names[index] = one.Name
	}
	return names
}

// Corbel is the corbel a gargoyle crouches on, in the stone of a name: a
// slab standing out of the wall, and under it steps that each stand out
// less than the one above, down to the wall. All of it is one stone, so a
// creature carved on it reads as cut from one block.
func Corbel(seed Seed, stone string) (GargoyleBlock, error) {
	drawing, err := newDrawer(gargoyleCulture, seed)
	if err != nil {
		return GargoyleBlock{}, err
	}
	chosen, err := drawing.stoneOf(stone)
	if err != nil {
		return GargoyleBlock{}, err
	}
	look := paint("corbel", chosen)
	width, proud := drawing.fixed("corbel-width"),
		drawing.fixed("corbel-proud")
	slab, rise := drawing.fixed("corbel-slab"),
		drawing.fixed("corbel-step-height")
	steps := drawing.count("corbel-steps", Place{})
	across := -width / half
	parts := []Placed{put("corbel slab", Box{width, slab, proud}, look,
		maths.V(across, -slab, 0))}
	for step := 1; step <= steps; step++ {
		out := proud * (1 - float64(step)/float64(steps+1))
		parts = append(parts, put("corbel step", Box{width, rise, out}, look,
			maths.V(across, -slab-float64(step)*rise, 0)))
	}
	if drawing.trouble != nil {
		return GargoyleBlock{}, drawing.trouble
	}
	return GargoyleBlock{Design: Design{Name: "corbel", Elements: parts},
		Width: width, Proud: proud, Slab: slab}, nil
}

// GargoyleCornice is a wall with a row of gargoyles under its eave, in the
// stone of a name, or in the stone the seed draws if the name is empty.
// The wall stands with its face in the plane z is nought, on the side of
// negative z, its foot at y nought and its middle at x nought. The
// gargoyles are the design's mounts: each a kind of the manufactory, a
// creature drawn for its place along the wall, standing on a corbel it
// brings, and the wall holds the rest of the creature.
func GargoyleCornice(seed Seed, stone string) (Design, error) {
	drawing, err := newDrawer(gargoyleCulture, seed)
	if err != nil {
		return Design{}, err
	}
	chosen, err := drawing.stoneOf(stone)
	if err != nil {
		return Design{}, err
	}
	at := Place{}
	count := drawing.count("gargoyle-count", at)
	pitch, margin := drawing.fixed("gargoyle-pitch"),
		drawing.fixed("end-margin")
	length := 2*margin + float64(count)*pitch
	height, thick := drawing.fixed("wall-height"),
		drawing.fixed("wall-thickness")
	course, mould := drawing.fixed("course-height"),
		drawing.fixed("mould-height")
	look := paint("wall", chosen)
	left := -length / half
	parts := []Placed{
		put("wall", Box{length, height, thick}, look, maths.V(left, 0, -thick)),
		put("cornice course", Box{length, course,
			drawing.fixed("course-proud")}, look,
			maths.V(left, height-course, 0)),
		put("cornice moulding", Box{length, mould,
			drawing.fixed("mould-proud")}, look,
			maths.V(left, height-course-mould, 0)),
	}
	standing := height - course - drawing.fixed("gargoyle-drop")
	var mounts []Mount
	for index := range count {
		one := drawing.pick("creature", drawing.options("creature"),
			Place{Bay: index})
		along := left + margin + (float64(index)+1/float64(half))*pitch
		mounts = append(mounts, Mount{
			Kind:  GargoyleKind(one.Name, chosen.Name),
			Place: standingAt(maths.V(along, standing, 0))})
	}
	if drawing.trouble != nil {
		return Design{}, drawing.trouble
	}
	return Design{Name: "gargoyle cornice", Elements: parts,
		Mounts: mounts}, nil
}
