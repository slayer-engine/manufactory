package assess

import "github.com/slayer-engine/scrith/maths"

// LookPart is the Value of a subject's part for the checks that look at a
// model from outside without a picture. A part is faces, with or without
// normals, or solids known by their distance.
type LookPart struct {
	Faces   [][3]maths.Vec
	Normals [][3]maths.Vec
	Fields  []Field
	// Finish is the name of its finish, as its recipe has it.
	Finish string
	// Glossy says the part is polished paint, in which a dent shows.
	Glossy bool
	// Mark says the part is laid flat on another to be read or to draw a
	// line: a letter, a badge, a shut line.
	Mark bool
	// Whole says the part is meant to be in one piece.
	Whole bool
	// Clear is glass: what is behind it is seen.
	Clear bool
	// Bright is how light the part's colour is, 0 black to 1 white.
	Bright float64
	// Tint is what part of its colour is red, green and blue.
	Tint maths.Vec
	// Wide is how wide its line is, in metres, when it is drawn as one.
	Wide float64
	// Lines are the named lines its skin runs through, if it has them.
	Lines []SkinLine
	// Deck is the skin a body is given by them, from the middle of the top out
	// to its widest: one row at each place along.
	Deck [][]maths.Vec
	// Keel is the same from the middle of the belly out to its widest.
	Keel [][]maths.Vec
}

// SkinLine is a named line along a skin and its points, as its recipe has
// them, so that a finding can say which number to change.
type SkinLine struct {
	Name   string
	Edge   bool // the recipe asks for a corner here, with no radius
	Points []maths.Vec
}
