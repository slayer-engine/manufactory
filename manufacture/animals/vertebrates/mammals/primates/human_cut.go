package primates

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/barber"
	"github.com/slayer-engine/manufactory/bioforms/hair"
	"github.com/slayer-engine/scrith/maths"
)

// CutHair is a haircut on somebody who has a head of their own.
type CutHair struct {
	barber.Wear
	// Line moves the reference hairline.
	Line Hairline
	// Seed is what the hairline's own unevenness is drawn from.
	Seed uint64
}

// BarbersHead is the person as a barber finds them: at rest, with the hairline
// where Line has it.
func (human *Human) BarbersHead(line Hairline, seed uint64) (*barber.Head, error) {
	if human.worn == nil {
		return nil, fmt.Errorf("adult human: a haircut needs a head " +
			"of the person's own, which is WithVisage, or head: in the book")
	}
	if !line.valid() {
		return nil, fmt.Errorf("adult human: no hairline goes so far")
	}
	onEar, err := human.onEar()
	if err != nil {
		return nil, err
	}
	places := human.worn.head.Landmarks()
	return &barber.Head{
		Surface: hair.Surface{Points: human.points, Chart: human.chart,
			Faces: human.faces},
		Ear: onEar,
		Edge: func(chart maths.Vec) float64 {
			if besideEar(chart) {
				return -1
			}
			return line.edge(chart, seed).depth + napeLower*atNape(chart) +
				sideburn*byEar(chart) + rounds*atTemple(chart)
		},
		Eyes: fromVisage(maths.Vec{}).Y,
		Brow: fromVisage(places["left-brow-peak"]).Y,
		Chin: fromVisage(places["chin-low"]).Y,
	}, nil
}

// onEar says which faces are on an ear of a head of one's own. The mesh keeps
// the skin round an ear with it, and hair grows on that.
func (human *Human) onEar() (func(face int) bool, error) {
	known, err := theVisageSkin()
	if err != nil {
		return nil, err
	}
	const groove = 1 - onRing // the ring behind the ear, and all inside it
	return func(face int) bool {
		if face < human.earFaces[0] || face >= human.earFaces[1] {
			return false
		}
		for _, corner := range human.faces[face] {
			if known.ear[human.worn.from[corner]] < groove {
				return false
			}
		}
		return true
	}, nil
}

// besideEar says whether a place of the chart is so near an ear of a head of
// one's own that its skin is bare.
func besideEar(chart maths.Vec) bool {
	const round, high = 1.93, 1.5465 // where its middle is, radians and metres
	const wide, tall = .24, .037     // half of it, and a little over
	return math.Hypot((roundFront(chart)-round)/wide, (chart.Y-high)/tall) < 1
}

// How much lower the hair of a head of one's own grows than the reference's, in
// metres of the chart: at the back of the neck, to the level of the lobes and
// past it, and in front of each ear. The reference's runs level to the side of
// the skull and falls there; at the temples this takes the corner off it.
const (
	napeLower = .034
	sideburn  = .042
	rounds    = .017
)

// roundFront is how far round from the front a place of the chart is, in
// radians.
func roundFront(chart maths.Vec) float64 {
	return math.Atan2(math.Abs(chart.X), chart.Z-.010)
}

// byEar is how near a place of the chart is to the strip in front of an ear. It
// comes to it from the temple in a long slope, and not down a wall.
func byEar(chart maths.Vec) float64 {
	const strip, behind, ahead = 1.60, .14, .44 // radians round from the front
	off := roundFront(chart) - strip
	if off > 0 {
		return bell(off / behind)
	}
	return bell(off / ahead)
}

// atTemple is how near a place of the chart is to the temple, where a hairline
// comes down from the forehead in a curve.
func atTemple(chart maths.Vec) float64 {
	const middle, half = 1.02, .36 // radians round from the front
	return bell((roundFront(chart) - middle) / half)
}

// atNape is how far round to the back of the neck a place of the chart is.
func atNape(chart maths.Vec) float64 {
	const from, to = .15, .75 // cosines from the middle of the back
	away := maths.V(chart.X, 0, chart.Z-.010).Unit()
	return maths.Smooth(from, to, -away.Z)
}

// layers are the haircut's own, on a person.
func (cut CutHair) layers(human *Human) ([]hair.Layer, error) {
	head, err := human.BarbersHead(cut.Line, cut.Seed)
	if err != nil {
		return nil, err
	}
	return cut.Wear.Layers(head)
}

// barbered is a style with its scalp hair cut: the old scalp's hairline stays,
// the brows take the colour of what grows, and the lashes are for a close look.
func (groom Grooming) barbered(style *HumanHair, seed uint64) error {
	brows, err := groom.Cut.Brows()
	if err != nil {
		return err
	}
	cut := &CutHair{Wear: *groom.Cut, Seed: seed}
	if cut.Wear.Seed == 0 {
		cut.Wear.Seed = seed
	}
	if style.Scalp != nil {
		cut.Line = style.Scalp.Line
	}
	style.Scalp, style.Cut = nil, cut
	if style.Eyebrows != nil {
		const fine = .000036 // metres, for brows that are seen close
		made := *style.Eyebrows.Material
		made.Name, made.Colour = "eyebrow hair of its own colour", brows
		style.Eyebrows.Material, style.Eyebrows.Radius = &made, fine
	}
	if lashes := style.Eyelashes; lashes != nil && lashes.Lower != nil {
		// down, or they stand out level like spikes
		lashes.Lower.Curl, lashes.Lower.Laid = .8, .45
	}
	return nil
}
