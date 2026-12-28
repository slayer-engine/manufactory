package manufacture

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// A profile gives an engine its deck, rails, crankcase walls and cam cover
// as flat plates with air between them. A long block names a bank and its
// head, and is cast round those plates: one wall from the pan rail to the
// cam cover on each side, covered ends, and what a casting carries.

// mechanismBlock is one bank's long block.
type mechanismBlock struct {
	// Bank holds deck-rail-2 and crankcase-wall-2; Head holds
	// deck-casting and cam-cover, in the same frame.
	Bank string `yaml:"bank"`
	Head string `yaml:"head"`
	// Bearings is the path the main bearings start with.
	Bearings string `yaml:"bearings"`
	// Caps gives the bearings their caps, once an engine.
	Caps bool `yaml:"caps,omitempty"`
}

// blockMeasure is a bank as its plates give it, in the bank's own frame:
// the crank at the origin, y up the bore and z along the engine.
type blockMeasure struct {
	wallX, wall   float64 // the crankcase wall's middle and thickness
	railX, railW  float64 // the deck rail's middle and width
	railY, deck   float64 // where the rail starts and the block ends
	headX         float64 // half the head's width
	coverX        float64 // half the cam cover's width
	coverY, roofY float64 // where the cam cover starts and ends
	length, along float64 // the block's length and its middle
	bearings      []float64
	frames        []mechanismFrame
}

// partAt is the part of a path, among those built.
func partAt(parts []mechanismPart, name string) (mechanismPart, error) {
	for _, part := range parts {
		if part.path == name {
			return part, nil
		}
	}
	return mechanismPart{}, fmt.Errorf("long block: no part %q", name)
}

// local is where a part stands in the group that holds it.
func (part mechanismPart) local() maths.Vec {
	return part.frames[len(part.frames)-1].trans.Origin
}

// measure reads a bank's plates.
func (block mechanismBlock) measure(
	parts []mechanismPart) (blockMeasure, error) {
	var found [4]mechanismPart
	for i, name := range []string{block.Bank + "/crankcase-wall-2",
		block.Bank + "/deck-rail-2", block.Head + "/deck-casting",
		block.Head + "/cam-cover"} {
		part, err := partAt(parts, name)
		if err != nil {
			return blockMeasure{}, err
		}
		found[i] = part
	}
	wall, rail, deck, cover := found[0], found[1], found[2], found[3]
	const half = .5
	out := blockMeasure{
		wallX: wall.local().X, wall: wall.solid.Size[0],
		railX: rail.local().X, railW: rail.solid.Size[0],
		railY: rail.local().Y - rail.solid.Size[1]*half,
		deck:  rail.local().Y + rail.solid.Size[1]*half,
		headX: deck.solid.Size[0] * half, coverX: cover.solid.Size[0] * half,
		coverY: cover.local().Y - cover.solid.Size[1]*half,
		roofY:  cover.local().Y + cover.solid.Size[1]*half,
		length: deck.solid.Size[2], along: deck.local().Z,
		frames: wall.frames[:len(wall.frames)-1],
	}
	out.bearings = bearingsAlong(parts, block.Bearings)
	if len(out.bearings) < 2 {
		return out, fmt.Errorf("long block: no bearings %q", block.Bearings)
	}
	return out, nil
}

// bearingsAlong is how far along the engine each main bearing stands.
func bearingsAlong(parts []mechanismPart, name string) []float64 {
	var along []float64
	for _, part := range parts {
		if part.solid.Kind == "ring" && len(part.path) > len(name) &&
			part.path[:len(name)] == name {
			along = append(along, part.assembled().Origin.Z)
		}
	}
	return along
}

// castBlocks adds each long block's castings to the parts built.
func castBlocks(blocks []mechanismBlock,
	parts []mechanismPart) ([]mechanismPart, error) {
	for _, block := range blocks {
		of, err := block.measure(parts)
		if err != nil {
			return nil, err
		}
		cast := blockCast{of: of, path: block.Bank + "/long-block/"}
		cast.walls()
		cast.ends()
		cast.sides()
		cast.crown()
		if block.Caps {
			cast.caps()
		}
		for _, part := range cast.parts {
			if err := part.solid.validate(); err != nil {
				return nil, fmt.Errorf("%s: %w", part.path, err)
			}
		}
		parts = append(parts, cast.parts...)
	}
	return parts, nil
}
