package footwear

import (
	"math"

	"github.com/slayer-engine/scrith/maths"

	"github.com/slayer-engine/manufactory/manufacture/clothing/solid"
)

// How real holes are cut, in metres and shares. All picked.
const (
	openRound  = .0006 // how round a hole's edge is
	openGrain  = .36   // of a hole's width: the most a cell may be there
	openRow    = .866  // of the way between two holes, from a row to the next
	charmSunk  = .0030 // how far a charm's foot goes down its hole
	charmHigh  = .0026 // how thick one is over it
	charmBevel = .0007
)

// Open is round holes all the way through a piece, in rows across the foot:
// so wide and so far apart, From and To shares of the foot, and Across from
// side to side as it is measured over the foot.
type Open struct {
	Wide   float64 `yaml:"wide"`
	Apart  float64 `yaml:"apart"`
	From   float64 `yaml:"from"`
	To     float64 `yaml:"to"`
	Across float64 `yaml:"across"`
}

// grain is the side of the cells a piece with these holes is found in: small
// enough to see them, and the usual where there are none.
func (open *Open) grain() float64 {
	if open == nil {
		return shoeGrain
	}
	return min(shoeGrain, openGrain*open.Wide*millimetre)
}

// Charm is a small thing pressed into one of the holes: an outline by name,
// so wide, in a hole counted from the row nearest the leg and from the middle
// of the row, on one shoe or on both.
type Charm struct {
	Stuff `yaml:",inline"`
	Shape string  `yaml:"shape"`
	Wide  float64 `yaml:"wide"`
	Row   int     `yaml:"row"`
	Place int     `yaml:"place"`
	Only  string  `yaml:"only"` // left, right, or nothing for both
}

// spread is a place on the shoe as it is over the foot from side to side:
// how far from the middle, over the top and down.
func (shoe *Shoe) spread(x, y, z float64) float64 {
	aside := x - shoe.foot.at(shoe.foot.middle, y)
	return math.Copysign(math.Abs(aside)+max(shoe.foot.at(shoe.tops, y)-z, 0), aside)
}

// opened is a column of a piece with holes through it.
func (shoe *Shoe) opened(open *Open, x, y float64, column solid.Column) solid.Column {
	if open == nil {
		return column
	}
	wide, apart := open.Wide*millimetre, open.Apart*millimetre
	from, down := open.From*shoe.foot.long, openRow*apart
	row := math.Round((y - from) / down)
	if row < -1 || from+row*down > open.To*shoe.foot.long+down {
		return column
	}
	return func(z float64) float64 {
		over, hole := shoe.spread(x, y, z), math.Inf(1)
		for up := max(row-1, 0); up <= row+1; up++ {
			if from+up*down > open.To*shoe.foot.long {
				continue
			}
			shift := math.Mod(up, 2) / 2 * apart
			middle := math.Round((over-shift)/apart)*apart + shift
			if math.Abs(middle) > open.Across*millimetre/2 {
				continue
			}
			hole = min(hole, math.Hypot(over-middle, y-from-up*down)-wide/2)
		}
		return cut(column(z), -hole, openRound)
	}
}

// Holes is how many holes there are through a piece of a shoe.
func (shoe *Shoe) Holes(open *Open) int {
	count, down := 0, openRow*open.Apart*millimetre
	for up := 0; open.From*shoe.foot.long+float64(up)*down <= open.To*shoe.foot.long; up++ {
		shift := float64(up%2) / 2
		for k := -100; k <= 100; k++ {
			if math.Abs(float64(k)+shift)*open.Apart <= open.Across/2 {
				count++
			}
		}
	}
	return count
}

// holeAt is the middle of one hole, on the outside of the upper, and the way
// out there, in the foot's own ways.
func (shoe *Shoe) holeAt(open *Open, row, place int) (at, out maths.Vec) {
	const rounds = 24
	apart := open.Apart * millimetre
	y := open.From*shoe.foot.long + float64(row)*openRow*apart
	want := (float64(place) + float64(row%2)/2) * apart
	field, middle := shoe.grown(0), shoe.foot.at(shoe.foot.middle, y)
	on := func(aside float64) maths.Vec {
		return outward(field, maths.V(middle+aside, y, inward/4), maths.ZAxis)
	}
	low, high := 0., want
	for range rounds {
		half := (low + high) / 2
		if there := on(half); math.Abs(shoe.spread(there.X, y, there.Z)) < math.Abs(want) {
			low = half
		} else {
			high = half
		}
	}
	at = on(high)
	out, _ = sloped(field, at)
	return at, out
}

// charmed are the charms that are on this shoe.
func (shoe *Shoe) charmed() []Part {
	var all []Part
	for k, one := range shoe.Row.Charms {
		if one.Only == "left" && shoe.Right || one.Only == "right" && !shoe.Right {
			continue
		}
		at, out := shoe.holeAt(shoe.Row.Open, one.Row, one.Place)
		up, middle := shoe.way(out), shoe.foot.place(at.X, at.Y, at.Z)
		half := one.Wide * millimetre / 2
		outline := solid.Outline(one.Shape)
		for i := range outline {
			outline[i] = [2]float64{half * outline[i][0], half * outline[i][1]}
		}
		turn := maths.Upright(up).Then(maths.About(maths.YAxis, studTurns*float64(k)))
		all = append(all, Part{Name: "charm", Stuff: one.Stuff,
			Shape: solid.Plate(outline, charmHigh, charmBevel).Set(middle, turn, 1)})
		// and the peg it is held by, down in the hole
		peg := solid.Outline("round")
		for i := range peg {
			wide := .47 * shoe.Row.Open.Wide * millimetre
			peg[i] = [2]float64{wide * peg[i][0], wide * peg[i][1]}
		}
		all = append(all, Part{Name: "peg", Stuff: one.Stuff,
			Shape: solid.Plate(peg, charmSunk, charmBevel).Set(middle.Sub(up.Scale(charmSunk+openRound/4)), turn, 1)})
	}
	return all
}
