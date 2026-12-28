package barber

import (
	"math"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
)

// chair is one head having its hair cut in one style.
type chair struct {
	style
	*Head
	dye   dye
	locks map[lockKey]*lock
	// low is the share of the long hairs that is grown low on the head.
	low float64
	// seen, when there is one, is told of every hair that is kept.
	seen func(*way, []maths.Vec, hair.Strand)
}

// sit puts a head in the chair, with the style its words mean.
func (wear Wear) sit(head *Head) (*chair, error) {
	made := &chair{Head: head, locks: map[lockKey]*lock{}}
	var err error
	if made.style, err = wear.style(); err != nil {
		return nil, err
	}
	if err = head.find(); err != nil {
		return nil, err
	}
	if made.low = 1; made.leftLong(spot{high: 1}) {
		made.low = lowShare
	}
	made.dye, err = made.style.dye()
	return made, err
}

// Layers are the layers of hair a head leaves the barber with: grow them on
// the head's own Surface.
func (wear Wear) Layers(head *Head) ([]hair.Layer, error) {
	made, err := wear.sit(head)
	if err != nil {
		return nil, err
	}
	return made.layers(), nil
}

// How a head's hairs are shared out. A real head has a hundred thousand, and
// these are fewer and thicker, and cover as well.
const (
	// cropped is the longest hair that is grown with the short ones, in
	// metres: they are more, and need fewer pieces each.
	cropped = .045
	// crops are the short hairs of a whole scalp, and longs the most long ones.
	crops, longs = 80_000, 46_000
	// shafts are the points all the long hairs may have between them.
	shafts = 2_800_000
	// corners are the sides of one shaft.
	corners = 3
	// cover is how wide all the long hairs are side by side, in metres.
	cover = 7.2
	// Over the top of the head there is only what grows there, and lower down
	// what hangs from above lies on it too: so fewer are grown low, this share,
	// and more are tried for by as much as that loses. Where the top is cropped
	// nothing hangs from it, and none are spared.
	lowShare, tried = .45, 1.35
)

// layers are the short hairs and the long ones, whichever the cut has.
func (chair *chair) layers() []hair.Layer {
	const few, shortWide = 6, .00006 // pieces of a short hair, and its radius
	longest := chair.longest()
	shortest := longest
	for _, one := range chair.cut.Lengths.all() {
		if one.value > 0 {
			shortest = min(shortest, one.value*mm*chair.length+chair.grown)
		}
	}
	var made []hair.Layer
	if longest > cropped {
		segments := chair.segments(longest)
		count := min(longs, shafts/float64(2+(segments-1)*corners))
		long := chair.layer(true, count, segments, cover/(2*count))
		if made = append(made, long); !chair.parting.None {
			made = append(made, chair.seam(long))
		}
	}
	if shortest <= cropped {
		made = append(made, chair.layer(false, crops, few, shortWide))
	}
	return made
}

// longest is the longest hair the cut leaves on this head, in metres.
func (chair *chair) longest() float64 {
	return chair.cut.longest(chair.at.tall)*chair.length + chair.grown
}

// segments is how many pieces the longest hair needs: one to every so many
// millimetres, and enough to every wave or turn.
func (chair *chair) segments(longest float64) int {
	const piece, turns, flat, least, most = .015, 5.5, 2, 10, 48
	if chair.winds() {
		const each, fewest, finest = 10, 16, 64 // the most a strand may have
		_, turn, axis := chair.coil(longest)
		return int(max(fewest, min(finest, math.Ceil(each*axis/turn))))
	}
	need := longest / piece
	if chair.texture.Wide*chair.worn.Wave > flat {
		need = max(need, turns*longest/(chair.texture.Long*mm))
	}
	return int(max(least, min(most, math.Ceil(need))))
}

// layer is one layer: so many hairs over the scalp, long or short.
func (chair *chair) layer(long bool, count float64, segments int, radius float64) hair.Layer {
	const clear = .0004 // metres a posed hair is kept off the skin
	return hair.Layer{
		Seed: chair.seed + uint64(segments), Density: tried * count / chair.area,
		Segments: segments, Sides: corners, Tones: chair.dye.materials,
		SkinGap: clear, FaceFilter: chair.grows,
		Profile: func(site hair.Site) hair.Strand {
			return chair.strand(site, long, segments, radius)
		},
	}
}

// strand is one hair, or none where none grows or where it belongs to the
// other layer.
func (chair *chair) strand(site hair.Site, long bool, segments int, radius float64) hair.Strand {
	one, grows := chair.root(site)
	if !grows {
		return hair.Strand{}
	}
	if chair.leftLong(one.spot) != long ||
		long && one.draw(drawThin) >= mix(chair.low, 1, one.spot.high) {
		return hair.Strand{}
	}
	lock := chair.lockOf(one)
	way := chair.way(one, lock)
	places, reach := chair.goes(&way, lock, long, segments)
	// the last hairs at the edge are as fine as a child's
	radius *= mix(.55, 1, maths.Smooth(0, .009, one.inside)) * mix(.8, 1.1, one.draw(drawRadius))
	made := hair.Strand{Coverage: 1, Flow: chair.leaves(&way), Length: reach,
		Radius: min(radius, reach/3),
		Taper: hair.ShaftTaper{Start: mix(.45, .93, chair.cut.Blunt),
			TipShare: mix(.12, .75, chair.cut.Blunt)},
		Course: chair.Surface.Along(site, places, chair.loose(places)),
		Tint:   chair.dye.tint(one, reach, chair.grown)}
	if chair.seen != nil {
		chair.seen(&way, places, made)
	}
	return made
}

// goes is the places of one hair, a segment apart, and how long the hair is: it
// winds with its lock if it is curly, and falls by itself if it is not.
func (chair *chair) goes(way *way, lock *lock, long bool, segments int) ([]maths.Vec, float64) {
	if long && chair.winds() {
		return chair.wound(way, lock, segments)
	}
	own := chair.hang(way)
	return chair.dressed(way, own, lock, segments), own.long()
}

// leftLong says whether the cut leaves hair long enough here for the long layer.
func (chair *chair) leftLong(at spot) bool {
	return chair.cut.long(at)*chair.length+chair.grown > cropped
}

// loose is the first of a hair's places that hangs so low that a neck or a
// shoulder may come to meet it when the head turns.
func (chair *chair) loose(places []maths.Vec) int {
	const over = .01 // metres over the chin
	for i, place := range places {
		if place.Y < chair.Chin+over {
			return i
		}
	}
	return len(places)
}

// root is the hair at a site, and whether there is one. The edge thins out
// over a few millimetres and is nowhere a line.
func (chair *chair) root(site hair.Site) (*root, bool) {
	const thins, atTemple = .007, .020 // metres
	const strays = .0016               // metres that a hair may cross the parting
	if chair.Ear(site.Face) {
		return nil, false
	}
	one := &root{site: site, inside: chair.Edge(site.Chart), seed: chair.seed,
		thins: mix(thins, atTemple, chair.at.temple(site.Point))}
	if one.draw(drawKeep) >= maths.Smooth(-.001, one.thins, one.inside) {
		return nil, false
	}
	one.spot = chair.at.spot(site.Point, one.inside, chair.cut.Fade*mm)
	one.spot.rim = chair.at.inRim(chair.cut, site.Point, one.inside)
	one.spot.fringe, one.spot.ends = chair.at.inFringe(chair.cut, one)
	one.spot.left = site.Point.X+strays*(2*one.draw(drawSide)-1) >
		chair.partingAt(site.Point)
	return one, true
}

// How much thicker hair is sown beside a parting: so many times, right beside
// it and no more from so far on, in metres. Everywhere else the scalp is under
// hair that grew further up; here there is none further up.
const (
	seamTimes = 4.5
	seamFull  = .005
	seamGone  = .015
)

// seam is the hairs that are sown beside the parting on top of a layer's own.
func (chair *chair) seam(layer hair.Layer) hair.Layer {
	layer.Seed++
	layer.Density *= seamTimes - 1
	layer.FaceFilter = func(corners [3]maths.Vec) bool {
		const wide = .03 // metres, wider than any face there
		return math.Abs(corners[0].X-chair.parting.At*mm) < wide &&
			chair.grows(corners)
	}
	grow := layer.Profile
	layer.Profile = func(site hair.Site) hair.Strand {
		aside := math.Abs(site.Point.X - chair.partingAt(site.Point))
		near := (1 - maths.Smooth(seamFull, seamGone, aside)) * chair.at.ahead(site.Point)
		one := root{site: site, seed: chair.seed}
		if site.Point.Y < chair.Brow || one.draw(drawSeam) >= near {
			return hair.Strand{}
		}
		return grow(site)
	}
	return layer
}

// partingAt is how far to the left the parting is, beside a place. It runs back
// into the whorl, or hair between the two would be combed across the face to
// reach its own side. Nobody's is ruled.
func (chair *chair) partingAt(place maths.Vec) float64 {
	const wanders, grain = .0025, 70 // metres, and to a metre
	return mix(chair.at.whorl.X, chair.parting.At*mm, chair.at.ahead(place)) +
		wanders*gradientAt(chair.seed+drawLock, grain*place.Z)
}
