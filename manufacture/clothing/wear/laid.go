package wear

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"

	"github.com/slayer-engine/manufactory/manufacture/clothing/eyewear"
	"github.com/slayer-engine/manufactory/manufacture/clothing/form"
	"github.com/slayer-engine/manufactory/manufacture/clothing/hung"
)

// How glasses are laid out, in metres and radians. All picked.
const (
	laidApart = .172 // from the middle of one pair to the next
	laidDeep  = .182 // from one row to the row before it
	laidRow   = 4    // the most there are in one row
	laidTurn  = .30  // how far each is turned from the eye, that an arm be seen
	laidMost  = .55  // the most a pair may be tipped, either way
	laidTries = 30   // halvings that find by how much
	laidHead  = "middling"
)

// LaidOut is pairs of glasses with nobody in them, open on a table with their
// fronts to the eye, each fitted to one plain head and resting on its rims and
// its arms' ends. They are along x, in rows of four from the back, each row
// staggered on the last. A chain, if one is named, is on the first pair.
func LaidOut(names []string, chain string) ([]*eyewear.Glasses, []thing.Thing, error) {
	skin, faces, pupils := form.HeadBuilds[laidHead].Head()
	face, err := eyewear.Seen(skin, faces, pupils)
	if err != nil {
		return nil, nil, err
	}
	var all []thing.Thing
	var pairs []*eyewear.Glasses
	for k, name := range names {
		row, err := eyewear.Named(name)
		if err != nil {
			return nil, nil, err
		}
		pair, err := eyewear.Fit(row, face)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		carry, err := laid(pair, laidAt(k, len(names)))
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		things, err := pair.Things(carry)
		if err != nil {
			return nil, nil, err
		}
		if k == 0 && chain != "" {
			strung, err := hung.Laid(chain, carried(pair.Ends(), carry))
			if err != nil {
				return nil, nil, err
			}
			things = append(things, strung...)
		}
		pairs, all = append(pairs, pair), append(all, things...)
	}
	return pairs, all, nil
}

// laidAt is where the middle of one of so many pairs goes: the rows are about
// nought, and each is in the middle of its own row.
func laidAt(number, count int) maths.Vec {
	rows := (count + laidRow - 1) / laidRow
	row := number / laidRow
	inRow := min(laidRow, count-row*laidRow)
	return maths.V((float64(number%laidRow)-float64(inRow-1)/2)*laidApart, 0, (float64(row)-float64(rows-1)/2)*laidDeep)
}

// carried is where the ends of a pair's arms are once it lies somewhere.
func carried(ends [2]hung.End, carry func(maths.Vec) maths.Vec) [2]hung.End {
	for k, one := range ends {
		at := carry(one.At)
		ends[k] = hung.End{At: at, Way: carry(one.At.Add(one.Way)).Sub(at), Thick: one.Thick}
	}
	return ends
}

// laid is how one pair is carried from the head to a place on the table:
// tipped until it rests, and turned a little.
func laid(pair *eyewear.Glasses, place maths.Vec) (func(maths.Vec) maths.Vec, error) {
	parts, err := pair.Parts()
	if err != nil {
		return nil, err
	}
	var all []maths.Vec
	var middle maths.Vec
	for _, part := range parts {
		all = append(all, part.Points()...)
	}
	for _, at := range all {
		middle = middle.Add(at.Scale(1 / float64(len(all))))
	}
	turn := rested(all)
	place.Y += turn.Out(middle).Y - lowestOf(all, turn)
	round := maths.About(maths.YAxis, laidTurn)
	return func(at maths.Vec) maths.Vec { return round.Out(turn.Out(at.Sub(middle))).Add(place) }, nil
}

// rested is the tip, fore and aft, that has a pair down on its rims and on the
// ends of its arms at once, which is how one stands on a table.
func rested(all []maths.Vec) maths.Orientation {
	low, high := math.Inf(1), math.Inf(-1)
	for _, at := range all {
		low, high = min(low, at.Z), max(high, at.Z)
	}
	var front, arms []maths.Vec
	for _, at := range all {
		if at.Z > (low+high)/2 {
			front = append(front, at)
		} else {
			arms = append(arms, at)
		}
	}
	// the more it is turned this way about x, the lower its front is
	from, to := -laidMost, laidMost
	for range laidTries {
		turn := maths.About(maths.XAxis, (from+to)/2)
		if lowestOf(front, turn) > lowestOf(arms, turn) {
			from = (from + to) / 2
		} else {
			to = (from + to) / 2
		}
	}
	return maths.About(maths.XAxis, (from+to)/2)
}

// lowestOf is how low the lowest of some places is once turned.
func lowestOf(all []maths.Vec, turn maths.Orientation) float64 {
	low := math.Inf(1)
	for _, at := range all {
		low = min(low, turn.Out(at).Y)
	}
	return low
}
