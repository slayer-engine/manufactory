// Package barber cuts and dresses the hair of a head: it knows haircuts, and
// leaves the strands themselves to package hair. A cut, the way it is worn, a
// texture and a colourway are words, and each is a row of a book of data.
package barber

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// mm is a millimetre in metres. The books are in millimetres, and everything
// worked out from them in metres.
const mm = .001

// Cut is one haircut, as cuts.yaml has it. That file says what each number is.
type Cut struct {
	Says string `yaml:"says"`
	// Texture, Worn and Parting are the usual words for it.
	Texture string  `yaml:"texture"`
	Worn    string  `yaml:"worn"`
	Parting string  `yaml:"parting"`
	Lengths Lengths `yaml:"lengths"`
	Line    *Line   `yaml:"line"`
	Fringe  *Fringe `yaml:"fringe"`
	Rim     float64 `yaml:"rim"`
	Blunt   float64 `yaml:"blunt"`
	Fade    float64 `yaml:"fade"`
	Lift    float64 `yaml:"lift"`
	Body    float64 `yaml:"body"`
	Turn    float64 `yaml:"turn"`
	Open    float64 `yaml:"open"`
}

// Lengths are how much hair each section is left with, in millimetres.
// Nought grows until the line cuts it.
type Lengths struct {
	Top   float64 `yaml:"top"`
	Crown float64 `yaml:"crown"`
	Side  float64 `yaml:"side"`
	Lock  float64 `yaml:"lock"`
	Back  float64 `yaml:"back"`
	Nape  float64 `yaml:"nape"`
}

// Line is where hanging ends are cut, in millimetres under the chin.
type Line struct {
	Front float64 `yaml:"front"`
	Side  float64 `yaml:"side"`
	Back  float64 `yaml:"back"`
}

// Fringe is the hair cut to lie on the forehead.
type Fringe struct {
	Long   float64 `yaml:"long"`
	Line   float64 `yaml:"line"`
	Wide   float64 `yaml:"wide"`
	Deep   float64 `yaml:"deep"`
	Arch   float64 `yaml:"arch"`
	Parted bool    `yaml:"parted"`
	Sweep  float64 `yaml:"sweep"`
}

// Lengths of hair, in millimetres: shaved is the least a cut leaves, uncut the
// most that grows before anybody cuts it.
const (
	shaved = 1
	uncut  = 900
)

// limit is a number of a row, and the least and the most it may be.
type limit struct {
	name               string
	value, least, most float64
}

// within says which of some numbers is out of its range.
func within(limits []limit) error {
	for _, one := range limits {
		if !(one.value >= one.least && one.value <= one.most) {
			return fmt.Errorf("%s is %g, and must be %g to %g", one.name,
				one.value, one.least, one.most)
		}
	}
	return nil
}

// all are the lengths by section, for whoever goes through them.
func (lengths Lengths) all() []limit {
	return []limit{
		{"top", lengths.Top, shaved, uncut},
		{"crown", lengths.Crown, shaved, uncut},
		{"side", lengths.Side, shaved, uncut},
		{"lock", lengths.Lock, shaved, uncut},
		{"back", lengths.Back, shaved, uncut},
		{"nape", lengths.Nape, shaved, uncut},
	}
}

// check refuses a cut that no barber could give.
func (cut Cut) check() error {
	if cut.Says == "" {
		return fmt.Errorf("it does not say what it is known by")
	}
	for _, one := range cut.Lengths.all() {
		if one.value == 0 && cut.Line != nil {
			continue
		}
		if one.value == 0 {
			return fmt.Errorf("%s has no length and no line to be cut to", one.name)
		}
		if err := within([]limit{one}); err != nil {
			return err
		}
	}
	if err := cut.Line.check(); err != nil {
		return err
	}
	if err := cut.Fringe.check(); err != nil {
		return err
	}
	return within([]limit{{"blunt", cut.Blunt, 0, 1}, {"fade", cut.Fade, 1, 90},
		{"rim", cut.Rim, 0, 60}, {"lift", cut.Lift, 0, 85}, {"body", cut.Body, 0, 90},
		{"turn", cut.Turn, -1, 1}, {"open", cut.Open, 0, 1}})
}

// check refuses a line above the ears or under the waist.
func (line *Line) check() error {
	if line == nil {
		return nil
	}
	const highest, lowest = -90, 560
	return within([]limit{{"line's front", line.Front, highest, lowest},
		{"line's side", line.Side, highest, lowest},
		{"line's back", line.Back, highest, lowest}})
}

// check refuses a fringe that does not fit a forehead.
func (fringe *Fringe) check() error {
	if fringe == nil {
		return nil
	}
	return within([]limit{{"fringe's long", fringe.Long, shaved, 400},
		{"fringe's line", fringe.Line, -60, 120},
		{"fringe's wide", fringe.Wide, 10, 75},
		{"fringe's deep", fringe.Deep, 8, 90},
		{"fringe's arch", fringe.Arch, 0, 90},
		{"fringe's sweep", fringe.Sweep, -1, 1}})
}

// longest is the longest hair the cut can have in metres, on a head whose
// crown is so far over its chin.
func (cut Cut) longest(tall float64) float64 {
	const over = .06 // metres round the skull and over the shoulder
	most := 0.0
	for _, one := range cut.Lengths.all() {
		most = max(most, one.value*mm)
		if one.value == 0 {
			most = max(most, tall+over+mm*max(cut.Line.Front, cut.Line.Side,
				cut.Line.Back))
		}
	}
	if cut.Fringe != nil {
		most = max(most, cut.Fringe.Long*mm)
	}
	return most
}

// level is how far under the chin ends are cut, in metres, at an angle round
// the head from the front in radians.
func (line Line) level(round float64) float64 {
	const cheek, ear, neck = .6, 1.55, 2.5 // radians round from the front
	front := mix(line.Front, line.Side, maths.Smooth(cheek, ear, round))
	return mm * mix(front, line.Back, maths.Smooth(ear, neck, round))
}

// mix goes from one number to another by a share.
func mix(from, to, share float64) float64 { return from + (to-from)*share }

// mixed goes from one place to another by a share.
func mixed(from, to maths.Vec, share float64) maths.Vec {
	return from.Add(to.Sub(from).Scale(share))
}
