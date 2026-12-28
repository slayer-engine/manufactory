// Package wear dresses somebody: it reads what they wear, by name, from the
// wardrobe, and makes the clothes on them.
package wear

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"gopkg.in/yaml.v3"

	"github.com/slayer-engine/manufactory/manufacture/clothing/finish"
	"github.com/slayer-engine/manufactory/manufacture/clothing/garments"
	"github.com/slayer-engine/manufactory/manufacture/clothing/pattern"
	"github.com/slayer-engine/manufactory/manufacture/textiles"
)

// ErrWears is a list of clothes that cannot be read.
var ErrWears = errors.New("wardrobe/wear: nobody can wear this")

// Item is one thing somebody wears: a garment by its name in the wardrobe,
// with what is this one's own.
type Item struct {
	Garment string `yaml:"garment"`
	// Cloth stands in for the pattern's own.
	Cloth  string           `yaml:"cloth"`
	Colour *textiles.Colour `yaml:"colour"`
	Thread *textiles.Colour `yaml:"thread"`
	// Worn is new, broken in or old, or a number from nought to one.
	Worn *textiles.Age `yaml:"worn"`
	// Print is a pattern on it, by name.
	Print string `yaml:"print"`
	// Buttons stand in for the pattern's own: shell, steel, copper, brass.
	Buttons string `yaml:"buttons"`
}

// buttoned is a garment's trim with its buttons made of something else.
func buttoned(trim []pattern.Trim, stuff string) []pattern.Trim {
	made := slices.Clone(trim)
	for i := range made {
		if made[i].Button != "" && stuff != "" {
			made[i].Button = stuff
		}
	}
	return made
}

// Wears is everything somebody has on, the inmost first. It is written as
// one name, or a list of names, or of names with something more to say:
//
//	wears: peacoat
//	wears: [tee, work-overalls]
//	wears: [tee, {garment: work-overalls, colour: [0.10, 0.13, 0.17]}]
type Wears []Item

// UnmarshalYAML reads any of the three.
func (wears *Wears) UnmarshalYAML(node *yaml.Node) error {
	nodes := []*yaml.Node{node}
	if node.Kind == yaml.SequenceNode {
		nodes = node.Content
	}
	*wears = make(Wears, len(nodes))
	for i, one := range nodes {
		if one.Kind == yaml.ScalarNode {
			(*wears)[i].Garment = one.Value
			continue
		}
		if err := one.Decode(&(*wears)[i]); err != nil {
			return fmt.Errorf("%w: line %d: %w", ErrWears, one.Line, err)
		}
	}
	return nil
}

// Person is somebody in a book of people, in the words of the library's own
// people.yaml: from, stands, wears.
type Person struct {
	Summary string `yaml:"summary"`
	// From is the adult or the form they begin as.
	From string `yaml:"from"`
	// Stands turns joints, in degrees about X, Y and Z.
	Stands map[string][3]float64 `yaml:"stands"`
	// Pose is a form's, by name: a form has no joints to turn one by one.
	Pose  string `yaml:"pose"`
	Wears Wears  `yaml:"wears"`
	// Glasses are a pair of the wardrobe's, by name.
	Glasses string `yaml:"glasses"`
	// Chain is what they hang by when they come off, by name.
	Chain string `yaml:"chain"`
	// Hat is one of its hats.
	Hat string `yaml:"hat"`
	// Shoes are its too, and clothes go over them.
	Shoes string `yaml:"shoes"`
	// Unworn has their shoes drawn alone, made on their feet and off them:
	// standing side by side, or tipped, with the right one over to show its
	// sole.
	Unworn string `yaml:"unworn"`
	// Laid is pairs of glasses in place of a person, by name: open on a
	// table in a row, with nobody in them.
	Laid []string `yaml:"laid"`
	// Hung is what goes on last, over everything: pearls, a watch.
	Hung []string `yaml:"hung"`
	// Rest is what else the library's book says of a person: head, eyes,
	// weather, hair, face, looks-at. It is the library's to read.
	Rest map[string]any `yaml:",inline"`
}

// ReadPeople is a book of people.
func ReadPeople(raw []byte) (map[string]Person, error) {
	var book struct {
		People map[string]Person `yaml:"people"`
	}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if err := strict.Decode(&book); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrWears, err)
	}
	return book.People, nil
}

// patterns are the garments somebody wears, each in its cloth.
func (wears Wears) patterns() ([]*pattern.Garment, []finish.Look, error) {
	var cuts []*pattern.Garment
	var looks []finish.Look
	for i, item := range wears {
		one, err := garments.Named(item.Garment)
		if err != nil {
			return nil, nil, err
		}
		if item.Cloth != "" {
			one.Cloth = item.Cloth
		}
		one.Age, one.Trim = item.Worn, buttoned(one.Trim, item.Buttons)
		cuts = append(cuts, one)
		looks = append(looks, finish.Look{Colour: item.Colour, Thread: item.Thread, Print: item.Print, Seed: uint64(i + 1)})
	}
	return cuts, looks, nil
}

// bitsOf is some places as bytes, every bit of them.
func bitsOf(all []maths.Vec) []byte {
	raw := make([]byte, 0, 24*len(all))
	for _, at := range all {
		for _, part := range [3]float64{at.X, at.Y, at.Z} {
			bits := math.Float64bits(part)
			for shift := range 8 {
				raw = append(raw, byte(bits>>(8*shift)))
			}
		}
	}
	return raw
}

// placesOf is bitsOf undone.
func placesOf(raw []byte) []maths.Vec {
	all := make([]maths.Vec, len(raw)/24)
	for i := range all {
		var part [3]float64
		for k := range part {
			bits := uint64(0)
			for shift := range 8 {
				bits |= uint64(raw[24*i+8*k+shift]) << (8 * shift)
			}
			part[k] = math.Float64frombits(bits)
		}
		all[i] = maths.V(part[0], part[1], part[2])
	}
	return all
}
