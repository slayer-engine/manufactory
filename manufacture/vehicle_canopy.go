package manufacture

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/slayer-engine/scrith/maths"
)

// vehicleCanopy is a bubble of glass on a body, from the few numbers a side
// view gives. It becomes an ordinary body, whose glass leaves the skin
// upright and is one curve from the windscreen's foot to its tail. Lengths
// are metres in the vehicle's frame.
type vehicleCanopy struct {
	// Body is what the glass stands on, a body written above it.
	Body string `yaml:"body"`
	// From and To are where the glass begins and ends along the vehicle,
	// and Peak where it is highest.
	From float64 `yaml:"from"`
	To   float64 `yaml:"to"`
	Peak float64 `yaml:"peak"`
	// Top is the height of the glass at its highest.
	Top float64 `yaml:"top"`
	// Wide is half its width at its widest, where it meets the body.
	Wide float64 `yaml:"wide"`
	// Screen and Tail are how full the curve is before the peak and after:
	// 1 is a straight slope, 2 a round one, and between them is a fighter's
	// windscreen. Left out, they are 1.7 and 1.8.
	Screen float64 `yaml:"screen,omitempty"`
	Tail   float64 `yaml:"tail,omitempty"`
	// Crown is how flat the glass is across its top: 2, left out, is round.
	Crown float64 `yaml:"crown,omitempty"`
}

const (
	canopyStations = 9    // sections before the peak, and as many after
	canopyTip      = .012 // what the glass keeps of its height at an end
	canopyRoot     = .45  // how much of its height it goes on under the skin
	canopyBlunt    = .8   // how much fuller it is in plan than in profile
)

var errCanopy = errors.New("a canopy needs canopy: {body, from, peak, to, " +
	"top, wide}, with from before peak before to, and screen, tail and crown " +
	"from 1 to 6")

// rise is a curve from nought to one that is level at one, by how full it
// is: 1 is a straight line and 2 a quarter of an ellipse.
func rise(share, full float64) float64 {
	return math.Pow(1-math.Pow(1-share, full), 1/full)
}

// addCanopy adds a canopy as the body it stands for.
func (row *vehicleProfile) addCanopy(spec vehiclePartSpec) error {
	says := spec.Canopy
	if says == nil {
		return errCanopy
	}
	screen, tail, crown := says.Screen, says.Tail, says.Crown
	for _, one := range []struct {
		value *float64
		plain float64
	}{{&screen, 1.7}, {&tail, 1.8}, {&crown, 2}} {
		if *one.value == 0 {
			*one.value = one.plain
		}
		if !(*one.value >= 1 && *one.value <= 6) {
			return errCanopy
		}
	}
	if !(says.From < says.Peak && says.Peak < says.To && says.Wide > 0) {
		return errCanopy
	}
	body, frame, err := row.host(says.Body)
	if err != nil {
		return fmt.Errorf("canopy body: %w", err)
	}
	view := cockpitView{body: body, bodyFrame: frame}
	spec.Shape, spec.Sections = "body", nil
	place := func(share, full, end float64) error {
		z := end + (says.Peak-end)*share
		big := max(canopyTip, rise(share, full))
		// seen from above the glass is blunter than it is from the side
		wide := says.Wide * max(canopyTip, rise(share, full+canopyBlunt))
		foot, found := view.deck(z, wide)
		if !found {
			return fmt.Errorf("the body %q is not under the glass at z %g",
				says.Body, z)
		}
		peak, _ := view.deck(z, 0)
		high := says.Top - foot
		if says.Top <= peak {
			return fmt.Errorf("the canopy's top, %g, is under the body's "+
				"at z %g, which is %.2f high", says.Top, z, peak)
		}
		spec.Sections = append(spec.Sections, []float64{z, wide,
			foot - canopyRoot*high*big, foot + high*big})
		return nil
	}
	for i := range canopyStations {
		// close together at the foot, where the curve is steep
		share := 1 - math.Cos(math.Pi/2*float64(i)/canopyStations)
		if err := place(share, screen, says.From); err != nil {
			return err
		}
	}
	for i := canopyStations; i >= 0; i-- {
		share := 1 - math.Cos(math.Pi/2*float64(i)/canopyStations)
		if err := place(share, tail, says.To); err != nil {
			return err
		}
	}
	waist, round := canopyRoot/(1+canopyRoot), 2.0
	spec.CrossSection = []vehicleCross{{Top: &crown, Bottom: &round,
		Side: &round, Waist: &waist}}
	spec.Ends = []string{endRound, endRound}
	before := len(row.parts)
	if err := row.add(spec); err != nil {
		return err
	}
	for i := range row.parts[before:] {
		item := &row.parts[before+i]
		box, err := item.localBounds()
		if err != nil {
			return err
		}
		row.bounds = enclosing(row.bounds, row.ride(item, says.Body,
			transformed(item.handed(box), item.frame)))
	}
	return nil
}

// deck is how high the body's skin is at a place across it, on the
// starboard side and over its waist.
func (view cockpitView) deck(z, across float64) (float64, bool) {
	side := view.sides(z)[1]
	if side == nil {
		return 0, false
	}
	return heightAcross(side, across), true
}

// heightAcross is how high a skin's upper starboard side is, so far across.
// Farther out than the skin goes, it is the height of its waist.
func heightAcross(side []maths.Vec, across float64) float64 {
	// from the top out to the waist, the first place as far out as asked
	waist := len(side) / 2
	i := sort.Search(waist, func(i int) bool { return side[i].X >= across })
	if i == 0 {
		return side[0].Y
	}
	if i == waist && side[waist].X <= across {
		return side[waist].Y
	}
	a, b := side[i-1], side[i]
	if b.X <= a.X {
		return b.Y
	}
	return a.Y + (b.Y-a.Y)*(across-a.X)/(b.X-a.X)
}
