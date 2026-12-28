package manufacture

import (
	"fmt"
	"slices"

	massess "github.com/slayer-engine/manufactory/assess"
	"github.com/slayer-engine/scrith/maths"
)

// sailRound is how many places are kept along each edge of a sail, for
// assess to know its edge by.
const sailRound = 60

// clothed is what assess asks of a sail: the line round its edge, and how
// full a spinnaker is. A part that is no sail has none.
func (item vehiclePart) clothed() (*massess.ClothPart, error) {
	sail := item.spec.Sail
	if sail == nil {
		return nil, nil
	}
	if sail.Flown != nil {
		made, err := sail.flies()
		if err != nil {
			return nil, err
		}
		level := func(float64) float64 { return 0 }
		return &massess.ClothPart{Flown: sail.Flown.Sort,
			Full: made.sort.full, Edge: item.hemmed(made, level)}, nil
	}
	made, err := sail.shape()
	if err != nil {
		return nil, err
	}
	return &massess.ClothPart{Edge: item.hemmed(made, made.foot)}, nil
}

// hemmed is the line round a sail, where it stands: up the luff, along the
// head, down the leech and back along the foot.
func (item vehiclePart) hemmed(sheet sailSheet,
	foot func(s float64) float64) []maths.Vec {
	var edge []maths.Vec
	add := func(s, v float64) {
		edge = append(edge, item.frame.Out(sheet.at(s, v)))
	}
	sides := []func(share float64){
		func(share float64) { add(0, share) },
		func(share float64) { add(share, 1) },
		func(share float64) { add(1, 1-share) },
		func(share float64) { add(1-share, foot(1-share)) },
	}
	for _, side := range sides {
		for i := range sailRound + 1 {
			side(float64(i) / sailRound)
		}
	}
	return edge
}

// sailNotes says of each spinnaker what it worked out for itself.
func sailNotes(row Kind) ([]string, error) {
	profile, err := vehicleProfileOf(row)
	if err != nil {
		return nil, nil // made in code, with no parts to name
	}
	notes := slices.Clone(profile.notes)
	for _, item := range profile.parts {
		if item.spec.Sail == nil || item.spec.Sail.Flown == nil {
			continue
		}
		made, err := item.spec.Sail.flies()
		if err != nil {
			return nil, fmt.Errorf("part %q: %w", item.spec.Name, err)
		}
		notes = append(notes, fmt.Sprintf("%s: a %s", item.spec.Name,
			made.chosen()))
	}
	return notes, nil
}
