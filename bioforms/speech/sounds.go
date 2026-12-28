// Package speech moves the mouth of any creature to a voice. The voice is always
// somebody's: a recording, and the times of its sounds, come from outside, and no
// sound is made here. What comes out is how far each thing a mouth can do has
// gone at any moment, by the creature's own small table of what it can do.
package speech

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

//go:embed sounds.yaml
var soundsFile []byte

// The shapes that are asked for by name and by no sound.
const (
	// Rest is the mouth of somebody who is silent.
	Rest = "rest"
	// Inhale is the mouth taking the breath before a phrase.
	Inhale = "breath"
	// Shut is the lips closed, as for an M.
	Shut = "shut"
	// loose is the vowel nobody means, and stands for a sound nobody told.
	loose = "uh"
)

// Firmness is how strongly something holds its jaw, lips and tongue, nought to
// one.
type Firmness struct {
	Jaw    float64 `yaml:"jaw"`
	Lips   float64 `yaml:"lips"`
	Tongue float64 `yaml:"tongue"`
}

// Shape is what one or several sounds ask of a mouth. sounds.yaml says what each
// number is.
type Shape struct {
	Name   string   `yaml:"-"`
	Says   string   `yaml:"says"`
	Sounds []string `yaml:"sounds"`
	Open   float64  `yaml:"open"`
	Reach  float64  `yaml:"reach"`
	Lift   float64  `yaml:"lift"`
	Firm   Firmness `yaml:"firm"`
	Lands  float64  `yaml:"lands"`
	Vowel  bool     `yaml:"vowel"`
}

// sounds are the book: every shape by its name, and every sound's shape, with
// what is its own about it.
type sounds struct {
	Shapes map[string]*Shape  `yaml:"shapes"`
	Open   map[string]float64 `yaml:"open"`

	of      map[string]Shape
	longest int
}

// theSounds is the book, read once.
var theSounds = sync.OnceValues(func() (*sounds, error) {
	made := &sounds{of: map[string]Shape{}}
	if err := yaml.Unmarshal(soundsFile, made); err != nil {
		return nil, fmt.Errorf("speech: the sounds: %w", err)
	}
	for name, shape := range made.Shapes {
		shape.Name = name
		for _, sound := range shape.Sounds {
			made.of[sound] = *shape
			made.longest = max(made.longest, len(sound))
		}
	}
	for sound, open := range made.Open {
		one, known := made.of[sound]
		if !known {
			return nil, fmt.Errorf("speech: the sounds: %s has no shape", sound)
		}
		one.Open = open
		made.of[sound] = one
	}
	return made, nil
})

// Shapes are every shape a mouth may be asked for, in the order of their names.
func Shapes() ([]Shape, error) {
	book, err := theSounds()
	if err != nil {
		return nil, err
	}
	var all []Shape
	for _, name := range slices.Sorted(maps.Keys(book.Shapes)) {
		all = append(all, *book.Shapes[name])
	}
	return all, nil
}

// The marks of the alphabet that are no sound: how hard the next one is said, and
// how it is joined to its neighbour, how long it is held or where it is made.
const (
	stressed = 'ˈ'
	partly   = 'ˌ'
	marks    = "ːˑ͜͡.ʰʲʷˠˤ̩̯̃̚"
)

// spelt takes what is written for one timed sound apart: the shapes it goes
// through, for "eye" goes through two, and how hard it is said.
func (book *sounds) spelt(written string) (shapes []Shape, stress float64, err error) {
	const half = .5
	for rest := written; rest != ""; {
		first, size := []rune(rest)[0], len(string([]rune(rest)[0]))
		switch {
		case first == stressed:
			stress = 1
		case first == partly:
			stress = max(stress, half)
		case strings.ContainsRune(marks, first):
		default:
			var shape Shape
			if shape, size = book.begins(rest); size == 0 {
				return nil, 0, fmt.Errorf("speech: no sound is written %q, in %q", first, written)
			}
			shapes = append(shapes, shape)
		}
		rest = rest[size:]
	}
	if len(shapes) == 0 {
		return nil, 0, fmt.Errorf("speech: %q is no sound", written)
	}
	return shapes, stress, nil
}

// begins is the longest sound that something written begins with, and how many
// bytes of it that is, or none.
func (book *sounds) begins(written string) (Shape, int) {
	for size := min(len(written), book.longest); size > 0; size-- {
		if shape, known := book.of[written[:size]]; known {
			return shape, size
		}
	}
	return Shape{}, 0
}
