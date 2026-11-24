// Package ferns describes the authored species used by the shared plant maker.
package ferns

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/janearc/slayer/manufacture/profilecheck"
	"github.com/janearc/slayer/maths"
)

// FloatRange bounds a seeded physical measurement in metres.
type FloatRange struct{ Minimum, Maximum float64 }

// CountRange bounds a seeded whole-number count.
type CountRange struct{ Minimum, Maximum int }

// Profile gives one fern's dimensions, count ranges, colour and provenance.
type Profile struct {
	Kind, Status, By, Date, Source string
	FrondLength                    FloatRange `yaml:"frond-length"`
	StalkRadius                    FloatRange `yaml:"stalk-radius"`
	Fronds, Leaflets               CountRange
	Colour                         maths.Light
}

// Book owns validated fern profiles without exposing mutable shared state.
type Book struct{ profiles map[string]Profile }

// Read decodes and checks one authored fern profile book.
func Read(file string, raw []byte) (*Book, error) {
	rows, err := profilecheck.PlantRows[Profile](file, raw, nil)
	if err != nil {
		return nil, err
	}
	return NewBook(file, rows)
}

// NewBook validates and copies decoded profiles from one authored book.
func NewBook(file string, rows []Profile) (*Book, error) {
	if len(rows) == 0 || len(rows) > 256 {
		return nil, fmt.Errorf("%s: invalid plant profile count", file)
	}
	profiles := make(map[string]Profile, len(rows))
	for _, profile := range rows {
		if err := profile.validate(); err != nil {
			return nil, fmt.Errorf("manufacture: %s: %w", file, err)
		}
		if _, exists := profiles[profile.Kind]; exists {
			return nil, fmt.Errorf("manufacture: %s: duplicate fern %q", file, profile.Kind)
		}
		profiles[profile.Kind] = profile
	}
	return &Book{profiles: profiles}, nil
}

func (profile Profile) validate() error {
	if profile.Kind == "" || profile.By == "" || profile.Date == "" ||
		(profile.Status != "picked" && profile.Status != "read" && profile.Status != "derived") ||
		((profile.Status == "read" || profile.Status == "derived") && profile.Source == "") {
		return fmt.Errorf("invalid fern provenance for %q", profile.Kind)
	}
	for _, r := range []FloatRange{profile.FrondLength, profile.StalkRadius} {
		if !(r.Minimum > 0) || math.IsInf(r.Minimum, 0) || !(r.Maximum > 0) ||
			math.IsInf(r.Maximum, 0) || r.Maximum < r.Minimum || r.Maximum > 1000 {
			return fmt.Errorf("invalid fern dimensions for %q", profile.Kind)
		}
	}
	// The stalk and frond are meshed together; a nearly vanishing one
	// collapses after coordinate rounding despite being positive.
	largest := math.Max(profile.FrondLength.Maximum, profile.StalkRadius.Maximum)
	minimum := math.Max(1e-9, largest*1e-9)
	if profile.FrondLength.Minimum < minimum || profile.StalkRadius.Minimum < minimum {
		return fmt.Errorf("fern dimensions too small for stable geometry for %q", profile.Kind)
	}
	for _, r := range []CountRange{profile.Fronds, profile.Leaflets} {
		if r.Minimum < 1 || r.Maximum < r.Minimum || r.Maximum > 256 {
			return fmt.Errorf("invalid fern counts for %q", profile.Kind)
		}
	}
	if profile.Fronds.Maximum*profile.Leaflets.Maximum > 4096 {
		return fmt.Errorf("excessive fern foliage for %q", profile.Kind)
	}
	for _, value := range []float64{profile.Colour.R, profile.Colour.G, profile.Colour.B} {
		if math.IsNaN(value) || value < 0 || value > 1 {
			return fmt.Errorf("invalid fern colour for %q", profile.Kind)
		}
	}
	return nil
}

// Get returns a copy of one validated profile.
func (book *Book) Get(name string) (Profile, bool) {
	if book == nil {
		return Profile{}, false
	}
	profile, ok := book.profiles[name]
	return profile, ok
}

// HasSpecies reports whether the checked book contains name.
func (book *Book) HasSpecies(name string) bool {
	_, ok := book.Get(name)
	return ok
}

// Species lists the profile names in a stable order.
func (book *Book) Species() []string {
	if book == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(book.profiles))
}
