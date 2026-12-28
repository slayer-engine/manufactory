package sailing

import (
	"fmt"
	"math"
)

// Rail is a line running the length of the hull on its starboard side. Its
// points are [along, out, up], bow to stern.
type Rail struct {
	Name   string
	Edge   bool
	Points [][3]float64
}

// The rails with names of their own: down the middle of the deck, along its
// edge, and along her foot. Those between are side-01 and on.
const (
	RailMiddle = "middle"
	RailEdge   = "deck-edge"
	RailKeel   = "keel"
)

// How the rails are laid.
const (
	railCount    = 28  // rails below the deck's edge, her foot among them
	stationCount = 62  // places along her that each rail has a point at
	stationLook  = 900 // pieces the places are shared out over
	// turnShare is how many metres of side one turn of a radian is worth when
	// the rails are shared out, and turnSoft the radius under which a turn is
	// too small to draw rails to.
	turnShare, turnSoft = .55, .35
)

// Rails are the lines the hull's skin is run through. They lie on her sections,
// closer together where a section turns, and slide along her with no jump.
func (hull *Hull) Rails() []Rail {
	rails := []Rail{{Name: RailMiddle}, {Name: RailEdge, Edge: true}}
	for i := 1; i < railCount; i++ {
		rails = append(rails, Rail{Name: fmt.Sprintf("side-%02d", i)})
	}
	rails = append(rails, Rail{Name: RailKeel})
	for _, along := range hull.stations() {
		// at the very tip there is no section, so take the one a hair aft
		half := hull.Section(max(along, hull.bow+tipLeast))
		rails[0].Points = append(rails[0].Points,
			[3]float64{along, 0, half[0].Up})
		for i, p := range shared(half) {
			rails[i+1].Points = append(rails[i+1].Points,
				[3]float64{along, p.Out, p.Up})
		}
	}
	return rails
}

// tipLeast is how far aft of the tip the first section is, in metres.
const tipLeast = .003

// shared is the places the rails take on a section, first the deck's edge and
// last the foot.
func shared(half []Point) []Point {
	long := make([]float64, len(half))
	for i := 1; i < len(half); i++ {
		step := math.Hypot(half[i].Out-half[i-1].Out, half[i].Up-half[i-1].Up)
		bend := 0.0
		if i+1 < len(half) {
			bend = math.Abs(turning(half[i-1], half[i], half[i+1]))
		}
		long[i] = long[i-1] + step*(1+turnShare*bend/(1+turnSoft*bend))
	}
	made := make([]Point, 0, railCount+1)
	whole, at := long[len(long)-1], 1
	for i := range railCount + 1 {
		want := whole * float64(i) / railCount
		for at < len(half)-1 && long[at] < want {
			at++
		}
		share := (want - long[at-1]) / (long[at] - long[at-1])
		made = append(made, Point{mixed(half[at-1].Out, half[at].Out, share),
			mixed(half[at-1].Up, half[at].Up, share)})
	}
	made[0], made[railCount] = half[0], half[len(half)-1]
	return made
}

// stations are the places along her that the rails have points at: close
// together at the tip of the bow and where the post turns, and wide apart along
// her middle.
func (hull *Hull) stations() []float64 {
	length := hull.stern - hull.bow
	step := length / stationLook
	gathered := make([]float64, stationLook+1)
	for i := range stationLook {
		along := hull.bow + (float64(i)+.5)*step
		gathered[i+1] = gathered[i] + step/hull.apart(along)
	}
	made := make([]float64, 0, stationCount)
	at := 1
	for i := range stationCount {
		want := gathered[stationLook] * float64(i) / (stationCount - 1)
		for at < stationLook && gathered[at] < want {
			at++
		}
		share := (want - gathered[at-1]) / (gathered[at] - gathered[at-1])
		made = append(made, hull.bow+(float64(at-1)+share)*step)
	}
	made[0], made[stationCount-1] = hull.bow, hull.stern
	return made
}

// apart is how far one station should be from the next, near a place, in shares
// that only matter against each other.
func (hull *Hull) apart(along float64) float64 {
	length := hull.stern - hull.bow
	const (
		wide  = .026 // of the length, along the middle of her
		tight = .007 // at a corner of the keel
		tip   = .0006
		grows = .22 // how fast it widens, going away from either
	)
	apart := min(wide*length, tip*length+grows*(along-hull.bow))
	if hull.keel.none {
		return apart
	}
	for _, corner := range []float64{hull.keel.heel, hull.keel.head} {
		apart = min(apart, tight*length+grows*math.Abs(along-corner))
	}
	return apart
}
