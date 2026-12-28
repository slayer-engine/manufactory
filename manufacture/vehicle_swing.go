package manufacture

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// vehicleSwing is how a mount moves: every frame and joint between it and
// the vehicle, itself first. It is a thing.Motion that says how far what
// hangs on the mount has been carried from where it was at nought, so that a
// part is placed as any other is and then only has to follow it.
type vehicleSwing struct {
	name  string
	links []swingLink
	home  maths.Subspace // the way back from where the mount was at nought
}

// swingLink is one mount of the line: where it sits on the next, and how it
// moves there.
type swingLink struct {
	name   string
	frame  maths.Subspace
	joined bool
	axes   [2]maths.Vec // by jointWay
	paths  [2]jointPath
}

// moved is the joint at a turn, in degrees, and a slide, in metres.
func (link swingLink) moved(turn, slide float64) maths.Subspace {
	return maths.NewSubspace(link.axes[jointSlides].Scale(slide),
		maths.Rotation(link.axes[jointTurns], turn*maths.Degree), 1)
}

// at is the link's place on the next at a time.
func (link swingLink) at(seconds float64) maths.Subspace {
	if !link.joined {
		return link.frame
	}
	return link.moved(link.paths[jointTurns].at(seconds),
		link.paths[jointSlides].at(seconds)).Within(link.frame)
}

// still is whether the link never moves.
func (link swingLink) still() bool {
	for _, path := range link.paths {
		if least, most := path.span(); least != most {
			return false
		}
	}
	return true
}

// frame is where the mount is on the vehicle at a time.
func (swing *vehicleSwing) frame(seconds float64) maths.Subspace {
	place := swing.links[0].at(seconds)
	for _, link := range swing.links[1:] {
		place = place.Within(link.at(seconds))
	}
	return place
}

// At is how far the mount has carried what hangs on it, at a time, from
// where it was at nought.
func (swing *vehicleSwing) At(at time.Duration) maths.Subspace {
	return swing.home.Within(swing.frame(at.Seconds()))
}

// onward is the swing of a place that sits on the mount without moving on
// it, or nil where the mount does not move.
func (swing *vehicleSwing) onward(place maths.Subspace) *vehicleSwing {
	if swing == nil {
		return nil
	}
	links := append([]swingLink{{name: swing.name, frame: place}},
		swing.links...)
	made := &vehicleSwing{name: swing.name, links: links}
	made.home = inverseFrame(made.frame(0))
	return made
}

// still is whether nothing in the line ever moves.
func (swing *vehicleSwing) still() bool {
	for _, link := range swing.links {
		if !link.still() {
			return false
		}
	}
	return true
}

// swept holds a box of the mount's own space through all the clip does, as a
// box of the vehicle's. It may be too large and is never too small.
func (swing *vehicleSwing) swept(box maths.Box) maths.Box {
	fixed := maths.Local() // what is gone through since the last moving joint
	for _, link := range swing.links {
		if link.still() {
			fixed = fixed.Within(link.at(0))
			continue
		}
		box = link.swept(transformed(box, fixed))
		fixed = link.frame
	}
	return transformed(box, fixed)
}

// sweptStep is the most that a box is turned between two places it is
// asked for as it is swept, in degrees.
const sweptStep = 5

// swept holds a box as the link's joint moves it, about the joint.
func (link swingLink) swept(box maths.Box) maths.Box {
	least, most := link.paths[jointTurns].span()
	steps := int(math.Ceil((most-least)/sweptStep)) + 1
	step := (most - least) / float64(steps)
	made := transformed(box, link.moved(least, 0))
	for i := range steps {
		made = enclosing(made,
			transformed(box, link.moved(least+step*float64(i+1), 0)))
	}
	far := 0.0
	for _, corner := range mechanismBoxCorners(box) {
		far = max(far, corner.Len())
	}
	// between two places a corner stands out of the line that joins them
	proud := far * (1 - math.Cos(step/2*maths.Degree))
	out := maths.V(proud, proud, proud)
	made = maths.NewBox(made.Min.Sub(out), made.Max.Add(out))
	from, to := link.paths[jointSlides].span()
	return enclosing(transformed(made, link.moved(0, from)),
		transformed(made, link.moved(0, to)))
}

// inverseFrame is the way back from a frame that is not scaled.
func inverseFrame(frame maths.Subspace) maths.Subspace {
	back := maths.Orientation{X: frame.Orientation.In(maths.XAxis),
		Y: frame.Orientation.In(maths.YAxis),
		Z: frame.Orientation.In(maths.ZAxis)}
	return maths.NewSubspace(back.Out(frame.Origin).Neg(), back, 1)
}

// mirroredFrame is a frame seen in a mirror, port for starboard.
func mirroredFrame(frame maths.Subspace) maths.Subspace {
	flip := func(p maths.Vec) maths.Vec { return maths.V(-p.X, p.Y, p.Z) }
	axes := frame.Orientation
	return maths.NewSubspace(flip(frame.Origin), maths.Orientation{
		X: flip(axes.Out(maths.XAxis)).Neg(), Y: flip(axes.Out(maths.YAxis)),
		Z: flip(axes.Out(maths.ZAxis))}, 1)
}

// carry makes the pieces of each part that hangs on a moving mount follow it.
// first is where each part's pieces begin.
func (row vehicleProfile) carry(pieces []thing.Thing, first []int) {
	for index, item := range row.parts {
		if item.moves == nil {
			continue
		}
		last := len(pieces)
		if index+1 < len(first) {
			last = first[index+1]
		}
		for i := first[index]; i < last; i++ {
			pieces[i].Motion = thing.WithinMotion(pieces[i].Motion, item.moves)
		}
	}
}

// carrierNear is how near a port twin is to its starboard one's mirror, in
// metres and as a share of a turn, to be it.
const carrierNear = 1e-9

// carrier is what a part laid on another goes with: the other's motion on
// that side, and how far a port twin stands from where a mirror would put
// it, or nil where it stands there.
func (row *vehicleProfile) carrier(name string, hand float64) (
	*maths.Subspace, *vehicleSwing) {
	var board, port *vehiclePart
	for i := range row.parts {
		item := &row.parts[i]
		if item.spec.Name != name {
			continue
		}
		if item.hand < 0 && port == nil {
			port = item
		} else if item.hand > 0 && board == nil {
			board = item
		}
	}
	switch {
	case board == nil: // a body laid on the port side alone
		return nil, port.moves
	case hand > 0 || port == nil:
		return nil, board.moves
	}
	shift := inverseFrame(mirroredFrame(board.frame)).Within(port.frame)
	if shift.Origin.Len() < carrierNear &&
		shift.Orientation.X.Near(maths.XAxis, carrierNear) &&
		shift.Orientation.Y.Near(maths.YAxis, carrierNear) {
		return nil, port.moves
	}
	return &shift, port.moves
}

// ride sets a part that is laid on another to go with it, and gives the box
// that holds it as it does.
func (row *vehicleProfile) ride(item *vehiclePart, name string,
	box maths.Box) maths.Box {
	shift, moves := row.carrier(name, item.hand)
	if shift != nil {
		item.frame = item.frame.Within(*shift)
		box = transformed(box, *shift)
	}
	item.moves = moves
	if moves != nil {
		box = moves.swept(transformed(box, moves.home))
	}
	return box
}
