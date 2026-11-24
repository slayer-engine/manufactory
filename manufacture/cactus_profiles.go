package manufacture

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"reflect"
	"sync"

	yaml "gopkg.in/yaml.v3"
)

//go:embed cactus-profiles.yaml
var cactusProfilesRaw []byte

// cactusSpeciesFields are authored dimensions and looks. Detail and resource
// ceilings remain construction policy, not an individual species' profile.
var cactusSpeciesFields = []string{
	"height-minimum", "height-maximum", "radius-minimum", "radius-maximum",
	"arms-minimum", "arms-maximum", "ribs", "pleat-depth", "attachment-minimum",
	"attachment-maximum", "root-radius-share", "arm-radius-share", "arm-turn-variation",
	"arm-run-minimum", "arm-run-maximum", "bend-minimum", "bend-maximum",
	"spine-length", "spine-radius", "spine-spacing", "spine-root-share",
	"green-r", "green-g", "green-b", "spine-r", "spine-g", "spine-b",
}

type cactusProfile struct {
	Kind, Status, By, Date, Source string
	Values                         map[string]float64
}

type cactusProfileInput struct {
	Kind, Status, By, Date, Source string
	Values                         map[string]*float64
}

// CactusProfiles is a checked book of authored cactus profiles.
type CactusProfiles struct {
	profiles map[string]cactusProfile
	spines   sync.Map
}

// ReadCactusProfiles reads a bounded, checked book without global mutation.
func ReadCactusProfiles(file string, raw []byte) (*CactusProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("manufacture: %s: empty or oversized cactus book", file)
	}
	if err := profileNumbersPresent(file, raw, reflect.TypeOf(cactusProfileInput{}), nil); err != nil {
		return nil, fmt.Errorf("manufacture: %s: %w", file, err)
	}
	var data struct{ Profiles []cactusProfileInput }
	decoder := yaml.NewDecoder(bytes.NewReader(raw))
	decoder.KnownFields(true)
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("manufacture: %s: %w", file, err)
	}
	var trailing yaml.Node
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("manufacture: %s: cactus book must contain one document", file)
	}
	if len(data.Profiles) == 0 || len(data.Profiles) > 256 {
		return nil, fmt.Errorf("manufacture: %s: invalid cactus profile count", file)
	}
	book := &CactusProfiles{profiles: make(map[string]cactusProfile, len(data.Profiles))}
	for _, input := range data.Profiles {
		profile := cactusProfile{Kind: input.Kind, Status: input.Status, By: input.By,
			Date: input.Date, Source: input.Source, Values: make(map[string]float64, len(input.Values))}
		if profile.Kind == "" || profile.By == "" || profile.Date == "" ||
			(profile.Status != "picked" && profile.Status != "read" && profile.Status != "derived") ||
			((profile.Status == "read" || profile.Status == "derived") && profile.Source == "") {
			return nil, fmt.Errorf("manufacture: %s: invalid cactus provenance for %q", file, profile.Kind)
		}
		if _, ok := book.profiles[profile.Kind]; ok {
			return nil, fmt.Errorf("manufacture: %s: duplicate cactus %q", file, profile.Kind)
		}
		if len(input.Values) != len(cactusSpeciesFields) {
			return nil, fmt.Errorf("manufacture: %s: wrong cactus values for %q", file, profile.Kind)
		}
		for _, name := range cactusSpeciesFields {
			value, ok := input.Values[name]
			if !ok || value == nil {
				return nil, fmt.Errorf("manufacture: %s: cactus %q needs a numeric %s", file, profile.Kind, name)
			}
			profile.Values[name] = *value
		}
		plant := saguaro{values: profile.Values}
		if err := plant.validCactusChoices(); err != nil {
			return nil, fmt.Errorf("manufacture: %s: cactus %q: %w", file, profile.Kind, err)
		}
		book.profiles[profile.Kind] = profile
	}
	return book, nil
}

// NewCactus makes one species from this book without changing another book.
func (book *CactusProfiles) NewCactus(name string) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("manufacture: no cactus book")
	}
	profile, ok := book.profiles[name]
	if !ok {
		return Kind{}, fmt.Errorf("manufacture: no cactus profile %q", name)
	}
	return Kind{name: name, how: saguaro{name: name, values: profile.Values, spinesCache: &book.spines}}, nil
}

// NewSaguaro selects the saguaro profile from this book.
func (book *CactusProfiles) NewSaguaro() (Kind, error) { return book.NewCactus("saguaro") }

var defaultCactusProfiles = mustCactusProfiles()

func mustCactusProfiles() *CactusProfiles {
	book, err := ReadCactusProfiles("cactus-profiles.yaml", cactusProfilesRaw)
	if err != nil {
		panic(err)
	}
	return book
}

func defaultSaguaro() saguaro {
	row, err := defaultCactusProfiles.NewSaguaro()
	if err != nil {
		panic(err)
	}
	return row.how.(saguaro)
}
