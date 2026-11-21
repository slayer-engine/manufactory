package manufacture

import (
	"fmt"
	"math"

	"github.com/janearc/slayer/bioforms/skeleton"
	"github.com/janearc/slayer/maths"
)

// The body's main volume is swept along its axis, the line through the
// centra from the tip of the tail to the occiput and on along the skull.
// At each vertebra and each station of the skull the section is an
// ellipse as wide as the bones there are wide, and as high above and deep
// below the axis, with the soft tissue laid over them: muscle, blubber
// and skin. The thicknesses of blubber and skin are inside Fay 1985's
// "thick skin (2-4 cm) and blubber (1-15 cm)", as quoted in the COSEWIC
// Atlantic walrus report; the exact values are chosen.
const (
	// walrusSkinThickness is the skin over the body and the head.
	walrusSkinThickness = .03
	// walrusBlubberThickness is the blubber over the body and neck.
	walrusBlubberThickness = .10
	// walrusMuscleThickness is the muscle over the ribs and the spine.
	// Chosen.
	walrusMuscleThickness = .05
	// walrusNeckSkin is the skin of a bull's neck and shoulders: "up to 10
	// cm" (Wikipedia's Walrus page, no source given there). Chosen at .06.
	walrusNeckSkin = .06
	// walrusAxialStep is the spacing of the kernels the swept volume is
	// summed from, and walrusAxialSpread their reach along the axis as a
	// share of it: thick enough that the sum has no ripple and that, where
	// the axis bends, neighbouring kernels still overlap on the outside of
	// the bend.
	walrusAxialStep   = .03
	walrusAxialSpread = 3.
)

// walrusAxialWindow is how many stations either side the axis's direction
// is averaged over, so the sections turn gradually round a bend.
const walrusAxialWindow = 3

// walrusStation is the hide's section at one point of the axis: the point,
// the half width, and how far the hide lies above and below it.
type walrusStation struct {
	at                 maths.Vec
	wide, above, below float64
}

// walrusSoft is the soft tissue over a region's bones: to the side, over
// the back and under the belly or throat.
type walrusSoft struct {
	side, back, under float64
}

// walrusBodySoft, walrusNeckSoft and walrusHeadSoft are the soft tissue
// of each region. The head's is skin and a thin layer of
// muscle; the muzzle pads are built apart.
var (
	walrusBodySoft = walrusSoft{
		side:  walrusMuscleThickness + walrusBlubberThickness + walrusSkinThickness,
		back:  walrusMuscleThickness + walrusBlubberThickness + walrusSkinThickness,
		under: walrusBlubberThickness + walrusSkinThickness + .03,
	}
	walrusNeckSoft = walrusSoft{
		side:  .08 + walrusBlubberThickness + walrusNeckSkin,
		back:  .06 + walrusBlubberThickness + walrusNeckSkin,
		under: .02 + walrusBlubberThickness + walrusSkinThickness,
	}
	walrusHeadSoft = walrusSoft{side: .05, back: .05, under: .04}
)

// toward is the soft tissue share of the way from this to other, as the
// neck's thick skin gives way to the body's over the first ribs.
func (soft walrusSoft) toward(other walrusSoft, share float64) walrusSoft {
	mix := func(x, y float64) float64 { return x + (y-x)*share }
	return walrusSoft{side: mix(soft.side, other.side),
		back: mix(soft.back, other.back), under: mix(soft.under, other.under)}
}

// The neck and the tail are not sized vertebra by vertebra: a section
// there is eased between its neighbours, the chest and the back of the
// skull for the neck, the sacrum and a small tip for the tail, so that
// the outline runs on without a step. Sizing each neck vertebra on its
// own made the neck wider than the front of the chest and left a collar
// round its base; sizing the tail on its own left a step at the hip.
const (
	// walrusNeckFullness is how long a bull's neck keeps the girth of its
	// chest before it narrows to the head: the power of the ease. Chosen.
	walrusNeckFullness = 1.6
	// walrusSmoothPasses is how many times the sections are averaged with
	// their neighbours, a quarter, a half and a quarter, to round any
	// step left between regions.
	walrusSmoothPasses = 2
)

// walrusTailTip is the section at the tip of the tail, the hide over the
// last vertebra. Chosen.
var walrusTailTip = walrusStation{wide: .06, above: .05, below: .05}

// walrusStations is the hide's sections along the axis at rest, from the
// tip of the tail to the snout.
func walrusStations(body *walrusBones) []walrusStation {
	sacrum := walrusVertebraStation(body, "sacral", walrusSacralCount,
		.17, .20, walrusBodySoft)
	stations := walrusTailStations(body, sacrum)
	for n := walrusSacralCount; n >= 1; n-- {
		stations = append(stations, walrusVertebraStation(body, "sacral", n,
			.17, .20, walrusBodySoft))
	}
	for n := walrusLumbarCount; n >= 1; n-- {
		share := float64(n-1) / float64(walrusLumbarCount-1)
		stations = append(stations, walrusVertebraStation(body, "lumbar", n,
			.22+.08*(1-share), .26+.12*(1-share), walrusBodySoft))
	}
	for n := walrusThoracicCount; n >= 1; n-- {
		stations = append(stations, walrusChestStation(body, n))
	}
	head := walrusHeadStations(body)
	stations = append(stations,
		walrusNeckStations(body, stations[len(stations)-1], head[0])...)
	return append(walrusSmoothed(stations), head...)
}

// walrusTailStations is the sections at the tail's vertebrae, tip first,
// eased from the sacrum's down to the tip's.
func walrusTailStations(body *walrusBones, sacrum walrusStation) []walrusStation {
	var stations []walrusStation
	for n := walrusCaudalCount; n >= 1; n-- {
		at, _, _, _ := walrusVertebraOf(body, "caudal", n)
		share := maths.Smooth(0, 1, float64(n)/float64(walrusCaudalCount))
		stations = append(stations, walrusBetween(at, sacrum, walrusTailTip, share))
	}
	return stations
}

// walrusNeckStations is the sections at the neck's vertebrae, from the
// seventh to the atlas, eased from the chest's to the back of the skull's,
// keeping the chest's girth a long way up the neck.
func walrusNeckStations(body *walrusBones, chest,
	skull walrusStation) []walrusStation {
	var stations []walrusStation
	for n := walrusCervicalCount; n >= 1; n-- {
		at, _, _, _ := walrusVertebraOf(body, "cervical", n)
		share := float64(walrusCervicalCount+1-n) / float64(walrusCervicalCount+1)
		stations = append(stations, walrusBetween(at, chest, skull,
			math.Pow(share, walrusNeckFullness)))
	}
	return stations
}

// walrusBetween is a section at at, share of the way from a's sizes to
// b's.
func walrusBetween(at maths.Vec, a, b walrusStation, share float64) walrusStation {
	mix := func(x, y float64) float64 { return x + (y-x)*share }
	return walrusStation{at: at, wide: mix(a.wide, b.wide),
		above: mix(a.above, b.above), below: mix(a.below, b.below)}
}

// walrusSmoothed is the sections with their sizes averaged with their
// neighbours' walrusSmoothPasses times; the end sections keep theirs.
func walrusSmoothed(stations []walrusStation) []walrusStation {
	for pass := 0; pass < walrusSmoothPasses; pass++ {
		next := append([]walrusStation{}, stations...)
		for i := 1; i+1 < len(stations); i++ {
			a, b, c := stations[i-1], stations[i], stations[i+1]
			next[i].wide = .25*a.wide + .5*b.wide + .25*c.wide
			next[i].above = .25*a.above + .5*b.above + .25*c.above
			next[i].below = .25*a.below + .5*b.below + .25*c.below
		}
		stations = next
	}
	return stations
}

// walrusVertebraStation is the section at one vertebra: inner half width
// and depth below the centrum (chosen, for the organs and muscles there),
// the neural spine above, and the region's soft tissue over all.
func walrusVertebraStation(body *walrusBones, region string, number int,
	wide, below float64, soft walrusSoft) walrusStation {
	at, radius, spine, reach := walrusVertebraOf(body, region, number)
	return walrusStation{at: at, wide: wide + reach*.3 + soft.side,
		above: radius*.8 + spine + soft.back, below: below + soft.under}
}

// walrusVertebraOf is the middle of the vertebra of that region and
// number, and its radius, neural spine and transverse reach.
func walrusVertebraOf(body *walrusBones, region string,
	number int) (maths.Vec, float64, float64, float64) {
	piece, _ := body.forms[fmt.Sprintf("%s %d", region, number)].(skeleton.Centrum)
	line := piece.Middle()
	radius, spine, reach := piece.Sizes()
	return line[0].Add(line[1]).Scale(.5), radius, spine, reach
}

// walrusChestStation is the section at one thoracic vertebra: as wide as
// its ribs and as deep as the breastbone under it.
func walrusChestStation(body *walrusBones, number int) walrusStation {
	const breast = -.33
	at, radius, spine, _ := walrusVertebraOf(body, "thoracic", number)
	soft := walrusNeckSoft.toward(walrusBodySoft,
		maths.Smooth(1, 4, float64(number)))
	return walrusStation{at: at, wide: walrusRibHalf(number) + soft.side,
		above: radius*.8 + spine + soft.back,
		below: at.Y - breast + soft.under}
}

// walrusHeadStations is the sections along the skull, from the condyle to
// the snout: as wide as the braincase or the cheek arches, as high as the
// skull and as deep as the lower jaw.
func walrusHeadStations(body *walrusBones) []walrusStation {
	frame := walrusSkullOf(body)
	var stations []walrusStation
	for _, t := range []float64{0, .15, .3, .45, .6, .75, .9, 1} {
		drop := walrusProfileAt(t, 3)
		wide := walrusProfileAt(t, 1)
		if t >= .3 && t <= .7 {
			wide = math.Max(wide, .17)
		}
		jaw := walrusProfileAt(t, 2) + drop
		if t >= .22 {
			jaw = math.Max(jaw, .19+.035)
		}
		soft := walrusHeadSoft
		stations = append(stations, walrusStation{at: frame.at(t, 0, 0),
			wide: wide + soft.side, above: walrusProfileAt(t, 2) - drop + soft.back,
			below: jaw + soft.under})
	}
	return stations
}

// walrusAxialMasses is the swept volume as kernels a step apart along the
// axis, each an ellipsoid set square to the axis there. The kernels'
// strengths are scaled so that their sum peaks at one on the axis, so the
// hide lies at each station's own half sizes.
func walrusAxialMasses(stations []walrusStation) []walrusMass {
	reach := walrusReach(1)
	along := walrusAxialStep * walrusAxialSpread
	strength := walrusAxialStep / (along * math.Sqrt(math.Pi/walrusFalloff))
	var masses []walrusMass
	total := walrusAxisLength(stations)
	for s := 0.; s <= total; s += walrusAxialStep {
		station, tangent := walrusStationAt(stations, s)
		up := maths.V(0, 1, 0)
		normal := up.Sub(tangent.Scale(up.Dot(tangent))).Unit()
		side := tangent.Cross(normal)
		offset := (station.above - station.below) / 2
		half := (station.above + station.below) / 2
		radius := [3]float64{along, half / reach, station.wide / reach}
		masses = append(masses, walrusMass{
			centre:   station.at.Add(normal.Scale(offset)),
			axes:     [3]maths.Vec{tangent, normal, side},
			radius:   radius,
			strength: strength,
			cutoff:   walrusCutoff * math.Max(radius[1], radius[2]),
		})
	}
	return masses
}

// walrusAxisLength is the length of the axis through the stations.
func walrusAxisLength(stations []walrusStation) float64 {
	total := 0.
	for i := 1; i < len(stations); i++ {
		total += stations[i].at.Sub(stations[i-1].at).Len()
	}
	return total
}

// walrusStationAt is the section s along the axis, eased between the two
// stations either side, and the axis's direction there, averaged over the
// neighbouring pieces so the sections turn smoothly round a bend.
func walrusStationAt(stations []walrusStation, s float64) (walrusStation, maths.Vec) {
	last := len(stations) - 1
	for i := 0; i < last; i++ {
		piece := stations[i+1].at.Sub(stations[i].at)
		length := piece.Len()
		if s > length && i < last-1 {
			s -= length
			continue
		}
		share := math.Max(0, math.Min(1, s/length))
		ease := maths.Smooth(0, 1, share)
		a, b := stations[i], stations[i+1]
		mixed := walrusStation{at: a.at.Add(piece.Scale(share)),
			wide:  a.wide + (b.wide-a.wide)*ease,
			above: a.above + (b.above-a.above)*ease,
			below: a.below + (b.below-a.below)*ease}
		before := stations[max(0, i-walrusAxialWindow)].at
		after := stations[min(last, i+1+walrusAxialWindow)].at
		tangent := piece.Unit().Scale(2).
			Add(b.at.Sub(before).Unit().Scale(1 - share)).
			Add(after.Sub(a.at).Unit().Scale(share))
		return mixed, tangent.Unit()
	}
	return stations[last], stations[last].at.Sub(stations[last-1].at).Unit()
}
