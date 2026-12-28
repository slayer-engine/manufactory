package visage

import (
	"github.com/slayer-engine/scrith/maths"
)

// Landmarks are the places of a face that a photograph shows, by name, for
// whoever fits a head to one: those of the sides begin with left- or right-,
// the head's own. They are where the finished skin is, in millimetres.
func Landmarks(who Person, face Expression) (map[string]maths.Vec, error) {
	head, err := New(who)
	if err != nil {
		return nil, err
	}
	if head, err = head.Express(face); err != nil {
		return nil, err
	}
	return head.Landmarks(), nil
}

// The landmarks that are a handle's own place.
var (
	middleMarks = map[string]string{"nose-root": "root", "nose-tip": "tip",
		"nose-base": "nose-base", "lip-top": "bow", "lip-bottom": "lower-edge",
		"chin-front": "chin-front", "chin-low": "chin-low",
		"glasses-nose": "bridge"}
	sideMarks = map[string]string{"brow-inner": "brow-head",
		"brow-peak": "brow-peak", "brow-outer": "brow-tail",
		"nostril": "nostril-front", "wing": "wing", "mouth-corner": "corner",
		"cheekbone": "cheekbone", "jaw-corner": "jaw-corner",
		"ear-front": "ear-root-front", "glasses-ear": "ear-root-top"}
)

// Landmarks are the head's own, as its face is now.
func (head *Head) Landmarks() map[string]maths.Vec {
	shaper := head.book.shaper
	places := shaper.probe.At(head.net)
	made := map[string]maths.Vec{}
	for name, handle := range middleMarks {
		made[name] = places[2*shaper.number[handle]+left]
	}
	made["lip-line"] = mixed(places[2*shaper.number["line-top"]],
		places[2*shaper.number["line-low"]], .5)
	made["teeth-line"] = head.still.goneAt("gum-top").Add(teethLine)
	for side, before := range [2]string{"left-", "right-"} {
		for name, handle := range sideMarks {
			made[before+name] = places[2*shaper.number[handle]+side]
		}
		head.eyeMarks(made, before, side)
		head.earMarks(made, before, side, places[2*len(shaper.handles):])
	}
	return made
}

// teethLine is the edge of the usual upper teeth at the front.
var teethLine = maths.V(0, -68.6, 29.4)

// eyeMarks are the marks of one eye.
func (head *Head) eyeMarks(made map[string]maths.Vec, before string, side int) {
	ball, eye := head.Eyes()[side], head.eyes[side]
	count := len(eye.Margin)
	edge := func(index int) maths.Vec {
		at := eye.outer(index)
		if side == right {
			at = flipped(at)
		}
		return ball.Middle.Add(at)
	}
	// the lids' middles are where they stand farthest apart at rest
	top, low, rest := 0, 0, head.still.eyes[side].Margin
	for i, at := range rest {
		if at[1] > rest[top][1] {
			top = i
		}
		if at[1] < rest[low][1] {
			low = i
		}
	}
	made[before+"eye-centre"] = ball.Middle
	made[before+"pupil"] = ball.Middle.Add(ball.Looks.Scale(ball.Radius +
		ball.Bulge))
	made[before+"outer-corner"] = edge(0)
	made[before+"inner-corner"] = edge(count / 2)
	made[before+"upper-lid"] = edge(top)
	made[before+"lower-lid"] = edge(low)
}

// earMarks are the highest and the lowest place of one ear.
func (head *Head) earMarks(made map[string]maths.Vec, before string, side int,
	places []maths.Vec,
) {
	top, low := before+"ear-top", before+"ear-lobe"
	for i, one := range head.book.shaper.driven {
		if one.feature != "ear" || one.side != side {
			continue
		}
		if at, known := made[top]; !known || places[i].Y > at.Y {
			made[top] = places[i]
		}
		if at, known := made[low]; !known || places[i].Y < at.Y {
			made[low] = places[i]
		}
	}
}
