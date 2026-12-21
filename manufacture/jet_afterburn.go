package manufacture

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/scene/medium"
)

// The picked numbers of a display plume when its Afterburn gives
// none. They are the numbers the plume had when it was only on or
// off, kept so that `afterburner: true` draws as it always did.
const (
	// afterburnReach is how long a plume at full throttle is, in
	// diameters of the nozzle's exit, for the J58 and the A-12 that
	// carries it: 7.5, which is the 15 radii those two always drew.
	// Picked, 2026-12-03, by eye from photographs of afterburners at
	// night.
	//
	// The plain jet displays drew 14 radii, afterburnJetReach, and the
	// WS-110 12.5 metres from outlets of .67; each keeps its own full
	// throttle plume when Reach is nought.
	afterburnReach = 7.5
	// afterburnJetReach is how long the plain jet displays' plume is
	// at full throttle when Reach is nought, in diameters: 7, the 14
	// radii they drew before. Picked by the cockpit work, 2026-12-15,
	// to keep that picture.
	afterburnJetReach = 7.0
	// afterburnCells is how many shock cells that plume has.
	afterburnCells = 5
	// afterburnCore is how much of the plume's length its bright
	// core runs, the rest being halo alone.
	afterburnCore = 0.83
	// afterburnLeast is the share of its full length a plume keeps
	// at the least throttle that is lit at all.
	afterburnLeast = 0.25
	// afterburnDiameter is how many radii make a diameter. Defined.
	afterburnDiameter = 2.0
	// afterburnMostReach is the longest Reach that check accepts, in
	// diameters. Picked by the cockpit work, 2026-12-15: sixty, far
	// past any plume a picture needs.
	afterburnMostReach = 60.0
	// afterburnMostCells is the most Cells that check accepts. Picked
	// by the cockpit work, 2026-12-15: twenty-four, past which the
	// cells are thinner than a pixel.
	afterburnMostCells = 24
	// afterburnMostGlow is the largest Glow that check accepts. Picked
	// by the cockpit work, 2026-12-15: a thousand, a scene exposed
	// for noon.
	afterburnMostGlow = 1000.0
	// afterburnKnotRate is how fast the gas is carried aft by default,
	// in knot lengths a second: 9.6, which is .4 of a knot a frame at
	// twenty-four frames a second, between a quarter and a half, so the
	// eye follows a knot from frame to frame. A longer step aliases
	// and a shorter crawls. Picked by the plume work, 2026-12-16.
	//
	// The default Speed is twice this times a knot's length, the gas
	// being carried at half of Speed. An afterburning J58's exhaust is
	// recalled to leave at roughly a kilometre a second (recalled,
	// unchecked), which at twenty-four frames a second would cross the
	// whole plume in a frame; this is some ten metres a second.
	afterburnKnotRate = 9.6
	// afterburnTurbulence is how deep the knots cut when Turbulence
	// gives none: one, which cuts the sheath to nought in a trough
	// and the core's last cells to a twentieth. Picked by the plume
	// work, 2026-12-16, by eye. A Turbulence of nought is written as
	// a pointer to nought and is no knots at all.
	afterburnTurbulence = 1.0
	// afterburnSheath is how many times brighter the halo, the sheath
	// close round the core, is drawn than it was: three, so that it
	// is seen against a dusk sky. Picked by the plume work, 2026-12-16.
	afterburnSheath = 3.0
	// afterburnMostSpeed is the largest Speed that check accepts, in
	// metres a second. Picked by the plume work, 2026-12-16: three
	// thousand, past any exhaust of an engine in a picture.
	afterburnMostSpeed = 3000.0
	// afterburnMostTurbulence is the largest Turbulence that check
	// accepts: one, which cuts the halo to nought in a trough.
	// Defined by the comment of medium.Afterburner.
	afterburnMostTurbulence = 1.0
)

// errAfterburn is the refusal of an afterburn that cannot be drawn.
var errAfterburn = errors.New("manufacture: an afterburn that cannot " +
	"be drawn")

// errAfterburnView is the refusal of lit burners on a part of a display.
var errAfterburnView = errors.New("manufacture: afterburner requires a " +
	"complete display")

// Afterburn is how a jet display's burners are lit: what was a yes
// or a no, as numbers a set file can write. The zero value is unlit.
//
// Throttle is how hard the burners are lit, from nought, out, to
// one, full. Reach is how long the plume is at full throttle, in
// diameters of the nozzle's exit, and Cells how many shock cells,
// the Mach diamonds, its core has at full throttle; nought of
// either is the picked number, afterburnReach or afterburnCells.
//
// A plume at less than full throttle is shorter and dimmer and keeps
// its cells' spacing, so it shows fewer of them: its length is the
// full length times afterburnLeast plus the rest of one times the
// throttle, its cells the full count times that same share, rounded
// to the nearest and never fewer than one, and its glow the full
// glow times the throttle.
//
// Glow, when above nought, multiplies the brightness of halo and
// core alike, for a scene exposed for night or for noon; nought
// leaves it as picked.
//
// Speed is how fast the gas leaves the nozzle at full throttle, in
// metres a second; nought is the picked speed, twice afterburnKnotRate
// knot lengths a second, and the gas is slower at less throttle, by
// the throttle.
//
// Turbulence is how deep the gas's knots cut, from nought to one. It
// is a pointer: nil is the picked afterburnTurbulence, and a pointer
// to nought is steady gas with no knots. The halo, the sheath close
// round the core, is drawn afterburnSheath times as bright as the
// emission it had.
//
// Each engine's plume has a seed of its own, drawn from the
// display's seed, so no two plumes move alike.
type Afterburn struct {
	Throttle   float64
	Reach      float64
	Cells      int
	Glow       float64
	Speed      float64
	Turbulence *float64
}

// lit is whether the burners are lit at all: a throttle above
// nought.
func (burn Afterburn) lit() bool {
	return burn.Throttle > 0
}

// check is nil for an afterburn that can be drawn: a Throttle from
// nought to one, a Reach from nought to sixty diameters, Cells from
// nought to twenty-four, a Glow from nought to a thousand, a Speed
// from nought to three thousand, a Turbulence from nought to one, and
// all of them finite. Otherwise it says which is wrong and its value.
func (burn Afterburn) check() error {
	turbulence := 0.0
	if burn.Turbulence != nil {
		turbulence = *burn.Turbulence
	}
	for _, field := range []struct {
		name        string
		value, most float64
	}{
		{"Throttle", burn.Throttle, 1},
		{"Reach", burn.Reach, afterburnMostReach},
		{"Cells", float64(burn.Cells), afterburnMostCells},
		{"Glow", burn.Glow, afterburnMostGlow},
		{"Speed", burn.Speed, afterburnMostSpeed},
		{"Turbulence", turbulence, afterburnMostTurbulence},
	} {
		if math.IsNaN(field.value) || math.IsInf(field.value, 0) {
			return fmt.Errorf("%w: its %s is %v, not finite",
				errAfterburn, field.name, field.value)
		}
		if field.value < 0 || field.value > field.most {
			return fmt.Errorf("%w: its %s is %v, not from "+
				"nought to %v", errAfterburn, field.name,
				field.value, field.most)
		}
	}
	return nil
}

// reaching is the afterburn with its Reach, when it gives none, the
// number of diameters given: a kind's own full throttle plume.
func (burn Afterburn) reaching(diameters float64) Afterburn {
	if burn.Reach <= 0 {
		burn.Reach = diameters
	}
	return burn
}

// plume is the lengths and counts a nozzle's plume is made by at
// this afterburn: its whole length and its core's, in metres, for a
// nozzle of the exit radius given, its cells, and what its glow is
// multiplied by. An unlit afterburn gives noughts.
func (burn Afterburn) plume(exit float64) (reach, core float64,
	cells int, glow float64) {
	if !burn.lit() {
		return 0, 0, 0, 0
	}
	full, count, bright := burn.Reach, burn.Cells, burn.Glow
	if full <= 0 {
		full = afterburnReach
	}
	if count <= 0 {
		count = afterburnCells
	}
	if bright <= 0 {
		bright = 1
	}
	share := afterburnLeast + (1-afterburnLeast)*burn.Throttle
	reach = full * afterburnDiameter * exit * share
	cells = max(1, int(math.Round(float64(count)*share)))
	return reach, afterburnCore * reach, cells, bright * burn.Throttle
}

// motion is how the gas of a plume moves at this afterburn: the speed
// it leaves the nozzle at, in metres a second, and how deep its knots
// cut. A Speed of nought is the picked rate in knot lengths of the
// plume given, and a nil Turbulence is the picked one; the speed is
// that of full throttle times the throttle.
func (burn Afterburn) motion(plume medium.Afterburner) (speed,
	turbulence float64) {
	speed, turbulence = burn.Speed, afterburnTurbulence
	if speed <= 0 {
		speed = 2 * afterburnKnotRate * plume.Knot()
	}
	if burn.Turbulence != nil {
		turbulence = *burn.Turbulence
	}
	return speed * burn.Throttle, turbulence
}

// JetDisplayAfterburn is JetDisplayEffect with the burners lit as
// the afterburn says. An unlit afterburn is a display with no
// plumes, and JetDisplayEffect with its afterburner true is this
// with a Throttle of one and nothing else.
//
// A lit afterburn needs a complete display, as before, and one that
// does not check is an error. Every jet display kind with burners,
// the single engines and the aircraft alike, draws each of its
// plumes by Afterburn.plume.
func JetDisplayAfterburn(name, view string,
	burn Afterburn) (Kind, error) {
	if err := burn.check(); err != nil {
		return Kind{}, err
	}
	if burn.lit() && view != "" {
		return Kind{}, errAfterburnView
	}
	return jetDisplayKind(name, view, burn)
}
