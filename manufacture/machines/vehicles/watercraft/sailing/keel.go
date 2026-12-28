package sailing

import (
	"fmt"
	"math"
)

// A long keel grows out of the hull: from a little aft of where the waterline
// begins its foot falls away in one easy step to its full depth, runs nearly
// level, and ends at a post that rakes up to the hull. The rudder hangs on the
// post and is no part of this.

// keelLines are where a hull's keel is, in metres.
type keelLines struct {
	KeelShape
	none       bool
	from, full float64 // where it begins to grow, and where it is grown
	heel, head float64 // the foot and the top of the post
	draft      float64 // how deep the foot is set, so that the draft is right
	slope      float64 // how steeply the post rises
	thick      float64 // half its thickness
	post       float64 // half the post's
}

// The roundings of a keel, shares of the waterline or the draft.
const (
	heelRound   = .055 // of the draft: the corners along the foot
	headRound   = .045 // of the draft: where the post goes into the hull
	rootSoft    = .12  // of the draft: how deep it is before it is a keel
	thickReach  = .30  // of the waterline: from the post to its thickest
	fewestSpans = 24   // places looked at along its foot, to find the lowest
)

// keelNone is the class's word for a hull with no keel of her own.
const keelNone = "none"

// keelOf sets out a hull's keel from her class's shares.
func keelOf(hull *Hull) keelLines {
	shape, water := hull.class.Shape.Keel, hull.Of(Waterline)
	place := func(share float64) float64 { return hull.fore + share*water }
	return keelLines{KeelShape: shape, none: hull.class.Keel == keelNone,
		from: place(shape.From), full: place(shape.Full),
		heel: place(shape.Heel), head: place(shape.Head),
		draft: hull.Of(Draft), thick: shape.Thick * hull.Of(Beam),
		post: shape.Post * hull.Of(Beam)}
}

// settle runs the post up to the hull as it now is, and sets the foot so that
// the lowest of her is the draft.
func (keel *keelLines) settle(hull *Hull) {
	if keel.none {
		return
	}
	keel.draft = hull.Of(Draft)
	for range heelTries {
		keel.slope = (keel.draft + hull.Bottom(keel.head)) /
			(keel.head - keel.heel)
		lowest := 0.0
		for i := range fewestSpans + 1 {
			along := mixed(keel.full, keel.heel,
				float64(i)/fewestSpans)
			lowest = min(lowest, hull.Keel(along))
		}
		keel.draft += hull.Of(Draft) + lowest
	}
}

// under is how far the keel's foot is below the hull.
func (keel *keelLines) under(hull *Hull, along float64) float64 {
	if keel.none || along <= keel.from {
		return 0
	}
	bottom := hull.Bottom(along)
	level := keel.draft - keel.Drag*(keel.heel-along)
	grown := eased((along - keel.from) / (keel.full - keel.from))
	foot := bottom - (bottom+level)*grown
	// a hull deep forward, as under a plumb bow, would rise again before the
	// keel had grown: there the foot runs straight from the one to the other
	share := (along - hull.deepest) / (keel.full - hull.deepest)
	if share > 0 && share < 1 {
		const fades = 5 // it is wholly there a fifth of the way in from each end
		round := eased(fades*share) * eased(fades*(1-share))
		foot -= over(foot-mixed(-hull.Depth, -level, share),
			heelRound*keel.draft*round+nearly)
	}
	foot += over(keel.rise(along)-foot, heelRound*keel.draft)
	return over(bottom-foot, headRound*keel.draft)
}

// rise is how high the after face of the post is.
func (keel *keelLines) rise(along float64) float64 {
	return (along-keel.heel)*keel.slope - keel.draft
}

// Post is the line the rudder turns on, from its foot to where it goes into the
// hull: along and up. It is nothing where there is no keel to hang it on.
func (hull *Hull) Post() (foot, head [2]float64, hung bool) {
	keel := hull.keel
	return [2]float64{keel.heel, -keel.draft},
		[2]float64{keel.head, hull.Bottom(keel.head)}, !keel.none
}

// Rudder is how wide the blade on the post is at its foot, its middle and its
// head, and how thick the post is, in metres.
func (hull *Hull) Rudder() (wide [3]float64, thick float64) {
	for i, share := range hull.keel.KeelShape.Rudder {
		wide[i] = share * hull.Of(Draft)
	}
	return wide, 2 * hull.keel.post
}

// Place is where a thing of her class's stands on her deck: along her, and out.
// It refuses a thing there is no place for.
func (hull *Hull) Place(name string) (along, out float64, err error) {
	place, known := hull.class.Places[name]
	if !known {
		return 0, 0, fmt.Errorf("sailing: a %s has no place for a %q; it has %s",
			hull.name, name, words(hull.class.Places))
	}
	along = mixed(hull.bow, hull.stern, place[0])
	return along, place[1] * hull.Deck(along), nil
}

// thickness is half the keel's thickness at a place on it, and nought at its
// foot. It is thickest ahead of the middle, thins to the post, thins downward,
// and is round underneath.
func (keel *keelLines) thickness(along, up, bottom, foot float64) float64 {
	deep := bottom - foot
	if deep <= 0 {
		return 0
	}
	ahead := keel.heel + (up+keel.draft)/keel.slope - along
	left := 1 - min(max(ahead/(thickReach*(keel.head-keel.from)), 0), 1)
	half := mixed(keel.post, keel.thick, 1-left*left*left)
	half *= mixed(1, keel.Foot, min(max((bottom-up)/keel.draft, 0), 1))
	half *= deep / (deep + rootSoft*keel.draft)
	round := min(half*2, deep/2)
	left = 1 - min(max((up-foot)/round, 0), 1)
	return half * math.Sqrt(max(0, 1-left*left))
}
