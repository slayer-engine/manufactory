package speech

import (
	"bytes"
	"fmt"
	"maps"
	"math"
	"slices"

	"gopkg.in/yaml.v3"
)

// Table is what one kind of creature can do with its mouth, and how far each
// shape of speech takes it. It is data, and the creature's own:
//
//	jaw: {control: gape, talks: 0.34, most: 0.89}
//	tongue: {reach: tongue-reach, lift: tongue-lift, share: 0.5}
//
// The least that a creature must say is its jaw: which control opens it, how far
// for the widest vowel of quiet talk, and how far it can go at all. A tongue is
// worth having, and what else there is, lips and brows and lids, is more. All
// that a table leaves out is taken from the sounds, or not done.
type Table struct {
	Jaw    Jaw    `yaml:"jaw"`
	Tongue Tongue `yaml:"tongue"`
	// Shapes are how far the lips' controls go for a shape, by its name in
	// sounds.yaml. A control that a shape does not name does as its neighbours
	// do, and one that it names at nought is held at nought.
	Shapes map[string]map[string]float64 `yaml:"shapes"`
	// Lives are how a face goes with the voice, by when.
	Lives Lives `yaml:"lives"`
}

// Jaw is the control that opens a mouth, in whatever that control is measured
// in, from nought, which is shut.
type Jaw struct {
	Control string  `yaml:"control"`
	Talks   float64 `yaml:"talks"`
	Most    float64 `yaml:"most"`
}

// Tongue is the controls that move its tip, each from nought to one. Share is how
// much of a sound's reach and lift this tongue does, and all of it where that is
// not given.
type Tongue struct {
	Reach string  `yaml:"reach"`
	Lift  string  `yaml:"lift"`
	Share float64 `yaml:"share"`
}

// Lives are what brows, cheeks and lids do, each control from nought to one. A
// creature that has none of these says nothing here.
type Lives struct {
	// Stress is for the syllables that carry the sense, Loud goes with the voice,
	// and Begins is for the beginning of a phrase.
	Stress map[string]float64 `yaml:"stress"`
	Loud   map[string]float64 `yaml:"loud"`
	Begins map[string]float64 `yaml:"begins"`
	// Blink shuts the eyes.
	Blink map[string]float64 `yaml:"blink"`
}

// ReadTable reads a creature's table. Name is the file's, for whoever has to mend
// it.
func ReadTable(name string, raw []byte) (*Table, error) {
	made := &Table{}
	reader := yaml.NewDecoder(bytes.NewReader(raw))
	reader.KnownFields(true)
	if err := reader.Decode(made); err != nil {
		return nil, fmt.Errorf("speech: %s: %w", name, err)
	}
	if err := made.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return made, nil
}

// Check refuses a table that no mouth could follow.
func (table *Table) Check() error {
	jaw := table.Jaw
	if jaw.Control == "" {
		return fmt.Errorf("speech: a table needs a jaw, and the control that opens it")
	}
	if !(jaw.Talks > 0 && jaw.Talks <= jaw.Most) || math.IsInf(jaw.Most, 0) {
		return fmt.Errorf("speech: the jaw talks at %g and goes to %g; it needs 0 < talks <= most",
			jaw.Talks, jaw.Most)
	}
	if !(table.Tongue.Share >= 0 && table.Tongue.Share <= 1) {
		return fmt.Errorf("speech: a tongue does a share from 0 to 1, not %g", table.Tongue.Share)
	}
	book, err := theSounds()
	if err != nil {
		return err
	}
	for shape, amounts := range table.Shapes {
		if book.Shapes[shape] == nil {
			return fmt.Errorf("speech: no shape is called %s; there are %v", shape,
				slices.Sorted(maps.Keys(book.Shapes)))
		}
		if err := table.checkAmounts(shape, amounts); err != nil {
			return err
		}
	}
	for when, amounts := range table.Lives.all() {
		if err := table.checkAmounts(when, amounts); err != nil {
			return err
		}
	}
	return nil
}

// checkAmounts refuses a control past its range.
func (table *Table) checkAmounts(where string, amounts map[string]float64) error {
	for control, amount := range amounts {
		if most := table.Most(control); !(amount >= 0 && amount <= most) {
			return fmt.Errorf("speech: %s: %s goes from 0 to %g, not %g", where, control, most,
				amount)
		}
	}
	return nil
}

// all are the amounts by when they are done.
func (lives Lives) all() map[string]map[string]float64 {
	return map[string]map[string]float64{"stress": lives.Stress, "loud": lives.Loud,
		"begins": lives.Begins, "blink": lives.Blink}
}

// Most is how far a control goes: the jaw as far as the table says, and any other
// to one.
func (table *Table) Most(control string) float64 {
	if control == table.Jaw.Control {
		return table.Jaw.Most
	}
	return 1
}

// Mouth are the controls the table moves for the sounds themselves, in order.
func (table *Table) Mouth() []string {
	all := map[string]bool{table.Jaw.Control: true}
	for _, control := range []string{table.Tongue.Reach, table.Tongue.Lift} {
		if control != "" {
			all[control] = true
		}
	}
	for _, amounts := range table.Shapes {
		for control := range amounts {
			all[control] = true
		}
	}
	return slices.Sorted(maps.Keys(all))
}

// Living are the controls that go with the voice and not with its sounds.
func (table *Table) Living() []string {
	all := map[string]bool{}
	for when, amounts := range table.Lives.all() {
		for control := range amounts {
			all[control] = all[control] || when != "blink"
		}
	}
	return slices.DeleteFunc(slices.Sorted(maps.Keys(all)), func(control string) bool {
		return !all[control]
	})
}

// part is what of a mouth a control belongs to: each begins at its own time, and
// each shape holds each by another firmness.
type part int

const (
	partLips part = iota
	partJaw
	partTongue
)

// partOf is which part of the mouth a control moves.
func (table *Table) partOf(control string) part {
	switch control {
	case table.Jaw.Control:
		return partJaw
	case table.Tongue.Reach, table.Tongue.Lift:
		return partTongue
	}
	return partLips
}

// names says whether a shape has a place of its own for a control. The lips of one
// that the table says nothing of are only at their ease, and need not get there.
func (table *Table) names(shape *Shape, control string) bool {
	_, own := table.Shapes[shape.Name][control]
	return own || table.partOf(control) != partLips
}

// asked is how far a shape takes a control, and whether it says anything of it.
func (table *Table) asked(shape *Shape, control string) (float64, bool) {
	if amount, own := table.Shapes[shape.Name][control]; own {
		return amount, true
	}
	share := table.Tongue.Share
	if share == 0 {
		share = 1
	}
	switch control {
	case table.Jaw.Control:
		return shape.Open * table.Jaw.Talks, true
	case table.Tongue.Reach:
		return shape.Reach * share, true
	case table.Tongue.Lift:
		return shape.Lift * share, true
	}
	// a face that says what it does for a sound says all it does; one that says
	// nothing of this shape at all is at its ease in it
	return 0, table.Shapes[shape.Name] == nil
}
