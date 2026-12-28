package clothing

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// patch is a strip of cloth laid on the trunk: its middle angle at a share
// of its height, its width, its ends and how far it stands off.
type patch struct {
	angle                  func(v float64) float64
	wide, low, high, proud float64
	thickness              float64
}

// trim is the pocket welts, the back seam and the vent's overlap.
func (made *tailor) trim() error {
	slash := func(sign float64) func(float64) float64 {
		return func(v float64) float64 { return sign * (.90 - .16*v) }
	}
	still := func(angle float64) func(float64) float64 {
		return func(float64) float64 { return angle }
	}
	for _, one := range []patch{
		{slash(1), .030, .915, 1.040, .0055, .0045},
		{slash(-1), .030, .915, 1.040, .0055, .0045},
		{still(math.Pi), .007, .862, 1.395, .0022, .0022},
		{still(math.Pi + .10), .042, hemHeight, .868, .0058, .0050},
	} {
		cloth := draw(48, 11, func(u, v float64) maths.Vec {
			y := one.low + (one.high-one.low)*v
			angle := one.angle(v)
			across := (u - .5) * one.wide / made.table.at(angle, y)
			return made.on(angle+across, y, one.proud)
		})
		if err := made.lay(cloth, one.thickness); err != nil {
			return err
		}
	}
	return nil
}

// The buttons' places: either side of the middle line, at these heights.
const buttonAside = .060

// buttonRows are the four heights the buttons are sewn at.
var buttonRows = [4]float64{1.165, 1.070, .975, .880}

// buttons sews two columns of four on the lapped front.
func (made *tailor) buttons() error {
	brass := &thing.Material{Name: BrassName, Colour: maths.RGB(.62, .44, .14),
		Gloss: .9, Satin: .22, Metal: &thing.Metal{
			N: [3]float64{.45, .55, 1.10}, K: [3]float64{3.3, 2.5, 1.9}}}
	thread := &thing.Material{Name: ThreadName, Colour: maths.RGB(.10, .085, .055), Satin: .8}
	lift := made.coat.Thickness * 1.15
	for _, y := range buttonRows {
		for _, x := range [2]float64{buttonAside, -buttonAside} {
			angle := 0.0
			for range 8 {
				angle = math.Asin(x / (made.table.at(angle, y) + lift))
			}
			at := made.on(angle, y, lift)
			right := made.on(angle+.04, y, lift).Sub(made.on(angle-.04, y, lift))
			up := made.on(angle, y+.012, lift).Sub(made.on(angle, y-.012, lift))
			one, err := button(at, right.Cross(up).Unit(), brass, thread)
			if err != nil {
				return err
			}
			made.made = append(made.made, one...)
		}
	}
	return nil
}
