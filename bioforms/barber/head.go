package barber

import (
	"fmt"
	"math"
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Head is what somebody brings to the barber: an upright person at rest, X to
// their own left, Y up and Z ahead, in metres.
type Head struct {
	// Surface is all the skin the hair can touch, the shoulders with it.
	Surface hair.Surface
	// Ear says whether a face is on an ear, or in the groove behind it, where
	// no hair grows. The skin round about is the head's.
	Ear func(face int) bool
	// Edge is how far a place of the chart is inside the hairline, in metres,
	// and less than nought where no hair grows.
	Edge func(chart maths.Vec) float64
	// Eyes, Brow and Chin are how high the middles of the eyes, the peaks of
	// the brows and the bottom of the chin are.
	Eyes, Brow, Chin float64

	// found is what the barber has found out about it, the first time.
	found sync.Once
	at    marks
	block *block
	area  float64 // square metres of scalp
	wrong error
}

// find looks a head over once, however many cuts it gets.
func (head *Head) find() error {
	head.found.Do(func() {
		if head.at, head.wrong = head.marks(); head.wrong != nil {
			return
		}
		if head.block, head.wrong = newBlock(head, head.at); head.wrong != nil {
			return
		}
		head.area = head.scalp()
		if head.area == 0 {
			head.wrong = fmt.Errorf("no hair grows on this head")
		}
	})
	return head.wrong
}

// scalp is the area inside the hairline.
func (head *Head) scalp() float64 {
	surface, area := head.Surface, 0.0
	for i, face := range surface.Faces {
		if head.Ear(i) {
			continue
		}
		a, b, c := surface.Points[face[0]], surface.Points[face[1]], surface.Points[face[2]]
		if head.grows([3]maths.Vec{chartOf(surface, face[0]),
			chartOf(surface, face[1]), chartOf(surface, face[2])}) {
			area += b.Sub(a).Cross(c.Sub(a)).Len() / 2
		}
	}
	return area
}

// chartOf is where a point is on the chart, or where it is.
func chartOf(surface hair.Surface, point int) maths.Vec {
	if surface.Chart == nil {
		return surface.Points[point]
	}
	return surface.Chart[point]
}

// grows says whether hair may grow on a face, by its corners on the chart.
func (head *Head) grows(corners [3]maths.Vec) bool {
	for _, corner := range corners {
		if head.Edge(corner) > 0 {
			return true
		}
	}
	return false
}

// marks are where the barber finds things on a head, in metres.
type marks struct {
	// crown is the top of the head, middle the skull's middle, and whorl
	// where the hair turns round.
	crown, middle, whorl maths.Vec
	// up is from the eyes to the crown.
	up float64
	// tall is from the chin to the crown.
	tall float64
}

// Parts of a head, as shares of the way from the eyes up to the crown.
const (
	skullMiddle = .27
	// ridge is where the skull turns from the side to the top.
	ridge = .62
	// bump is the bone at the back, over the nape.
	bump = -.12
)

// marks finds a head's own.
func (head *Head) marks() (marks, error) {
	if len(head.Surface.Points) == 0 || head.Edge == nil || head.Ear == nil {
		return marks{}, fmt.Errorf("a head needs skin, a hairline, and its ears told")
	}
	crown := head.Surface.Points[0]
	for _, point := range head.Surface.Points {
		if point.Y > crown.Y {
			crown = point
		}
	}
	made := marks{crown: crown, up: crown.Y - head.Eyes, tall: crown.Y - head.Chin}
	if !(made.up > 0 && head.Brow > head.Eyes && head.Chin < head.Eyes) {
		return marks{}, fmt.Errorf("a head stands upright, its crown over its " +
			"brows, its brows over its eyes and its eyes over its chin")
	}
	made.middle = maths.V(0, head.Eyes+skullMiddle*made.up, crown.Z)
	made.whorl = crown.Add(maths.V(6*mm, 0, -32*mm))
	return made, nil
}

// spot is which part of the head a hair grows in. Each number is a share, from
// nought to one, and the parts go over into each other.
type spot struct {
	// high is over the ridge, rear behind the crown, behind and before are
	// behind the ears and in front of them, and low is under the bump.
	high, rear, behind, before, low float64
	// rim is how far it is in the band along the hairline that is left long
	// between the fringe and the locks.
	rim float64
	// fringe says whether it is cut with the fringe, and ends how far that has
	// gone over into what grows beside it.
	fringe bool
	ends   float64
	// front says whether it is in the two locks that frame the face.
	front bool
	// left is which side of the parting it is on.
	left bool
}

// over goes from nought to one about an edge, over so wide a stretch.
func over(value, edge, wide float64) float64 {
	return maths.Smooth(edge-wide/2, edge+wide/2, value)
}

// round is how far round the head a place is, from the front, in radians.
func (at marks) round(place maths.Vec) float64 {
	return math.Atan2(math.Abs(place.X-at.middle.X), place.Z-at.middle.Z)
}

// ahead is how far ahead of the whorl a place is, nought to one: where a
// parting, if there is one, has begun.
func (at marks) ahead(place maths.Vec) float64 {
	const begins, wide = .035, .04 // metres
	return over(place.Z, at.whorl.Z+begins, wide)
}

// spot is the part of the head a place is in, for a cut whose sections go over
// into each other in fade metres.
func (at marks) spot(place maths.Vec, inside, fade float64) spot {
	const (
		girth       = .075      // metres from the skull's middle to its side
		back, front = 1.95, 1.4 // radians round, either side of the ears
		frame       = .018      // metres inside the hairline
		// temples is how high the locks in front of the ears begin, as a
		// share of the way up from the eyes
		temples = .42
	)
	high := (place.Y - at.middle.Y + skullMiddle*at.up) / at.up
	round := at.round(place)
	return spot{
		high:   over(high, ridge, fade/at.up),
		rear:   1 - over(place.Z, at.crown.Z, fade),
		behind: over(round, back, fade/girth),
		before: (1 - over(round, front, fade/girth)) * (1 - over(high, temples, fade/at.up)),
		low:    1 - over(high, bump, fade/at.up),
		front:  inside < frame && round < front && high > 0,
	}
}

// inFringe says whether a hair is in the wedge a fringe is taken from: widest
// at the hairline, and so many metres inside it over the middle of the brow.
// Ends is how near it is to the wedge's edge, over the cut's fade: a fringe has
// no corners, for its last hairs are cut to go with what is beside them.
func (at marks) inFringe(cut Cut, one *root) (in bool, ends float64) {
	const ragged, grain = .12, 180 // a share, and to a metre
	const most = .55               // of the way from the middle to the edge
	place, fringe := one.site.Point, cut.Fringe
	if fringe == nil || place.Z < at.middle.Z || place.Y < at.middle.Y {
		return false, 0
	}
	wide := (place.X - at.middle.X) / (fringe.Wide * mm)
	reach := wide*wide + max(0, one.inside)/(fringe.Deep*mm)
	reach /= 1 + ragged*noise.Gradient(one.seed, grain*place.X,
		grain*place.Y, grain*place.Z)
	return reach < 1, maths.Smooth(1-min(most, cut.Fade/fringe.Deep), 1, reach)
}

// inRim is how far a place is in the band along the hairline that a cut leaves
// long, from the middle of the forehead to the front of the ear.
func (at marks) inRim(cut Cut, place maths.Vec, inside float64) float64 {
	const ear, wide = 1.45, .2 // radians round from the front
	if cut.Rim == 0 {
		return 0
	}
	return (1 - over(inside, cut.Rim*mm, cut.Fade*mm)) *
		(1 - over(at.round(place), ear, wide))
}

// temple is how near a place is to the temples, where a hairline goes back and
// its hair grows thin.
func (at marks) temple(place maths.Vec) float64 {
	const middle, half = .95, .35 // radians round from the front
	if place.Y < at.crown.Y-at.up {
		return 0
	}
	off := (at.round(place) - middle) / half
	return math.Exp(-off * off)
}

// in says whether a place is in a part of the head that a panel names.
func (one spot) in(where string) bool {
	const half = .5
	low := one.high < half
	switch where {
	case "fringe":
		return one.fringe
	case "front":
		return one.front
	case "left":
		return one.left
	case "right":
		return !one.left
	case "under":
		return low
	case "top":
		return !low && one.rear < half
	case "crown":
		return !low && one.rear >= half
	case "nape":
		return low && one.behind >= half && one.low >= half
	case "back":
		return low && one.behind >= half && one.low < half
	case "lock":
		return low && one.behind < half && one.before >= half
	}
	return low && one.behind < half && one.before < half // side
}

// long is the length the cut leaves here, in metres. Lengths go over into each
// other by their logarithms, as a fade does, so that a shaved side meets a long
// top in a slope and not in a step.
func (cut Cut) long(one spot) float64 {
	of := func(length float64) float64 {
		if length == 0 {
			length = uncut
		}
		return math.Log(length * mm)
	}
	all := cut.Lengths
	upper := mix(of(all.Top), of(all.Crown), one.rear)
	lower := mix(of(all.Side), mix(of(all.Back), of(all.Nape), one.low), one.behind)
	lower = mix(lower, of(all.Lock), one.before)
	long := mix(mix(lower, upper, one.high), of(all.Lock), one.rim)
	if one.fringe {
		long = mix(of(cut.Fringe.Long), min(long, of(cut.fringed())), one.ends)
	}
	return math.Exp(long)
}

// fringed is the most a fringe's hairs may grow to at its corners, where it
// goes over into longer hair: it is still a fringe, and is cut like one.
func (cut Cut) fringed() float64 {
	const longer = 1.6 // times what it is over the middle of the brow
	return longer * cut.Fringe.Long
}
