package larder

import (
	"math"
	"strconv"
	"strings"

	"github.com/slayer-engine/scrith/maths/noise"
)

// The hand her own jars are labelled in: small letters made of a few strokes
// of a broad pen, leaning, no two set down quite alike. The strokes are in
// labels.yaml, seven to a tall letter's height.

// How the pen is held.
const (
	handTall  = 7.0  // a tall letter's height in the book's measure
	handLean  = .16  // how far it leans
	handNib   = .115 // the pen's width, of a tall letter's height
	handThin  = .34  // its narrowest stroke, of that
	handAngle = .70  // how the nib is held, in radians
	handSpace = .42  // a gap between words, of a tall letter's height
	handDrift = .16  // how far a letter strays from its line
)

// penned is a line written by hand.
func (by *printer) penned(one line, words string) ([]setLetter, float64) {
	var letters []setLetter
	colour := by.ink(one.Ink)
	scale, pen := one.High/handTall, 0.0
	for i, letter := range words {
		if letter == ' ' {
			pen += handSpace * one.High
			continue
		}
		glyph, known := by.book.Hand[string(letter)]
		if !known {
			by.fault("the hand has no %q: it writes small letters, figures "+
				"and a little punctuation", string(letter))
			return nil, 1
		}
		var strokes [][][2]float64
		drift := handDrift * (2*noise.Hash(uint64(letter), int64(i)) - 1)
		for _, row := range glyph.Strokes {
			strokes = append(strokes, by.leaning(row, pen, scale, drift))
		}
		letters = append(letters, func(at func([2]float64) [2]float64,
			fit float64) {
			for _, stroke := range strokes {
				moved := make([][2]float64, len(stroke))
				for k, p := range stroke {
					moved[k] = at(p)
				}
				by.proof.stroke(moved, nib(handNib*one.High*fit), colour)
			}
		})
		pen += (glyph.Wide + one.Space*handTall) * scale
	}
	return letters, max(pen, 1e-6)
}

// leaning reads a stroke, "0,1 2,3", and sets it down where the pen is.
func (by *printer) leaning(row string, pen, scale,
	drift float64) [][2]float64 {
	var stroke [][2]float64
	for _, word := range strings.Fields(row) {
		across, up, found := strings.Cut(word, ",")
		x, first := strconv.ParseFloat(across, 64)
		y, second := strconv.ParseFloat(up, 64)
		if !found || first != nil || second != nil {
			by.fault("a stroke %q", row)
			return nil
		}
		stroke = append(stroke, [2]float64{pen + scale*(x+handLean*y),
			scale * (y + drift)})
	}
	return smoothed(stroke, false)
}

// nib is a broad pen: wide across its edge and thin along it, and lighter as
// it leaves the paper.
func nib(wide float64) func(float64, [2]float64) float64 {
	return func(share float64, way [2]float64) float64 {
		across := math.Abs(math.Sin(math.Atan2(way[1], way[0]) - handAngle))
		lifted := 1 - .25*share*share*share
		return wide * (handThin + (1-handThin)*across) * lifted
	}
}
