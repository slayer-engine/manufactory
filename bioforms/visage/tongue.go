package visage

import (
	"github.com/slayer-engine/scrith/maths"
)

// reach is where the tip of a tongue is brought to: the places that what a face
// does asks for, each by how much, and how much that is in all.
type reach struct {
	to   maths.Vec
	much float64
}

// add asks for a place as well, if there is one.
func (all *reach) add(to *place, much float64) {
	if to != nil {
		all.to = all.to.Add(to.vec().Scale(much))
		all.much += much
	}
}

// tongued is the way a place of the tongue goes, over how it lies when it does
// nothing. Its root stays, and its tip goes where it is asked to on the skull,
// however far the jaw has dropped, for it is the teeth and the roof of the mouth
// that a tongue makes its sounds against.
func (head *Head) tongued(all []slice, lies func(maths.Vec) maths.Vec) func(maths.Vec) maths.Vec {
	if head.tongue.much == 0 {
		return lies
	}
	root, tip := all[0].At.vec(), all[len(all)-1].At.vec()
	asked := head.tongue.to.Scale(1 / head.tongue.much).Add(head.still.goneAt("gum-top"))
	way := asked.Sub(lies(tip)).Scale(min(1, head.tongue.much))
	return func(at maths.Vec) maths.Vec {
		along := max(0, min(1, (at.Z-root.Z)/(tip.Z-root.Z)))
		return lies(at).Add(way.Scale(along * along))
	}
}
