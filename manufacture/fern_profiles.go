package manufacture

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"math"
	"reflect"

	"github.com/janearc/slayer/maths"
	yaml "gopkg.in/yaml.v3"
)

//go:embed fern-profiles.yaml
var fernProfilesRaw []byte

var defaultFernProfiles = mustFernProfiles()

type fernFloatRange struct{ Minimum, Maximum float64 }
type fernCountRange struct{ Minimum, Maximum int }
type fernProfile struct {
	Kind, Status, By, Date, Source string
	FrondLength                    fernFloatRange `yaml:"frond-length"`
	StalkRadius                    fernFloatRange `yaml:"stalk-radius"`
	Fronds, Leaflets               fernCountRange
	Colour                         maths.Light
}

type fernProfileInput struct {
	Kind, Status, By, Date, Source string
	FrondLength                    fernFloatRange `yaml:"frond-length"`
	StalkRadius                    fernFloatRange `yaml:"stalk-radius"`
	Fronds, Leaflets               fernCountRange
	Colour                         *struct{ R, G, B *float64 }
}

// FernProfiles is a checked, immutable book of authored fern profiles.
type FernProfiles struct{ profiles map[string]fernProfile }

// ReadFernProfiles reads species data without modifying the global registry.
// The book snapshots its input; invalid and excessive construction is refused.
func ReadFernProfiles(file string, raw []byte) (*FernProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("manufacture: %s: empty or oversized fern book", file)
	}
	if err := profileNumbersPresent(file, raw, reflect.TypeOf(fernProfileInput{}), nil); err != nil {
		return nil, fmt.Errorf("manufacture: %s: %w", file, err)
	}
	var book struct{ Profiles []fernProfileInput }
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&book); err != nil {
		return nil, fmt.Errorf("manufacture: %s: %w", file, err)
	}
	var trailing yaml.Node
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("manufacture: %s: fern book must contain one document", file)
	}
	if len(book.Profiles) == 0 || len(book.Profiles) > 256 {
		return nil, fmt.Errorf("manufacture: %s: invalid fern profile count", file)
	}
	profiles := make(map[string]fernProfile, len(book.Profiles))
	for _, input := range book.Profiles {
		if input.Colour == nil || input.Colour.R == nil || input.Colour.G == nil || input.Colour.B == nil {
			return nil, fmt.Errorf("manufacture: %s: fern %q needs numeric colour components", file, input.Kind)
		}
		profile := fernProfile{Kind: input.Kind, Status: input.Status, By: input.By,
			Date: input.Date, Source: input.Source, FrondLength: input.FrondLength,
			StalkRadius: input.StalkRadius, Fronds: input.Fronds, Leaflets: input.Leaflets,
			Colour: maths.Light{R: *input.Colour.R, G: *input.Colour.G, B: *input.Colour.B}}
		if err := profile.validate(); err != nil {
			return nil, fmt.Errorf("manufacture: %s: %w", file, err)
		}
		if _, exists := profiles[profile.Kind]; exists {
			return nil, fmt.Errorf("manufacture: %s: duplicate fern %q", file, profile.Kind)
		}
		profiles[profile.Kind] = profile
	}
	return &FernProfiles{profiles: profiles}, nil
}

func (profile fernProfile) validate() error {
	if profile.Kind == "" || profile.By == "" || profile.Date == "" ||
		(profile.Status != "picked" && profile.Status != "read" && profile.Status != "derived") ||
		((profile.Status == "read" || profile.Status == "derived") && profile.Source == "") {
		return fmt.Errorf("invalid fern provenance for %q", profile.Kind)
	}
	for _, r := range []fernFloatRange{profile.FrondLength, profile.StalkRadius} {
		if !positive(r.Minimum) || !positive(r.Maximum) || r.Maximum < r.Minimum || r.Maximum > 1000 {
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
	for _, r := range []fernCountRange{profile.Fronds, profile.Leaflets} {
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

// NewFern returns a checked maker from one named profile in the book.
func (book *FernProfiles) NewFern(name string) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("manufacture: no fern book")
	}
	profile, ok := book.profiles[name]
	if !ok {
		return Kind{}, fmt.Errorf("manufacture: no fern profile %q", name)
	}
	green := plain("frond", profile.Colour.R, profile.Colour.G, profile.Colour.B)
	row := fern{long: span{profile.FrondLength.Minimum, profile.FrondLength.Maximum},
		stalk:    span{profile.StalkRadius.Minimum, profile.StalkRadius.Maximum},
		fronds:   span{float64(profile.Fronds.Minimum), float64(profile.Fronds.Maximum)},
		leaflets: span{float64(profile.Leaflets.Minimum), float64(profile.Leaflets.Maximum)},
		dressed:  looks{body: green, leaf: green}}
	return Kind{name: name, how: row}, nil
}

// NewGenericFern selects the existing authored fern, not a named species.
func (book *FernProfiles) NewGenericFern() (Kind, error) { return book.NewFern("fern") }

func mustFernProfiles() *FernProfiles {
	book, err := ReadFernProfiles("fern-profiles.yaml", fernProfilesRaw)
	if err != nil {
		panic(err)
	}
	return book
}
