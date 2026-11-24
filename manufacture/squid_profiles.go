package manufacture

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/janearc/slayer/manufacture/profilecheck"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies"
	"github.com/janearc/slayer/scene/shape"
	"github.com/janearc/slayer/scene/thing"
)

//go:embed animals/molluscs/squid/squid-profiles.yaml
var squidProfilesRaw []byte

type squidProfile struct {
	Kind, Status, By, Date, Source string
	Mantle                         float64 `yaml:"mantle-metres"`
	Coat, Mottle                   maths.Light
	Anatomy                        squidAnatomy
	rest                           func() (*shape.Mesh, error)
}

// squidAnatomy gives the author's proportions in the scaffold's rest units.
type squidAnatomy struct {
	MantleRadius   float64 `yaml:"mantle-radius"`
	HeadWidth      float64 `yaml:"head-width"`
	FinSpan        float64 `yaml:"fin-span"`
	ArmLength      float64 `yaml:"arm-length"`
	TentacleLength float64 `yaml:"tentacle-length"`
}

// SquidProfiles is an immutable, checked book of illustrative squid profiles.
// Profiles select size, anatomy and appearance on the shared posed scaffold.
type SquidProfiles struct{ profiles map[string]squidProfile }

// ReadSquidProfiles checks and owns the data in one bounded species book.
func ReadSquidProfiles(file string, raw []byte) (*SquidProfiles, error) {
	rows, err := profilecheck.Rows[squidProfile](file, raw, "squid profile book", "squid profile", nil)
	if err != nil {
		return nil, err
	}
	book := &SquidProfiles{profiles: make(map[string]squidProfile, len(rows))}
	for _, profile := range rows {
		if !profilecheck.Authored(strings.TrimSpace(profile.Kind), profile.Status,
			strings.TrimSpace(profile.By), strings.TrimSpace(profile.Date), strings.TrimSpace(profile.Source)) {
			return nil, fmt.Errorf("%s: invalid squid provenance for %q", file, profile.Kind)
		}
		if _, found := book.profiles[profile.Kind]; found {
			return nil, fmt.Errorf("%s: duplicate squid %q", file, profile.Kind)
		}
		if !validSquidLength(profile.Mantle) {
			return nil, fmt.Errorf("%s: invalid mantle length for %q", file, profile.Kind)
		}
		a := profile.Anatomy
		if !squidBetween(a.MantleRadius, .12, .36) || !squidBetween(a.HeadWidth, .15, .3) ||
			!squidBetween(a.FinSpan, .18, .34) || !squidBetween(a.ArmLength, .85, 1.15) ||
			!squidBetween(a.TentacleLength, 1.25, 1.65) {
			return nil, fmt.Errorf("%s: invalid squid anatomy for %q", file, profile.Kind)
		}
		for _, pair := range [][2]float64{{profile.Coat.R, profile.Mottle.R}, {profile.Coat.G, profile.Mottle.G}, {profile.Coat.B, profile.Mottle.B}} {
			base, variation := pair[0], pair[1]
			if math.IsNaN(base) || math.IsInf(base, 0) || math.IsNaN(variation) || math.IsInf(variation, 0) ||
				variation < 0 || base < variation || base+variation > 1 {
				return nil, fmt.Errorf("%s: invalid squid coat for %q", file, profile.Kind)
			}
		}
		profile.rest = sync.OnceValues(func() (*shape.Mesh, error) { return buildSquidRest(a) })
		book.profiles[profile.Kind] = profile
	}
	return book, nil
}

func squidBetween(value, least, most float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= least && value <= most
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
