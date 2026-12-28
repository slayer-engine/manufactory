package briar

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// girth is the stem's half width and half height a share of the way along.
type girth struct{ share, wide, high float64 }

// stemGirths is the stem from the band to its button, in metres for a bowl
// as wide as the photograph's: round, then flattening, then the raised
// button. Picked off the photograph.
var stemGirths = []girth{
	{0, .0086, .0086}, {.12, .0086, .0084}, {.35, .0076, .0064},
	{.60, .0071, .0046}, {.80, .0072, .0031}, {.935, .0074, .0025},
	{.95, .0083, .0034}, {.985, .0083, .0034}, {1, .0078, .0029},
}

// The stem's fineness and its end; picked.
const (
	stemAround = 96
	stemRows   = 240
	capRows    = 24
	slotWide   = .0052 // m, half the slot's width
	slotHigh   = .0008 // m, half its height
	slotDeep   = .0030
	squared    = 2.4 // the section's power past the band: two is an ellipse
)

// girthAt is the stem's half width and height at a share of its length.
func girthAt(share, scale float64) (wide, high float64) {
	for i := 1; i < len(stemGirths); i++ {
		a, b := stemGirths[i-1], stemGirths[i]
		if share <= b.share {
			t := (share - a.share) / (b.share - a.share)
			return scale * (a.wide + (b.wide-a.wide)*t),
				scale * (a.high + (b.high-a.high)*t)
		}
	}
	last := stemGirths[len(stemGirths)-1]
	return scale * last.wide, scale * last.high
}

// around is a place on a section: a squared ellipse, power two where the
// stem leaves the band and flatter toward the bite.
func around(turn, share, wide, high float64) (across, up float64) {
	power := 2 + (squared-2)*min(share*2, 1)
	sin, cos := math.Sincos(turn)
	soft := func(v float64) float64 {
		return math.Copysign(math.Pow(math.Abs(v), 2/power), v)
	}
	return wide * soft(sin), high * soft(cos)
}

// section is one ring of the stem, shrunk toward its middle by inset and
// pushed back along the stem by deep.
func (at layout) section(share, inset float64,
	deep func(across, up float64) float64) []maths.Vec {
	middle, along := at.stem(share)
	upright := along.Cross(maths.XAxis)
	if upright.Y < 0 {
		upright = upright.Neg()
	}
	scale := at.spec.BowlWidth / photoWidth
	wide, high := girthAt(share, scale)
	places := make([]maths.Vec, stemAround)
	for k := range places {
		turn := 2 * math.Pi * float64(k) / stemAround
		across, up := around(turn, share, wide*inset, high*inset)
		p := middle.Add(maths.XAxis.Scale(across)).Add(upright.Scale(up))
		if deep != nil {
			p = p.Sub(along.Scale(deep(across, up)))
		}
		places[k] = p.Sub(at.button)
	}
	return places
}

// Section is one section across a stem: its middle, the way along its flat, and
// half its width and its height, in the pipe's own space and in metres.
type Section struct {
	Middle, Side maths.Vec
	Wide, High   float64
}

// Bite is the stem of a pipe for whoever closes a mouth on it, as sections from
// the end of the button out to the band.
func Bite(spec Spec) []Section {
	const count = 60
	at := lay(spec)
	made := make([]Section, count+1)
	for i := range made {
		share := 1 - float64(i)/count
		middle, _ := at.stem(share)
		wide, high := girthAt(share, spec.BowlWidth/photoWidth)
		made[i] = Section{middle.Sub(at.button), maths.XAxis, wide, high}
	}
	return made
}

// Round is a round part of a pipe, cut square at its ends, and half its width, in
// the pipe's own space and in metres.
type Round struct {
	Foot, Top maths.Vec
	Thick     float64
}

// Rounds is the bowl at its widest, and the shank with its band: what a beard
// lies against.
func Rounds(spec Spec) []Round {
	at := lay(spec)
	band := at.joint.Add(at.rise.Scale(collarHalf))
	return []Round{
		{at.button.Neg(), maths.V(0, spec.BowlHeight, 0).Sub(at.button), spec.BowlWidth / 2},
		{at.root.Sub(at.button), band.Sub(at.button),
			jointRadius*spec.BowlWidth + collarProud + collarBelly},
	}
}

// slot is how deep the end of the button is cut at a place on it.
func slot(across, up float64) float64 {
	far := math.Pow(across/slotWide, 4) + math.Pow(up/slotHigh, 2)
	return slotDeep * math.Max(0, 1-far*far)
}

// mouthpiece is the stem as one closed skin, its end rounded in to a slot.
func (at layout) mouthpiece() sheet {
	start, _ := at.stem(0)
	rows := [][]maths.Vec{{start.Sub(at.button)}}
	for i := range stemRows + 1 {
		rows = append(rows, at.section(float64(i)/stemRows, 1, nil))
	}
	for i := 1; i < capRows; i++ {
		inset := 1 - float64(i)/capRows
		rows = append(rows, at.section(1, inset, slot))
	}
	end, along := at.stem(1)
	rows = append(rows, []maths.Vec{
		end.Sub(along.Scale(slotDeep)).Sub(at.button)})
	return stitch(rows, false)
}
