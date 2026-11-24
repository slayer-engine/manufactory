package manufacture

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"math"
	"reflect"

	"github.com/janearc/slayer/manufacture/profilecheck"
	"github.com/janearc/slayer/maths"
	"github.com/janearc/slayer/maths/strategies"
	yaml "gopkg.in/yaml.v3"
)

//go:embed allosaurus-profiles.yaml
var allosaurusProfilesRaw []byte

type theropodProfile struct {
	Kind, Status, By, Date, Source, Scaffold string
	Scale                                    float64
	Hide, Keratin, Eye                       [3]float64
	Stations                                 [][5]float64
}

// TheropodProfiles stores profiles for explicitly supported theropod scaffolds.
// The only scaffold currently implemented is the Allosaurus walking study.
type TheropodProfiles struct{ profiles map[string]theropodProfile }

// ReadTheropodProfiles snapshots and validates an authored profile book.
func ReadTheropodProfiles(file string, raw []byte) (*TheropodProfiles, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, fmt.Errorf("%s: empty or oversized theropod book", file)
	}
	if err := profilecheck.NumbersPresent(file, raw, reflect.TypeOf(theropodProfile{}), nil); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var input struct{ Profiles []theropodProfile }
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&input); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var trailing yaml.Node
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("%s: theropod book must contain one document", file)
	}
	if len(input.Profiles) == 0 || len(input.Profiles) > 256 {
		return nil, fmt.Errorf("%s: invalid theropod profile count", file)
	}
	book := &TheropodProfiles{profiles: make(map[string]theropodProfile, len(input.Profiles))}
	for _, profile := range input.Profiles {
		if profile.Kind == "" || profile.By == "" || profile.Date == "" || (profile.Status != "picked" && profile.Status != "read" && profile.Status != "derived") || ((profile.Status == "read" || profile.Status == "derived") && profile.Source == "") {
			return nil, fmt.Errorf("%s: invalid provenance for %q", file, profile.Kind)
		}
		if profile.Scaffold != "allosaurus-study" {
			return nil, fmt.Errorf("%s: unknown theropod scaffold %q", file, profile.Scaffold)
		}
		if !positive(profile.Scale) || profile.Scale > 10 {
			return nil, fmt.Errorf("%s: invalid theropod scale", file)
		}
		// The station coordinates are limited to ten metres. These small
		// numerical margins keep adjacent rings and their radii representable
		// at that scale; they are not measurements of the animal.
		const minimumStationFigure = 1e-6
		if profile.Scale < minimumStationFigure {
			return nil, fmt.Errorf("%s: theropod scale is too small for stable geometry", file)
		}
		for _, colour := range [][3]float64{profile.Hide, profile.Keratin, profile.Eye} {
			for _, c := range colour {
				if math.IsNaN(c) || math.IsInf(c, 0) || c < 0 || c > 1 {
					return nil, fmt.Errorf("%s: invalid theropod colour", file)
				}
			}
		}
		if len(profile.Stations) != 17 {
			return nil, fmt.Errorf("%s: allosaurus study needs 17 stations", file)
		}
		for i, s := range profile.Stations {
			for _, v := range s {
				if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 10 {
					return nil, fmt.Errorf("%s: invalid station", file)
				}
			}
			if s[2] < minimumStationFigure || s[2] > 2 || s[3] < minimumStationFigure || s[3] > 2 || s[4] < .5 || s[4] > 2 || i > 0 && s[0]-profile.Stations[i-1][0] < minimumStationFigure {
				return nil, fmt.Errorf("%s: invalid station %d", file, i)
			}
		}
		// Catmull-Rom can overshoot even when both station radii are
		// positive. Check each cubic's extrema, including between the mesh's
		// samples, so its cross-sections cannot invert or become singular.
		for i := 0; i+1 < len(profile.Stations); i++ {
			for _, dimension := range []int{2, 3, 4} {
				before := profile.Stations[max(i-1, 0)][dimension]
				low := profile.Stations[i][dimension]
				high := profile.Stations[i+1][dimension]
				after := profile.Stations[min(i+2, len(profile.Stations)-1)][dimension]
				minimum, maximum := minimumStationFigure, 2.0
				if dimension == 4 {
					minimum = .5
				}
				if !allosaurusInterpolantWithin(before, low, high, after, minimum, maximum) {
					return nil, fmt.Errorf("%s: invalid interpolated station %d dimension %d", file, i, dimension)
				}
			}
		}
		// Numerically positive radii can still collapse after rounding or
		// produce zero-area triangles. Check the actual rest mesh.
		if _, err := allosaurusBodyWithStations(0, profile.Stations); err != nil {
			return nil, fmt.Errorf("%s: invalid theropod rest mesh: %w", file, err)
		}
		if _, exists := book.profiles[profile.Kind]; exists {
			return nil, fmt.Errorf("%s: duplicate theropod %q", file, profile.Kind)
		}
		book.profiles[profile.Kind] = profile
	}
	return book, nil
}

// allosaurusInterpolantWithin checks endpoints and every interior extremum
// of the same Catmull-Rom cubic used by the body mesh.
func allosaurusInterpolantWithin(before, low, high, after, minimum, maximum float64) bool {
	m0, m1 := (high-before)/2, (after-low)/2
	a := 3 * (2*low - 2*high + m0 + m1)
	b := 2 * (-3*low + 3*high - 2*m0 - m1)
	c := m0
	within := func(t float64) bool {
		if t < 0 || t > 1 {
			return true
		}
		value := alfaHermite(before, low, high, after, t)
		return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= minimum && value <= maximum
	}
	if !within(0) || !within(1) {
		return false
	}
	if a == 0 {
		return b == 0 || within(-c/b)
	}
	disc := b*b - 4*a*c
	if disc < 0 {
		return true
	}
	root := math.Sqrt(disc)
	q := -.5 * (b + math.Copysign(root, b))
	if q == 0 {
		return within(-b / (2 * a))
	}
	return within(q/a) && within(c/q)
}

// NewTheropod selects the explicitly named scaffold and its pose at seconds.
func (book *TheropodProfiles) NewTheropod(species string, seconds float64) (Kind, error) {
	if book == nil {
		return Kind{}, fmt.Errorf("no theropod book")
	}
	if math.IsNaN(seconds) || math.IsInf(seconds, 0) || math.Abs(seconds) > 100000 {
		return Kind{}, fmt.Errorf("invalid theropod time")
	}
	profile, ok := book.profiles[species]
	if !ok {
		return Kind{}, fmt.Errorf("no theropod profile %q", species)
	}
	return Kind{name: species, how: theropodKind{profile: profile, seconds: seconds}}, nil
}

// NewAllosaurus selects the Allosaurus walking-study profile.
func (book *TheropodProfiles) NewAllosaurus(seconds float64) (Kind, error) {
	return book.NewTheropod("allosaurus", seconds)
}

type theropodKind struct {
	profile theropodProfile
	seconds float64
}

func (row theropodKind) made(from seed) (good, error) {
	if !from.made() {
		return good{}, errGood
	}
	parts, err := allosaurusAt(row.profile, row.seconds, maths.Local())
	if err != nil {
		return good{}, err
	}
	box := maths.Box{Min: maths.V(math.Inf(1), math.Inf(1), math.Inf(1)), Max: maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))}
	for _, part := range parts {
		bounds := part.Shape.Bounds()
		at := part.Motion.At(0)
		for _, x := range []float64{bounds.Min.X, bounds.Max.X} {
			for _, y := range []float64{bounds.Min.Y, bounds.Max.Y} {
				for _, z := range []float64{bounds.Min.Z, bounds.Max.Z} {
					box = birdGrown(box, []maths.Vec{at.Out(maths.V(x, y, z))})
				}
			}
		}
	}
	return good{native: parts, extent: &box}, nil
}

func (row theropodKind) extent(from seed) (maths.Box, error) { return greedyExtent(row, from) }

func (row theropodKind) seen(from seed, at maths.Subspace, by strategies.Eye) (strategies.Seen, error) {
	return seenFrom(row, from, at, by)
}

var defaultAllosaurusProfile = mustAllosaurusProfile()

func mustAllosaurusProfile() theropodProfile {
	book, err := ReadTheropodProfiles("allosaurus-profiles.yaml", allosaurusProfilesRaw)
	if err != nil {
		panic(err)
	}
	profile, ok := book.profiles["allosaurus"]
	if !ok {
		panic("missing Allosaurus profile")
	}
	return profile
}
