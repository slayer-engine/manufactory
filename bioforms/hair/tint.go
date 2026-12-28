package hair

import (
	"fmt"

	"github.com/slayer-engine/scrith/scene/thing"
)

// Tint says which of its layer's Tones a strand has, from its root out: Root
// as far as the share Grown of its length, End from the share Dipped, and
// Length between. A Dipped of nought has no end of its own, and the zero value
// is the first tone all along.
type Tint struct {
	Root, Length, End int
	Grown, Dipped     float64
}

// at is the tone at a share of the strand's length.
func (tint Tint) at(share float64) int {
	switch {
	case share < tint.Grown:
		return tint.Root
	case tint.Dipped > 0 && share >= tint.Dipped:
		return tint.End
	}
	return tint.Length
}

// checkTones refuses a layer whose tones cannot be split along a strand.
func (layer Layer) checkTones() error {
	for i, tone := range layer.Tones {
		if tone == nil {
			return fmt.Errorf("tone %d has no material", i)
		}
		if tone.Fibre != nil {
			return fmt.Errorf("tone %d scatters as a whole fibre, "+
				"and a strand of tones is cut in pieces", i)
		}
	}
	return nil
}

// checkTint refuses a strand that asks for a tone its layer has not got.
func (layer Layer) checkTint(tint Tint) error {
	for _, tone := range [...]int{tint.Root, tint.Length, tint.End} {
		if tone != 0 && (tone < 0 || tone >= len(layer.Tones)) {
			return fmt.Errorf("no tone %d among %d", tone, len(layer.Tones))
		}
	}
	if !fraction(tint.Grown) || !fraction(tint.Dipped) {
		return fmt.Errorf("a tint changes at a share of the strand")
	}
	return nil
}

// materials are what the layer's strands are made of: its tones, or none when
// it has one material throughout.
func (layer Layer) materials() []thing.Material {
	var made []thing.Material
	for _, tone := range layer.Tones {
		made = append(made, *tone)
	}
	return made
}

// tinted notes the tone of each face of the strand added last. A shaft has a
// row of faces at either end and two rows to every segment between.
func (cloth *fibres) tinted(tint Tint, steps, sides int) {
	for step := range steps {
		count := 2 * sides
		if step == 0 || step == steps-1 {
			count = sides
		}
		tone := tint.at((float64(step) + .5) / float64(steps))
		for range count {
			cloth.tones = append(cloth.tones, tone)
		}
	}
}

// ofTone is the part of the cloth that has one tone, with the points that part
// needs and no others.
func (cloth fibres) ofTone(tone int) fibres {
	var made fibres
	moved := make([]int, len(cloth.points)) // one past the new number
	for i, face := range cloth.faces {
		if cloth.tones[i] != tone {
			continue
		}
		for corner, point := range face {
			if moved[point] == 0 {
				made.points = append(made.points, cloth.points[point])
				made.paint = append(made.paint, cloth.paint[point])
				made.normals = append(made.normals, cloth.normals[point])
				moved[point] = len(made.points)
			}
			face[corner] = moved[point] - 1
		}
		made.faces = append(made.faces, face)
	}
	return made
}
