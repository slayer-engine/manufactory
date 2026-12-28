package lightrig

import (
	"math"
	"time"
)

// ContactChannels is the lamps the contact pattern lights in each cell:
// red, green, blue and white, in that order.
const ContactChannels = 4

// Place is where a cell sits on the pattern, across and up, each from
// nought to one.
type Place func(cell int) (u, v float64)

// Contacts is the porcupine's sonar picture: three contacts and a
// calibration wave over a faint grid. Each cell is four lamps in a row.
// Its phase is Start, run on by one loop each Period; with no Period it
// stands at Start.
type Contacts struct {
	Cells  int
	Place  Place
	Start  float64
	Period time.Duration
}

// Fill writes the pattern's four levels for each cell.
func (contacts Contacts) Fill(levels []float64, at time.Duration) {
	clear(levels)
	phase := contacts.Phase(at)
	cells := min(contacts.Cells, len(levels)/ContactChannels)
	for cell := range cells {
		u, v := contacts.Place(cell)
		lit := contactLevels(u, v, phase)
		copy(levels[cell*ContactChannels:], lit[:])
	}
}

// Phase is how far round its loop the pattern is at a time. At nought it
// is Start as given.
func (contacts Contacts) Phase(at time.Duration) float64 {
	if contacts.Period <= 0 || at == 0 {
		return contacts.Start
	}
	phase := contacts.Start + at.Seconds()/contacts.Period.Seconds()
	return phase - math.Floor(phase)
}

// contactLevels is the red, green, blue and white levels at a place on
// the pattern and a phase of its loop. The numbers are the porcupine
// array's authored ones, unchanged.
func contactLevels(u, v, t float64) [ContactChannels]float64 {
	ang := 2 * math.Pi * t
	// Subtle background trace grid.
	lit := [ContactChannels]float64{0.01, 0.015, 0.035,
		0.06 + 0.10*(0.5+0.5*math.Sin((u*3.0+v*1.5)*math.Pi-ang))}
	threatLock(&lit, u, v, ang)
	whaleContact(&lit, u, v, ang)
	wakeStreak(&lit, u, v, ang)
	// Diagonal warm-amber -> hot-blue centre-tube calibration wave,
	// scrolling seamlessly.
	wrap := math.Mod((u+v)-t*2.0+4.0, 2.0)
	band := math.Min(wrap, 2.0-wrap)
	if band < 0.11 {
		lit[3] = max(lit[3], 1.0-band/0.11)
	}
	return lit
}

// threatLock is contact one: a crimson submarine threat-lock gliding
// with a pulsing white core.
func threatLock(lit *[ContactChannels]float64, u, v, ang float64) {
	tu := 0.28 + 0.10*math.Sin(ang)
	tv := 0.62 + 0.05*math.Cos(ang)
	d := math.Hypot((u-tu)/0.11, (v-tv)/0.16)
	if d >= 1.0 {
		return
	}
	k := 1.0 - d
	lit[0] = max(lit[0], 0.25+0.75*k)
	if d < 0.19+0.05*math.Sin(ang*2) {
		*lit = [ContactChannels]float64{1.0, 0.92, 0.90, 1.0}
	}
}

// whaleContact is contact two: an emerald-teal whale swimming along a
// curved track.
func whaleContact(lit *[ContactChannels]float64, u, v, ang float64) {
	tu := 0.66 - 0.11*math.Sin(ang)
	tv := 0.56 + 0.06*math.Sin(ang*2)
	d := math.Hypot((u-tu)/0.14, (v-tv-0.08*math.Sin(u*18-ang))/0.13)
	if d < 1.0 {
		k := 1.0 - d
		lit[1] = max(lit[1], 0.22+0.78*k)
		lit[2] = max(lit[2], 0.18+0.62*k)
	}
}

// wakeStreak is contact three: a cyan-blue cavitation wake sweeping the
// lower right.
func wakeStreak(lit *[ContactChannels]float64, u, v, ang float64) {
	wv := 0.28 + 0.05*math.Cos(ang)
	d := math.Hypot((u-0.52)/0.28, (v-wv-0.06*math.Sin(u*12+ang))/0.065)
	if d < 1.0 {
		k := 1.0 - d
		lit[2] = max(lit[2], 0.25+0.75*k)
		lit[1] = max(lit[1], 0.12+0.48*k)
	}
}
