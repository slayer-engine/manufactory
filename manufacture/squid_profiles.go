package manufacture

import (
	_ "embed"
	"fmt"
	"math"
	"reflect"
	"strings"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/janearc/slayer/manufacture/profilecheck"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies"
	"github.com/janearc/slayer/scene/thing"
)

//go:embed squid-profiles.yaml
var squidProfilesRaw []byte

type squidProfile struct {
	Kind, Status, By, Date, Source string
	Mantle                         float64 `yaml:"mantle-metres"`
	Coat, Mottle                   maths.Light
}

// SquidProfiles is an immutable, checked book of illustrative squid profiles.
// Profiles select size and appearance; they share the authored body and pose.
type SquidProfiles struct{ profiles map[string]squidProfile }

// ReadSquidProfiles checks and owns the data in one bounded species book.
func ReadSquidProfiles(file string, raw []byte) (*SquidProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("%s: empty or oversized squid profile book", file)
	}
	if err := profilecheck.NumbersPresent(file, raw, reflect.TypeOf(squidProfile{}), nil); err != nil {
		return nil, err
	}
	var data struct{ Profiles []squidProfile }
	if err := yamlfile.Read(file, raw, &data); err != nil {
		return nil, err
	}
	if len(data.Profiles) == 0 || len(data.Profiles) > 256 {
		return nil, fmt.Errorf("%s: invalid squid profile count", file)
	}
	book := &SquidProfiles{profiles: make(map[string]squidProfile, len(data.Profiles))}
	for _, profile := range data.Profiles {
		if strings.TrimSpace(profile.Kind) == "" || strings.TrimSpace(profile.By) == "" || strings.TrimSpace(profile.Date) == "" ||
			(profile.Status != "picked" && profile.Status != "read" && profile.Status != "derived") ||
			((profile.Status == "read" || profile.Status == "derived") && strings.TrimSpace(profile.Source) == "") {
			return nil, fmt.Errorf("%s: invalid squid provenance for %q", file, profile.Kind)
		}
		if _, found := book.profiles[profile.Kind]; found {
			return nil, fmt.Errorf("%s: duplicate squid %q", file, profile.Kind)
		}
		if !validSquidLength(profile.Mantle) {
			return nil, fmt.Errorf("%s: invalid mantle length for %q", file, profile.Kind)
		}
		for _, pair := range [][2]float64{{profile.Coat.R, profile.Mottle.R}, {profile.Coat.G, profile.Mottle.G}, {profile.Coat.B, profile.Mottle.B}} {
			base, variation := pair[0], pair[1]
			if math.IsNaN(base) || math.IsInf(base, 0) || math.IsNaN(variation) || math.IsInf(variation, 0) ||
				variation < 0 || base < variation || base+variation > 1 {
				return nil, fmt.Errorf("%s: invalid squid coat for %q", file, profile.Kind)
			}
		}
		book.profiles[profile.Kind] = profile
	}
	return book, nil
}

// validSquidLength is a numerical construction bound in metres, not a
// biological range. It keeps scaled details and normal calculations stable.
func validSquidLength(length float64) bool {
	return !math.IsNaN(length) && !math.IsInf(length, 0) && length >= 0.01 && length <= 100
}

// NewSquid builds the named profile with an illustrative phase in radians.
func (book *SquidProfiles) NewSquid(species string, phase float64) ([]thing.Thing, error) {
	if book == nil {
		return nil, fmt.Errorf("squid: no profile book")
	}
	profile, found := book.profiles[species]
	if !found {
		return nil, fmt.Errorf("squid: no species %q", species)
	}
	return squidFromProfile(profile, phase)
}

// NewSquidKind makes a reusable scene recipe at an authored phase in radians.
// Phase is bounded as a numerical input; it is not a time or a gait.
func (book *SquidProfiles) NewSquidKind(species string, phase float64) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("squid: no profile book")
	}
	profile, found := book.profiles[species]
	if !found {
		return Kind{}, fmt.Errorf("squid: no species %q", species)
	}
	if math.IsNaN(phase) || math.IsInf(phase, 0) || math.Abs(phase) > 100000 {
		return Kind{}, fmt.Errorf("squid: invalid phase")
	}
	return Kind{name: species, how: squidKind{profile: profile, phase: phase}}, nil
}

type squidKind struct {
	profile squidProfile
	phase   float64
}

func (row squidKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	parts, err := squidFromProfile(row.profile, row.phase)
	if err != nil {
		return good{}, err
	}
	return good{native: parts}, nil
}

func (row squidKind) extent(from seed) (maths.Box, error) { return greedyExtent(row, from) }
func (row squidKind) seen(from seed, at maths.Subspace, by strategies.Eye) (strategies.Seen, error) {
	return seenFrom(row, from, at, by)
}

// NewHumboldtSquid selects the Humboldt profile from this book.
func (book *SquidProfiles) NewHumboldtSquid(phase float64) ([]thing.Thing, error) {
	return book.NewSquid("humboldt-squid", phase)
}

var defaultSquidProfiles = func() *SquidProfiles {
	book, err := ReadSquidProfiles("squid-profiles.yaml", squidProfilesRaw)
	if err != nil {
		panic(err)
	}
	return book
}()
