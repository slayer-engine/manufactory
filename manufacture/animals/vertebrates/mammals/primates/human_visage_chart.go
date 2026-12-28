package primates

import (
	_ "embed"
	"fmt"
	"math"
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"
)

//go:embed human/visage-chart.yaml
var visageChartRaw []byte

// millimetre is a visage's unit in this package's.
const millimetre = .001

// visageLevels is how finely a visage is made here. The skin of a living face
// is cut finer still where it is looked at.
const visageLevels = visage.Fine

// visagePlaces is the file that says where a visage lies in the paint chart.
type visagePlaces struct {
	Heights [][2]float64          `yaml:"heights"`
	Places  map[string][2]float64 `yaml:"places"`
}

// height is how high in the chart a place lies that stands so high.
func (all visagePlaces) height(y float64) float64 {
	last := len(all.Heights) - 1
	for i, to := range all.Heights[1:] {
		if from := all.Heights[i]; y <= to[0] || i+1 == last {
			share := (y - from[0]) / (to[0] - from[0])
			return mix(from[1], to[1], share)
		}
	}
	return y
}

// visageSkin is what every point of a visage is, whoever wears it.
type visageSkin struct {
	// chart is where each point lies in the paint chart.
	chart []maths.Vec
	// lid is how far in from the opening of an eye each point is, by the
	// rings of the lids, and turn how far round it.
	lid, turn []float64
	// ear is how far in from the opening of an ear it is, by its rings.
	ear []float64
	// row and round are how far down the head it is, by the rows of the
	// grid, and how far round, in radians from the front to the left.
	row, round []float64
}

// theVisageSkin is worked out once.
var theVisageSkin = sync.OnceValues(func() (*visageSkin, error) {
	var places visagePlaces
	if err := yaml.Unmarshal(visageChartRaw, &places); err != nil {
		return nil, fmt.Errorf("adult human: the visage's chart: %w", err)
	}
	made := &visageSkin{}
	inner, err := made.regions()
	if err != nil {
		return nil, err
	}
	spots, err := visage.Spots()
	if err != nil {
		return nil, err
	}
	loose, err := visage.Through(visageLevels, places.known(spots))
	if err != nil {
		return nil, err
	}
	made.chart = make([]maths.Vec, len(loose))
	anatomy := newHumanAnatomy(AdultMaleHuman().WithAuricles(AuricleForm{}))
	for i, at := range loose {
		on := anatomy.onChart(at)
		off := at.Scale(millimetre)
		off.Y += eyeHeight
		off.Z += eyeDepth
		// what is inside the mouth, the nose and the lids lies behind them
		on.Z -= .0015 * inner[i]
		made.chart[i] = mixPoint(on, off, maths.Smooth(0, 1.5, made.ear[i]))
	}
	return made, nil
})

// regions finds where in the face each point is, and how far inside an
// opening, in rings.
func (made *visageSkin) regions() (inner []float64, err error) {
	over := func(value func(visage.Spot) maths.Vec) []maths.Vec {
		if err != nil {
			return nil
		}
		var all []maths.Vec
		all, err = visage.Over(visageLevels, value)
		return all
	}
	ring := func(spot visage.Spot, part string) float64 {
		if spot.Part != part {
			return 0
		}
		return float64(spot.Ring)
	}
	rings := over(func(spot visage.Spot) maths.Vec {
		return maths.V(ring(spot, "eye"), ring(spot, "ear"),
			max(0, ring(spot, "mouth")-5, ring(spot, "nostril"),
				ring(spot, "eye")-visage.LidInnerRing))
	})
	turns := over(func(spot visage.Spot) maths.Vec {
		sine, cosine := math.Sincos(spot.Turn)
		return maths.V(cosine, sine, 0)
	})
	// a feature counts as the middle of its opening
	rows := map[string]float64{"eye": 8, "nostril": 14.5, "mouth": 19,
		"ear": 11, "crown": -1}
	columns := map[string]float64{"eye": 6, "nostril": 2, "ear": 13.5}
	grid := over(func(spot visage.Spot) maths.Vec {
		row, column := float64(spot.Row), float64(spot.Column)
		if spot.Part != "" {
			row, column = rows[spot.Part], columns[spot.Part]*spot.Side
		}
		sine, cosine := math.Sincos(2 * math.Pi * column / visage.GridColumns)
		return maths.V(row, cosine, sine)
	})
	if err != nil {
		return nil, err
	}
	for i := range rings {
		made.lid = append(made.lid, rings[i].X)
		made.ear = append(made.ear, rings[i].Y)
		inner = append(inner, rings[i].Z)
		made.turn = append(made.turn, fullTurn(turns[i].Y, turns[i].X))
		made.row = append(made.row, grid[i].X)
		made.round = append(made.round, fullTurn(grid[i].Z, grid[i].Y))
	}
	return inner, nil
}

// fullTurn is an angle from nought to a whole turn.
func fullTurn(sine, cosine float64) float64 {
	angle := math.Atan2(sine, cosine)
	if angle < -1e-9 {
		angle += 2 * math.Pi
	}
	return max(0, angle)
}

// onChart is the place of the reference head's surface that is nearest to a
// loose one, across it and as high.
func (anatomy humanAnatomy) onChart(loose maths.Vec) maths.Vec {
	x, wanted := loose.X*millimetre, eyeHeight+loose.Y*millimetre
	z := eyeDepth + loose.Z*millimetre
	wanted = max(headBase, min(humanHeight-.0004, wanted))
	y := wanted
	var point maths.Vec
	for range 5 {
		ring := headSection(y)
		across := x / ring.w
		ahead := (2*z - ring.front + ring.back) / (ring.front + ring.back)
		// across the front and the back a place keeps how far aside it is,
		// and on the sides how far ahead
		aside := math.Asin(max(-1, min(1, across)))
		if ahead < 0 {
			aside = math.Pi - aside
		}
		round := math.Atan2(across, ahead)
		share := maths.Smooth(.72, .95, math.Abs(across))
		angle := aside + share*math.Remainder(round-aside, 2*math.Pi)
		point = anatomy.headPoint(angle, y)
		y = max(headBase, min(humanHeight-.0004, y+wanted-point.Y))
	}
	return point
}

// How hard the chart is held: to a named place, to the lips and the lids,
// which paint and lashes follow closely, and to all others.
const (
	chartNamed = 2
	chartClose = 4
	chartLoose = .4
)

// known is what the chart says of each of a visage's spots, in millimetres.
func (all visagePlaces) known(spots []visage.Spot,
) func(visage.Spot) (maths.Vec, float64) {
	lids := newLidPlaces(spots)
	return func(spot visage.Spot) (maths.Vec, float64) {
		at := spot.Rest
		at.Y = all.height(at.Y)
		switch spot.Part {
		case "eye":
			return lids.known(spot)
		case "mouth":
			return lipPlace(spot)
		case "nostril":
			const narrow = .76 // the reference's nose is this much the narrower
			at.X *= narrow
			return at, chartLoose
		case "ear":
			// the ear goes over whole, about its middle
			const middle, charted, tall = -14.5, -13, .95
			at.Y = charted + tall*(spot.Rest.Y-middle)
			return at, chartClose
		}
		if spot.Name == "" {
			return at, 0
		}
		named, found := all.Places[spot.Name]
		if !found {
			return at, chartLoose
		}
		at.X, at.Y = named[0], named[1]
		if spot.Side < 0 {
			at.X = -at.X
		}
		return at, chartNamed
	}
}

// lidPlaces is the usual visage's left lid, by how far round it is.
type lidPlaces struct {
	edge         map[float64]maths.Vec
	outer, inner float64
}

// newLidPlaces finds the lid's outer edge among the spots.
func newLidPlaces(spots []visage.Spot) lidPlaces {
	made := lidPlaces{edge: map[float64]maths.Vec{}, outer: math.Inf(-1),
		inner: math.Inf(1)}
	for _, spot := range spots {
		if spot.Part == "eye" && spot.Ring == visage.LidOuterRing &&
			spot.Side > 0 {
			made.edge[spot.Turn] = spot.Rest
			made.outer = max(made.outer, spot.Rest.X)
			made.inner = min(made.inner, spot.Rest.X)
		}
	}
	return made
}

// known is where a spot of the lids lies in the chart: the edge on the
// chart's own, the edge's thickness inside it, and the skin round it as far
// off as it is, a little closer up and down.
func (lids lidPlaces) known(spot visage.Spot) (maths.Vec, float64) {
	edge := lids.edge[spot.Turn]
	along := (edge.X - lids.inner) / (lids.outer - lids.inner)
	angle := math.Acos(max(-1, min(1, 2*along-1)))
	if spot.Turn > math.Pi {
		angle = -angle
	}
	at := humanSides[0].orbit().lidPosition(angle)
	at = maths.V(at.X, at.Y-eyeHeight, 0).Scale(1 / millimetre)
	rest := spot.Rest
	rest.X *= spot.Side
	sine, cosine := math.Sincos(spot.Turn)
	firm := float64(chartClose)
	if deeper := spot.Ring - visage.LidOuterRing; deeper > 0 {
		inset := lidChartStep * lidEdgeRows / millimetre
		at = at.Sub(maths.V(inset*cosine, inset*sine, 0))
	} else {
		const above, below = .9, .66
		off := rest.Sub(edge)
		at.X += off.X
		at.Y += off.Y * mix(below, above, maths.Smooth(-.3, .3, sine))
		if spot.Ring < 2 {
			firm = chartLoose
		}
	}
	at.X *= spot.Side
	at.Z = rest.Z
	return at, firm
}

// lipPlace is where a spot of the mouth lies in the chart: the edge of the red
// on the chart's own, and the line between the lips on its line.
func lipPlace(spot visage.Spot) (maths.Vec, float64) {
	// how far across the chart has the lips, by how far the visage has
	across := [...][2]float64{{0, 0}, {3.4, 6}, {17, 16.5}, {26, 25}, {40, 38.5}}
	x := math.Abs(spot.Rest.X)
	for i, to := range across[1:] {
		if from := across[i]; x <= to[0] {
			x = mix(from[1], to[1], (x-from[0])/(to[0]-from[0]))
			break
		}
	}
	lips := lipsAt(x * millimetre)
	edge := lips.upper
	if spot.Turn > math.Pi {
		edge = -lips.lower
	}
	// how much of the way from the line to the edge each ring lies, and how
	// far past it, in millimetres
	shares := [...]float64{1: 1, 2: 1, 3: 1, 4: .55, 5: .18, 6: .03}
	past := [...]float64{1: 3.2, 2: 1.1, 3: 0, 4: 0, 5: 0, 6: 0}
	ring := min(spot.Ring, len(shares)-1)
	at := maths.V(x, (lips.line+shares[ring]*edge-eyeHeight)/millimetre+
		math.Copysign(past[ring], edge), spot.Rest.Z)
	if spot.Side < 0 {
		at.X = -at.X
	}
	if ring < 2 {
		return at, 0
	}
	return at, chartClose
}
