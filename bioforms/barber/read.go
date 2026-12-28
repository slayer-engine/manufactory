package barber

import (
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/mesh"
)

// gradientAt is a slow wandering of some number, from -1 to 1.
func gradientAt(seed uint64, at float64) float64 {
	const between = .37 // off the places where the noise is always nought
	return noise.Gradient(seed, at, between, 0)
}

// Reading is what somebody would measure on a finished head of hair. It is for
// an author who cannot look at it.
type Reading struct {
	Hairs int
	// Long is the middle length of each section's hairs, in millimetres.
	Long map[string]float64
	// Ends are how far under the chin the lowest hairs end in front, at the
	// side and behind, in millimetres, and Ragged how far apart the middle
	// half of the lowest ends are. Both are nought where none end.
	Ends, Ragged [3]float64
	// Cover is how much of the light on the scalp the hair stops where it
	// stops least, nought to one, among sections that were not cropped.
	Cover float64
	// Front is how thick the hair is in the first three millimetres of the
	// hairline, as a share of how thick it is a finger's breadth in.
	Front float64
	// Rough is how far the outline departs from a smooth one, in millimetres.
	Rough float64
	// Layers is how many times as long the long hairs are as the short ones.
	Layers float64
	// Through is the share of all the places along the hairs that are inside
	// the skin or an ear.
	Through float64
	// Face is the share of the hairs, less the fringe, that cross the face
	// between the eyes' outer corners.
	Face float64
	// Part is how wide a stripe of scalp shows along the parting, and Gap the
	// longest stretch of the hairline with only crop between long pieces, both
	// in millimetres.
	Part, Gap float64
	// Corner is how far the hairline stands out from a straight way across a
	// temple, in millimetres: a square one stands out most.
	Corner float64
	// Together is how alike long hairs run that grow side by side, one in their
	// locks and nought each for itself, and Turns how many times they go round.
	Together, Turns float64
}

// strandSeen is one hair as a reading keeps it.
type strandSeen struct {
	spot   spot
	inside float64
	places []maths.Vec
	root   maths.Vec
	// long and wide are the hair's own, in metres.
	long, wide float64
}

// Read cuts a head's hair and measures it.
func (wear Wear) Read(head *Head) (Reading, error) {
	made, err := wear.sit(head)
	if err != nil {
		return Reading{}, err
	}
	var all []strandSeen
	made.seen = func(way *way, places []maths.Vec, one hair.Strand) {
		all = append(all, strandSeen{spot: way.spot, inside: way.inside,
			places: slices.Clone(places), root: way.site.Point,
			long: one.Length, wide: 2 * one.Radius})
	}
	if _, err := hair.New(head.Surface, made.layers()); err != nil {
		return Reading{}, err
	}
	skin, err := mesh.New(head.Surface.Points, head.Surface.Faces, nil, false)
	if err != nil {
		return Reading{}, err
	}
	out := Reading{Hairs: len(all), Front: made.frontOf(all),
		Through: through(skin, all), Face: made.faceOf(all),
		Part: made.partOver(all), Gap: made.gapOf(all), Corner: made.cornerOf(all),
		Together: togetherOf(all), Turns: turnsOf(all)}
	out.Long, out.Layers = made.lengthsOf(all)
	out.Ends, out.Ragged = made.endsOf(all)
	out.Cover, out.Rough = made.shellOf(all)
	return out, nil
}

// sections are the parts of the head a length is read for.
var sections = []string{"top", "crown", "side", "lock", "back", "nape", "fringe"}

// partOf is how far along some sorted numbers a share of them is.
func partOf(sorted []float64, share float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	return sorted[int(share*float64(len(sorted)-1))]
}

// lengthsOf is the middle length of each section, and how many times the short
// hairs the long ones are.
func (chair *chair) lengthsOf(all []strandSeen) (map[string]float64, float64) {
	const settled = .02 // metres inside the hairline, past its fine hairs
	by, every := map[string][]float64{}, []float64{}
	for _, one := range all {
		if one.inside < settled {
			continue
		}
		every = append(every, one.long)
		for _, section := range sections {
			if one.spot.in(section) && one.spot.fringe == (section == "fringe") {
				by[section] = append(by[section], one.long/mm)
			}
		}
	}
	made := map[string]float64{}
	for section, lengths := range by {
		slices.Sort(lengths)
		made[section] = partOf(lengths, .5)
	}
	const shorter, longer = .05, .97 // shares of the hairs
	slices.Sort(every)
	short := partOf(every, shorter)
	if short == 0 {
		return made, 0
	}
	return made, partOf(every, longer) / short
}

// endsOf is where the lowest ends hang: the lowest quarter of them in front, at
// the side and behind, and how ragged that quarter is.
func (chair *chair) endsOf(all []strandSeen) (ends, ragged [3]float64) {
	const (
		front, back = 1.2, 2.2 // radians round from the front
		settled     = .02      // metres inside the hairline
	)
	var by [3][]float64
	for _, one := range all {
		if one.spot.fringe || one.inside < settled || one.long < cropped {
			continue
		}
		tip := one.places[len(one.places)-1]
		where := 1
		if round := chair.at.round(tip); round < front {
			where = 0
		} else if round > back {
			where = 2
		}
		by[where] = append(by[where], (chair.Chin-tip.Y)/mm)
	}
	for i := range by {
		slices.Sort(by[i])
		ends[i] = partOf(by[i], .875)
		ragged[i] = partOf(by[i], .95) - partOf(by[i], .75)
	}
	return ends, ragged
}

// frontOf is how much hair there is at the very edge of the hairline over the
// brows, for what there is a little way in. A fine short hair is less of it.
func (chair *chair) frontOf(all []strandSeen) float64 {
	const edge, from, to = .003, .012, .018 // metres inside it
	const temple, most = .9, .03            // radians round, and metres of a hair
	near, far := 0.0, 0.0
	for _, one := range all {
		if one.root.Y < chair.Brow || chair.at.round(one.root) > temple {
			continue
		}
		thick := one.wide * min(most, one.long)
		switch {
		case one.inside < edge:
			near += thick / edge
		case one.inside > from && one.inside < to:
			far += thick / (to - from)
		}
	}
	if far == 0 {
		return 0
	}
	return near / far
}

// faceOf is the share of the hairs that cross the face.
func (chair *chair) faceOf(all []strandSeen) float64 {
	const corner = .5 // radians round to the outer corner of an eye
	crosses := func(place maths.Vec) bool {
		return place.Y < chair.Brow && place.Y > chair.Chin &&
			chair.at.round(place) < corner
	}
	found := 0
	for _, one := range all {
		if !one.spot.fringe && slices.ContainsFunc(one.places, crosses) {
			found++
		}
	}
	return float64(found) / float64(max(1, len(all)))
}

// through is the share of the hairs' places that are under some skin. One hair
// in so many is asked.
func through(skin *mesh.Mesh, all []strandSeen) float64 {
	const every, deep = 9, -.0003 // hairs, and metres under the skin
	asked, under := 0, 0
	for i := 0; i < len(all); i += every {
		for _, place := range all[i].places {
			asked++
			if offSkin(skin, place) < deep {
				under++
			}
		}
	}
	return float64(under) / float64(max(1, asked))
}

// The shell a reading looks at the hair through: directions from the middle of
// the skull, in cells.
const (
	cellsRound = 48
	cellsUp    = 14
)

// cellOf is the cell a place is seen in from the middle of the skull, or none
// under the level of its middle.
func (chair *chair) cellOf(place maths.Vec) (int, bool) {
	away := place.Sub(chair.at.middle)
	up := math.Asin(max(-1, min(1, away.Unit().Y)))
	if up < 0 {
		return 0, false
	}
	round := math.Atan2(away.X, away.Z)/(2*math.Pi) + .5
	return min(cellsUp-1, int(up/(math.Pi/2)*cellsUp))*cellsRound +
		min(cellsRound-1, int(round*cellsRound)), true
}

// needsCover are the cells where no scalp should show: most of their hairs were
// left long, and they are neither at the hairline nor on the parting.
func (chair *chair) needsCover(all []strandSeen) []int {
	const settled, beside = .025, .015 // metres from the hairline and parting
	var bare, long [cellsRound * cellsUp]int
	for _, one := range all {
		cell, above := chair.cellOf(one.root)
		if !above {
			continue
		}
		parted := !chair.parting.None && one.root.Z > chair.at.whorl.Z &&
			math.Abs(one.root.X-chair.partingAt(one.root)) < beside
		if one.inside < settled || parted || one.long < cropped {
			bare[cell]++
		} else {
			long[cell]++
		}
	}
	var made []int
	for cell := range long {
		if long[cell] > bare[cell] {
			made = append(made, cell)
		}
	}
	return made
}

// shellOf is how well the hair covers the scalp where it covers it least, and
// how rough its outline is.
func (chair *chair) shellOf(all []strandSeen) (covers, rough float64) {
	const (
		scalp = .095 // metres of a skull
		least = .1   // of the cells may be thinner than is told
	)
	var shade, reach [cellsRound * cellsUp]float64
	needs := chair.needsCover(all)
	for _, one := range all {
		from := one.root
		for _, place := range one.places {
			if cell, above := chair.cellOf(place); above {
				shade[cell] += one.wide * place.Sub(from).Len()
				reach[cell] = max(reach[cell], place.Sub(chair.at.middle).Len())
			}
			from = place
		}
	}
	var each []float64
	for _, cell := range needs {
		up := (float64(cell/cellsRound) + .5) * math.Pi / 2 / cellsUp
		area := scalp * scalp * math.Cos(up) * (2 * math.Pi / cellsRound) *
			(math.Pi / 2 / cellsUp)
		each = append(each, 1-math.Exp(-shade[cell]/area))
	}
	if len(each) == 0 {
		return 1, roughness(reach[:]) // nothing was left long
	}
	slices.Sort(each)
	return partOf(each, least), roughness(reach[:])
}

// roughness is how far each cell's outline is from the mean of its two
// neighbours round, in millimetres, over the lower half of the shell.
func roughness(reach []float64) float64 {
	sum, count := 0.0, 0
	for up := range cellsUp / 2 {
		row := reach[up*cellsRound : (up+1)*cellsRound]
		for i, here := range row {
			left, right := row[(i+cellsRound-1)%cellsRound], row[(i+1)%cellsRound]
			if here > 0 && left > 0 && right > 0 {
				sum += math.Abs(here - (left+right)/2)
				count++
			}
		}
	}
	return sum / float64(max(1, count)) / mm
}
