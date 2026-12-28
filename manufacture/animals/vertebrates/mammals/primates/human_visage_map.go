package primates

import (
	"math"
	"sync"

	"github.com/slayer-engine/manufactory/bioforms/visage"
	"github.com/slayer-engine/scrith/maths"
)

// faceMap says where on the usual adult's head a place of the paint chart is.
// The chart was drawn on another head, and a visage wears it pulled out here and
// drawn in there: what is round on it is long on the side of a nose. What is
// round where this map says is round on the skin.
//
// It is a grid over the face as seen from ahead.
type faceMap struct {
	// skin is where each place of the grid is on the head, in metres, and ahead
	// how far forward it is on the chart. Where there is no skin, ahead is less
	// than any number.
	skin  []maths.Vec
	ahead []float64
}

// The grid, in metres of the chart: how far it goes to either side, how low and
// how high, and how far apart its places are.
const (
	mapSide, mapLow, mapHigh = .081, 1.464, 1.644
	mapStep                  = .00075
	mapAcross                = int(2*mapSide/mapStep) + 1
	mapUp                    = int((mapHigh-mapLow)/mapStep) + 1
	// mapTorn is how far apart on the skin two places side by side on the grid
	// are when one is in front of the other, as at a nostril's edge.
	mapTorn = .0045
)

// theFaceMap is made once.
var theFaceMap = sync.OnceValues(func() (*faceMap, error) {
	known, err := theVisageSkin()
	if err != nil {
		return nil, err
	}
	usual, err := visage.New(visage.Person{})
	if err != nil {
		return nil, err
	}
	skin, err := usual.Skin(visageLevels)
	if err != nil {
		return nil, err
	}
	made := &faceMap{skin: make([]maths.Vec, mapAcross*mapUp),
		ahead: make([]float64, mapAcross*mapUp)}
	for i := range made.ahead {
		made.ahead[i] = math.Inf(-1)
	}
	for _, face := range skin.Faces {
		var chart, at [3]maths.Vec
		for i, corner := range face {
			chart[i], at[i] = known.chart[corner], skin.Points[corner].Scale(millimetre)
		}
		made.lay(chart, at)
	}
	return made, nil
})

// onMap is a place of the chart in steps of the grid.
func onMap(chart maths.Vec) (across, up float64) {
	return (chart.X + mapSide) / mapStep, (chart.Y - mapLow) / mapStep
}

// lay puts one triangle of the skin on the grid, over whatever lies behind it.
func (all *faceMap) lay(chart, at [3]maths.Vec) {
	var x, y [3]float64
	for i, corner := range chart {
		x[i], y[i] = onMap(corner)
	}
	area := (x[1]-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(y[1]-y[0])
	if area == 0 {
		return
	}
	for up := max(0, int(math.Ceil(min(y[0], y[1], y[2])))); up < mapUp &&
		float64(up) <= max(y[0], y[1], y[2]); up++ {
		for across := max(0, int(math.Ceil(min(x[0], x[1], x[2])))); across < mapAcross &&
			float64(across) <= max(x[0], x[1], x[2]); across++ {
			first := ((x[1]-float64(across))*(y[2]-float64(up)) -
				(x[2]-float64(across))*(y[1]-float64(up))) / area
			second := ((x[2]-float64(across))*(y[0]-float64(up)) -
				(x[0]-float64(across))*(y[2]-float64(up))) / area
			third := 1 - first - second
			const edge = -1e-9 // so that no place falls between two triangles
			ahead := first*chart[0].Z + second*chart[1].Z + third*chart[2].Z
			if number := up*mapAcross + across; min(first, second, third) >= edge &&
				ahead > all.ahead[number] {
				all.ahead[number] = ahead
				all.skin[number] = at[0].Scale(first).Add(at[1].Scale(second)).
					Add(at[2].Scale(third))
			}
		}
	}
}

// at is where a place of the chart is on the head, and how far it is behind the
// skin that is seen there, as the inside of a nostril is. It is not known away
// from the face, nor where the skin turns in under itself.
func (all *faceMap) at(chart maths.Vec) (skin maths.Vec, behind float64, known bool) {
	x, y := onMap(chart)
	if !(x >= 0 && y >= 0 && x < float64(mapAcross-1) && y < float64(mapUp-1)) {
		return maths.Vec{}, 0, false
	}
	across, up := math.Floor(x), math.Floor(y)
	first := int(up)*mapAcross + int(across)
	right, above := x-across, y-up
	ahead := 0.0
	for i, share := range [...]float64{(1 - right) * (1 - above), right * (1 - above),
		(1 - right) * above, right * above} {
		number := first + i%2 + i/2*mapAcross
		if math.IsInf(all.ahead[number], -1) ||
			all.skin[number].Sub(all.skin[first]).Len() > mapTorn {
			return maths.Vec{}, 0, false
		}
		skin = skin.Add(all.skin[number].Scale(share))
		ahead += share * all.ahead[number]
	}
	return skin, ahead - chart.Z, true
}
