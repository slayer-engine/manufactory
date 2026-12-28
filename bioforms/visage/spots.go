package visage

import (
	"math"
	"sync"

	"github.com/slayer-engine/manufactory/manufacture/geometry/cage"
	"github.com/slayer-engine/scrith/maths"
)

// Spot is one point of the head's net, and where in the face it is. The net
// is everybody's, so what is known of a spot is known of all heads.
type Spot struct {
	// Name is the handle's, where the spot is one.
	Name string
	// Part is eye, nostril, mouth or ear inside a feature's rings, crown on
	// the top of the head, and empty on the grid round it.
	Part string
	// Side is one on the head's left, minus one on its right, and nought in
	// the middle.
	Side float64
	// Ring counts from the feature's opening in, and Turn is how far round
	// the ring the spot is, in radians: at an eye from the outer corner over
	// the top, at the mouth from the left corner over the top.
	Ring int
	Turn float64
	// Row counts down the grid from the crown, and Column round it from the
	// front, twenty being the back. Less than nought is the right.
	Row, Column int
	// Rest is where the usual adult's skin is there.
	Rest maths.Vec
}

// The rings a maker of eyes and lashes stands things on: the lid's outer edge,
// and the inner one that rests on the eye.
const (
	LidOuterRing = outerRing
	LidInnerRing = innerRing
)

// GridColumns is how many columns the grid has, all the way round.
const GridColumns = around

// theSpots are the net's, found once.
var theSpots = sync.OnceValues(func() ([]Spot, error) {
	shaper, err := theShaper()
	if err != nil {
		return nil, err
	}
	net := shaper.mould.frame.net
	all := make([]int, net.Count)
	for i := range all {
		all[i] = i
	}
	probe, err := net.Probe(all)
	if err != nil {
		return nil, err
	}
	spots := make([]Spot, net.Count)
	shaper.mould.frame.tell(spots)
	for i, at := range probe.At(shaper.mould.points) {
		spots[i].Rest = at
	}
	for _, one := range shaper.handles {
		spots[one.points[left]].Name = one.name
		spots[one.points[right]].Name = one.name
	}
	return spots, nil
})

// tell writes where in the face each point of the net is.
func (made *frame) tell(spots []Spot) {
	sideOf := [2]float64{left: 1, right: -1}
	for across, line := range made.crown {
		for _, point := range line {
			spots[point] = Spot{Part: "crown",
				Side: signOf(float64(across) - crownSide/2)}
		}
	}
	for row := range rowCount {
		for of := range around {
			signed := of
			if of > backColumn {
				signed -= around
			}
			if point := made.grid[row][of]; point != noPoint {
				spots[point] = Spot{Row: row, Column: signed}
				if signed%backColumn != 0 {
					spots[point].Side = math.Copysign(1, float64(signed))
				}
			}
		}
	}
	for name, both := range made.rings {
		for side, rings := range both {
			for ring := 1; ring < len(rings); ring++ {
				for index, point := range rings[ring] {
					turn := 2 * math.Pi * float64(index) / float64(len(rings[ring]))
					spots[point] = Spot{Part: name, Side: sideOf[side],
						Ring: ring, Turn: turn}
					if name == "mouth" {
						spots[point].Side = signOf(math.Round(1e6 * math.Cos(turn)))
					}
				}
			}
		}
	}
}

// signOf is one, minus one, or nought for nought.
func signOf(value float64) float64 {
	if value == 0 {
		return 0
	}
	return math.Copysign(1, value)
}

// Spots are the points of the head's net.
func Spots() ([]Spot, error) {
	spots, err := theSpots()
	return append([]Spot(nil), spots...), err
}

// Over is a value of every spot carried smoothly over the skin: one for each
// point of a head so finely made, in the order of Skin's points.
func Over(levels int, value func(Spot) maths.Vec) ([]maths.Vec, error) {
	spots, err := theSpots()
	if err != nil {
		return nil, err
	}
	skin, err := skinOf(levels)
	if err != nil {
		return nil, err
	}
	values := make([]maths.Vec, len(spots))
	for i, spot := range spots {
		values[i] = value(spot)
	}
	return skin.Points(values), nil
}

// Through is Over for a value known at some spots only: the skin takes it
// there, as hard as firm says, and bends evenly between them.
func Through(levels int,
	known func(Spot) (at maths.Vec, firm float64),
) ([]maths.Vec, error) {
	spots, err := theSpots()
	if err != nil {
		return nil, err
	}
	shaper, err := theShaper()
	if err != nil {
		return nil, err
	}
	var holds []cage.Hold
	var gone []maths.Vec
	for point, spot := range spots {
		if at, firm := known(spot); firm > 0 {
			holds = append(holds, cage.Hold{Point: point, Firm: firm})
			gone = append(gone, at.Sub(spot.Rest))
		}
	}
	mould := shaper.mould
	fair, err := cage.NewFair(mould.frame.net, mould.points, holds)
	if err != nil {
		return nil, err
	}
	stood, err := fair.Solve(gone)
	if err != nil {
		return nil, err
	}
	for i, point := range mould.points {
		stood[i] = stood[i].Add(point)
	}
	skin, err := skinOf(levels)
	if err != nil {
		return nil, err
	}
	return skin.Points(stood), nil
}
